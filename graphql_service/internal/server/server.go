package server

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/go-playground/validator"
	coreService "github.com/kawaiiRichard/5s-test-backend/core_service/proto"
	"github.com/kawaiiRichard/5s-test-backend/graphql_service/config"
	graph_resolvers "github.com/kawaiiRichard/5s-test-backend/graphql_service/internal/app/delivery/graphql"
	"github.com/kawaiiRichard/5s-test-backend/graphql_service/internal/app/service"
	"github.com/kawaiiRichard/5s-test-backend/graphql_service/internal/client"
	"github.com/kawaiiRichard/5s-test-backend/graphql_service/internal/metrics"
	"github.com/kawaiiRichard/5s-test-backend/graphql_service/internal/middlewares"
	graph "github.com/kawaiiRichard/5s-test-backend/graphql_service/schema"
	"github.com/kawaiiRichard/5s-test-backend/pkg/interceptors"
	"github.com/kawaiiRichard/5s-test-backend/pkg/kafka"
	"github.com/kawaiiRichard/5s-test-backend/pkg/logger"
	"github.com/kawaiiRichard/5s-test-backend/pkg/tracing"
	"github.com/labstack/echo/v4"
	"go.opentelemetry.io/otel"
)

type server struct {
	log  logger.Logger
	cfg  *config.Config
	v    *validator.Validate
	mw   middlewares.MiddlewareManager
	im   interceptors.InterceptorManager
	echo *echo.Echo
	bs   *service.BugsService
	m    *metrics.ApiGatewayMetrics
	gql  *handler.Server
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

	coreServiceConn, err := client.NewCoreServiceConn(ctx, s.cfg, s.im)
	if err != nil {
		return err
	}
	defer coreServiceConn.Close() // nolint: errcheck
	coreClient := coreService.NewCoreServiceClient(coreServiceConn)

	kafkaProducer := kafka.NewProducer(s.log, s.cfg.Kafka.Brokers)
	defer kafkaProducer.Close() // nolint: errcheck

	// accRepo := repository.NewAccountsRepository(s.log, s.cfg)

	s.bs = service.NewBugsService(s.log, s.cfg, kafkaProducer, coreClient)

	resolverHandlers := graph_resolvers.NewResolverHandlers(s.log, s.mw, s.cfg, s.bs, s.v, s.m)

	s.gql = handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: resolverHandlers}))

	go func() {
		if err := s.runGraphQLServer(); err != nil {
			s.log.Errorf(" s.runGraphQLServer: %v", err)
			cancel()
		}
	}()
	s.log.Infof("GraphQL Server is listening on PORT: %s", s.cfg.Http.Port)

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
