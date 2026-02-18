package v1

import (
	"net/http"

	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
	"github.com/testovoleg/5s-microservice-template/api_gateway_service/config"
	"github.com/testovoleg/5s-microservice-template/api_gateway_service/internal/app/commands"
	"github.com/testovoleg/5s-microservice-template/api_gateway_service/internal/app/service"
	"github.com/testovoleg/5s-microservice-template/api_gateway_service/internal/dto"
	"github.com/testovoleg/5s-microservice-template/api_gateway_service/internal/metrics"
	"github.com/testovoleg/5s-microservice-template/api_gateway_service/internal/middlewares"
	coreService "github.com/testovoleg/5s-microservice-template/core_service/proto"
	httpErrors "github.com/testovoleg/5s-microservice-template/pkg/http_errors"
	"github.com/testovoleg/5s-microservice-template/pkg/logger"
	"github.com/testovoleg/5s-microservice-template/pkg/tracing"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type appHandlers struct {
	group   *echo.Group
	log     logger.Logger
	mw      middlewares.MiddlewareManager
	cfg     *config.Config
	svc     *service.Service
	v       *validator.Validate
	metrics *metrics.ApiGatewayMetrics
}

func NewAppHandlers(
	group *echo.Group,
	log logger.Logger,
	mw middlewares.MiddlewareManager,
	cfg *config.Config,
	svc *service.Service,
	v *validator.Validate,
	metrics *metrics.ApiGatewayMetrics,
) *appHandlers {
	return &appHandlers{group: group, log: log, mw: mw, cfg: cfg, svc: svc, v: v, metrics: metrics}
}

// InvoiceHandlerDto
// @Tags Invoices
// @Summary List of current invoice handlers
// @Description List of current invoice handlers
// @Accept json
// @Produce json
// @Success 200 {array} dto.InvoiceHandlerDto
// @Router /invoice/handler/list [get]
func (h *appHandlers) InvoiceHandlerList() echo.HandlerFunc {
	return func(c echo.Context) error {
		h.metrics.InvoiceHandlersListHttpRequests.Inc()

		ctx, span := tracing.StartHttpServerTracerSpan(c, "appHandlers.InvoiceHandlersList")
		defer span.End()

		reqDto := &dto.InvoiceHandlersListReqDto{}
		if err := c.Bind(reqDto); err != nil {
			h.log.WarnMsg("Bind", err)
			h.traceErr(span, err)
			return httpErrors.ErrorCtxResponse(c, err, h.cfg.Http.DebugErrorsResponse)
		}

		if err := h.v.StructCtx(ctx, reqDto); err != nil {
			h.log.WarnMsg("validate", err)
			h.traceErr(span, err)
			return httpErrors.ErrorCtxResponse(c, err, h.cfg.Http.DebugErrorsResponse)
		}

		res, err := h.svc.Commands.InvoiceHandlersList.Handle(ctx, commands.NewInvoiceHandlersListCommand(reqDto))
		if err != nil {
			h.log.WarnMsg("CreateProduct", err)
			h.metrics.ErrorHttpRequests.Inc()
			return httpErrors.ErrorCtxResponse(c, err, h.cfg.Http.DebugErrorsResponse)
		}

		h.metrics.SuccessHttpRequests.Inc()
		return c.JSON(http.StatusOK, res)
	}
}

func (h *appHandlers) traceErr(span trace.Span, err error) {
	span.SetStatus(codes.Error, "operation in api_gateway failed")
	span.RecordError(err)
	h.metrics.ErrorHttpRequests.Inc()
}

// @Summary Get weather forecast
// @Description Get current weather for a city using OpenWeatherMap API
// @Tags weather
// @Accept json
// @Produce json
// @Param city query string true "City name" default(Moscow)
// @Param country_code query string false "Country code (ISO 3166)" default(RU)
// @Success 200 {object} coreService.GetWeatherResponse
// @Failure 400 {object} object{code=int,message=string} "City parameter is required"
// @Failure 500 {object} object{code=int,message=string} "Failed to fetch weather data"
// @Router /weather [get]
func (h *appHandlers) GetWeather() echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx, span := tracing.StartHttpServerTracerSpan(c, "appHandlers.GetWeather")
		defer span.End()

		city := c.QueryParam("city")
		if city == "" {
			err := httpErrors.NewBadRequestError(c, "city parameter is required", h.cfg.Http.DebugErrorsResponse)
			h.log.Error("city parameter is required", err)
			h.traceErr(span, err)
			return httpErrors.ErrorCtxResponse(c, err, h.cfg.Http.DebugErrorsResponse)
		}

		countryCode := c.QueryParam("country_code")

		weather, err := h.svc.GetWeather(ctx, &coreService.GetWeatherRequest{
			City:        city,
			CountryCode: countryCode,
		})
		if err != nil {
			h.log.Error("Failed to get weather", err)
			h.traceErr(span, err)
			return httpErrors.ErrorCtxResponse(c, err, h.cfg.Http.DebugErrorsResponse)
		}

		h.metrics.SuccessHttpRequests.Inc()
		return c.JSON(http.StatusOK, weather)
	}
}