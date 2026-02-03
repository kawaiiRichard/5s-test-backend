package server

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/Nerzal/gocloak/v13"
	"github.com/go-playground/validator"
	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware"
	grpc_recovery "github.com/grpc-ecosystem/go-grpc-middleware/recovery"
	grpc_ctxtags "github.com/grpc-ecosystem/go-grpc-middleware/tags"
	grpc_prometheus "github.com/grpc-ecosystem/go-grpc-prometheus"

	"github.com/testovoleg/5s-microservice-template/core_service/config"
	coreGrpc "github.com/testovoleg/5s-microservice-template/core_service/internal/app/delivery/grpc"
	readerKafka "github.com/testovoleg/5s-microservice-template/core_service/internal/app/delivery/kafka"
	"github.com/testovoleg/5s-microservice-template/core_service/internal/app/repository"
	"github.com/testovoleg/5s-microservice-template/core_service/internal/app/service"
	"github.com/testovoleg/5s-microservice-template/core_service/internal/client"
	"github.com/testovoleg/5s-microservice-template/core_service/internal/metrics"
	coreService "github.com/testovoleg/5s-microservice-template/core_service/proto"
	"github.com/testovoleg/5s-microservice-template/pkg/interceptors"
	kafkaClient "github.com/testovoleg/5s-microservice-template/pkg/kafka"
	"github.com/testovoleg/5s-microservice-template/pkg/logger"
	redisClient "github.com/testovoleg/5s-microservice-template/pkg/redis"
	"github.com/testovoleg/5s-microservice-template/pkg/tracing"
	"go.opentelemetry.io/otel"

	weatherpb "github.com/testovoleg/5s-microservice-template/core_service/proto"
)

type server struct {
	log            logger.Logger
	cfg            *config.Config
	v              *validator.Validate
	kafkaConn      *kafka.Conn
	im             interceptors.InterceptorManager
	redisClient    redis.UniversalClient
	svc            *service.Service
	metrics        *metrics.CoreServiceMetrics
	keycloakClient *gocloak.GoCloak
	grpcServer     *grpc.Server
	grpcListener   net.Listener
	weatherService *service.WeatherService
}

func NewServer(log logger.Logger, cfg *config.Config) *server {
	return &server{log: log, cfg: cfg, v: validator.New()}
}

func (s *server) initServices() {
	// Инициализация Weather Service
	weatherClient := client.NewWeatherAPIClient(s.cfg.Weather.APIKey, s.log)
	s.weatherService = service.NewWeatherService(weatherClient, s.log)
}

func (s *server) registerWeatherService() {
	if s.weatherService == nil {
		s.initServices()
	}
	
	weatherHandler := service.NewWeatherHandler(s.weatherService, s.log)
	weatherpb.RegisterWeatherServiceServer(s.grpcServer, weatherHandler)
	s.log.Info("WeatherService registered successfully")
}

func (s *server) Run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	// Инициализация
	s.im = interceptors.NewInterceptorManager(s.log)
	s.metrics = metrics.NewCoreServiceMetrics(s.cfg)
	s.initServices()

	// Redis
	s.redisClient = redisClient.NewUniversalRedisClient(s.cfg.Redis)
	defer s.redisClient.Close()
	s.log.Infof("Redis connected: %+v", s.redisClient.PoolStats())

	// Keycloak
	s.keycloakClient = gocloak.NewClient(s.cfg.Keycloak.Host)

	// Репозитории и сервисы
	redisRepo := repository.NewRedisRepository(s.log, s.cfg, s.redisClient)
	cloakRepo := repository.NewIDMRepository(s.log, s.cfg, s.keycloakClient)
	s.svc = service.NewAppService(s.log, s.cfg, redisRepo, cloakRepo)

	// Kafka
	s.log.Info("Starting Reader Kafka consumers")
	coreMessageProcessor := readerKafka.NewCoreMessageProcessor(s.log, s.cfg, s.v, s.svc, s.metrics)
	cg := kafkaClient.NewConsumerGroup(s.cfg.Kafka.Brokers, s.cfg.Kafka.GroupID, s.log)
	go cg.ConsumeTopic(ctx, s.getConsumerGroupTopics(), readerKafka.PoolSize, coreMessageProcessor.ProcessMessages)
	if err := s.connectKafkaBrokers(ctx); err != nil {
		return errors.Wrap(err, "s.connectKafkaBrokers")
	}
	defer s.kafkaConn.Close()

	// Запускаем HTTP сервер (API + Health check)
	s.runHTTPAndHealthCheck(ctx)

	// OpenTelemetry
	if s.cfg.OTL.Enable {
		provider, shutdown, err := tracing.NewOTLTracer(ctx, s.cfg.OTL)
		if err != nil {
			return err
		}
		defer func() { _ = shutdown(ctx) }()

		otel.SetTracerProvider(provider)
	}

	// Создаём и запускаем gRPC сервер
	grpcServer, listener, err := s.newCoreGrpcServer()
	if err != nil {
		return errors.Wrap(err, "newCoreGrpcServer")
	}
	s.grpcServer = grpcServer
	s.registerWeatherService()
	s.grpcListener = listener	

	// Запуск gRPC сервера
	go func() {
		s.log.Infof("gRPC server listening on %s", s.cfg.GRPC.Port)
		if err := grpcServer.Serve(listener); err != nil {
			s.log.Errorf("gRPC server failed: %v", err)
		}
	}()

	// Ожидание сигнала завершения
	<-ctx.Done()
	s.log.Info("Shutting down servers...")
	grpcServer.GracefulStop()
	return nil
}

func (s *server) newCoreGrpcServer() (*grpc.Server, net.Listener, error) {
	port := s.cfg.GRPC.Port
	if port == "" {
		port = "5002"
	}
	
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return nil, nil, errors.Wrap(err, "failed to listen")
	}

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(grpc_middleware.ChainUnaryServer(
			grpc_ctxtags.UnaryServerInterceptor(),
			grpc_prometheus.UnaryServerInterceptor,
			grpc_recovery.UnaryServerInterceptor(),
			s.im.Logger,
		)),
		grpc.StreamInterceptor(grpc_middleware.ChainStreamServer(
			grpc_ctxtags.StreamServerInterceptor(),
			grpc_prometheus.StreamServerInterceptor,
			grpc_recovery.StreamServerInterceptor(),
		)),
	)

	// Регистрация основного сервиса
	coreGrpcService := coreGrpc.NewCoreGrpcService(s.log, s.cfg, s.v, s.svc, s.metrics)
	coreService.RegisterCoreServiceServer(grpcServer, coreGrpcService)
	grpc_prometheus.Register(grpcServer)

	if s.cfg.GRPC.Development {
		reflection.Register(grpcServer)
	}

	return grpcServer, listener, nil
}
