package commands

import (
	"context"

	"github.com/kawaiiRichard/5s-test-backend/api_gateway_service/internal/dto"
	coreService "github.com/kawaiiRichard/5s-test-backend/core_service/proto"
	"github.com/kawaiiRichard/5s-test-backend/pkg/logger"
	"github.com/kawaiiRichard/5s-test-backend/pkg/tracing"
)

type GetWeatherCmdHandler interface {
	Handle(ctx context.Context, query *GetWeatherQuery) (*dto.GetWeatherResponse, error)
}

type getWeatherHandler struct {
	log           logger.Logger
	weatherClient coreService.WeatherServiceClient
}

func NewGetWeatherHandler(log logger.Logger, weatherClient coreService.WeatherServiceClient) *getWeatherHandler {
	return &getWeatherHandler{log: log, weatherClient: weatherClient}
}

type GetWeatherQuery struct {
	City        string
	CountryCode string
}

func (h *getWeatherHandler) Handle(ctx context.Context, query *GetWeatherQuery) (*dto.GetWeatherResponse, error) {
	ctx, span := tracing.StartSpan(ctx, "getWeatherHandler.Handle")
	defer span.End()

	resp, err := h.weatherClient.GetWeather(ctx, &coreService.GetWeatherRequest{
		City:        query.City,
		CountryCode: query.CountryCode,
	})
	if err != nil {
		h.log.Error("Failed to get weather from core service", err)
		return nil, err
	}

	return &dto.GetWeatherResponse{
		Temperature: resp.Temperature,
		Humidity:    resp.Humidity,
		WindSpeed:   resp.WindSpeed,
	}, nil
}
