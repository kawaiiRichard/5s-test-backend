package graph_resolvers

import (
	"github.com/go-playground/validator"
	"github.com/kawaiiRichard/5s-test-backend/graphql_service/config"
	"github.com/kawaiiRichard/5s-test-backend/graphql_service/internal/app/service"
	"github.com/kawaiiRichard/5s-test-backend/graphql_service/internal/metrics"
	"github.com/kawaiiRichard/5s-test-backend/graphql_service/internal/middlewares"
	"github.com/kawaiiRichard/5s-test-backend/pkg/logger"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	log     logger.Logger
	mw      middlewares.MiddlewareManager
	cfg     *config.Config
	bs      *service.BugsService
	v       *validator.Validate
	metrics *metrics.ApiGatewayMetrics
}

func NewResolverHandlers(
	log logger.Logger,
	mw middlewares.MiddlewareManager,
	cfg *config.Config,
	bs *service.BugsService,
	v *validator.Validate,
	metrics *metrics.ApiGatewayMetrics,
) *Resolver {
	return &Resolver{log: log, mw: mw, cfg: cfg, bs: bs, v: v, metrics: metrics}
}
