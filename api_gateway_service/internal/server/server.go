package server

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-playground/validator"
	"github.com/kawaiiRichard/5s-test-backend/api_gateway_service/config"
	v1 "github.com/kawaiiRichard/5s-test-backend/api_gateway_service/internal/app/delivery/http/v1"
	"github.com/kawaiiRichard/5s-test-backend/api_gateway_service/internal/app/service"
	"github.com/kawaiiRichard/5s-test-backend/api_gateway_service/internal/client"
	"github.com/kawaiiRichard/5s-test-backend/api_gateway_service/internal/metrics"
	"github.com/kawaiiRichard/5s-test-backend/api_gateway_service/internal/middlewares"
	coreService "github.com/kawaiiRichard/5s-test-backend/core_service/proto"
	"github.com/kawaiiRichard/5s-test-backend/pkg/interceptors"
	"github.com/kawaiiRichard/5s-test-backend/pkg/kafka"
	"github.com/kawaiiRichard/5s-test-backend/pkg/logger"
	"github.com/kawaiiRichard/5s-test-backend/pkg/tracing"
	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
	"go.opentelemetry.io/otel"
)

type server struct {
	log  logger.Logger
	cfg  *config.Config
	v    *validator.Validate
	mw   middlewares.MiddlewareManager
	im   interceptors.InterceptorManager
	echo *echo.Echo
	svc  *service.Service
	m    *metrics.ApiGatewayMetrics
}

func NewServer(log logger.Logger, cfg *config.Config) *server {
	return &server{log: log, cfg: cfg, echo: echo.New(), v: validator.New()}
}

func (s *server) Run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	s.mw = middlewares.NewMiddlewareManager(s.log, s.cfg)
	s.im = interceptors.NewInterceptorManager(s.log)
	s.m = metrics.NewApiGatewayMetrics(s.cfg)

	// Swagger UI на корневом уровне (до всех групп маршрутов)
	s.echo.GET("/swagger/*", echoSwagger.WrapHandler)

	coreServiceConn, err := client.NewcoreServiceConn(ctx, s.cfg, s.im)
	if err != nil {
		return err
	}
	defer coreServiceConn.Close()

	// Создаём ОБА клиента из одного соединения
	csClient := coreService.NewCoreServiceClient(coreServiceConn)
	weatherClient := coreService.NewWeatherServiceClient(coreServiceConn) // ← КЛИЕНТ ДЛЯ ПОГОДЫ

	kafkaProducer := kafka.NewProducer(s.log, s.cfg.Kafka.Brokers)
	defer kafkaProducer.Close()

	// Передаём оба клиента в сервис
	s.svc = service.NewAppService(s.log, s.cfg, kafkaProducer, csClient, weatherClient)

	appHandlers := v1.NewAppHandlers(s.echo.Group(s.cfg.Http.V1Path), s.log, s.mw, s.cfg, s.svc, s.v, s.m)
	appHandlers.MapRoutes()

	go func() {
		if err := s.runHttpServer(); err != nil {
			s.log.Errorf(" s.runHttpServer: %v", err)
			cancel()
		}
	}()
	s.log.Infof("API Gateway is listening on PORT: %s", s.cfg.Http.Port)

	s.runMetrics(cancel)
	s.runHealthCheck(ctx)

	if s.cfg.OTL.Enable {
		provider, shutdown, err := tracing.NewOTLTracer(ctx, s.cfg.OTL)
		if err != nil {
			return err
		}
		defer func() { _ = shutdown(ctx) }()

		otel.SetTracerProvider(provider)
	}

	<-ctx.Done()
	if err := s.echo.Server.Shutdown(ctx); err != nil {
		s.log.WarnMsg("echo.Server.Shutdown", err)
	}

	return nil
}
