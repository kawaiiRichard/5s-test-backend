package commands

import (
	"context"

	"github.com/kawaiiRichard/5s-test-backend/core_service/config"
	"github.com/kawaiiRichard/5s-test-backend/core_service/internal/app/repository"
	"github.com/kawaiiRichard/5s-test-backend/core_service/internal/models"
	"github.com/kawaiiRichard/5s-test-backend/pkg/logger"
	"github.com/kawaiiRichard/5s-test-backend/pkg/tracing"
)

type GetWeatherCommand struct {
	City        string
	CountryCode string
}

func NewGetWeatherCommand(city, countryCode string) *GetWeatherCommand {
	return &GetWeatherCommand{
		City:        city,
		CountryCode: countryCode,
	}
}

type GetWeatherCmdHandler interface {
	Handle(ctx context.Context, command *GetWeatherCommand) (*models.Weather, error)
}

type getWeatherCmdHandler struct {
	log           logger.Logger
	cfg           *config.Config
	weatherClient *repository.WeatherAPIClient
}

func NewGetWeatherCmdHandler(log logger.Logger, cfg *config.Config, weatherClient *repository.WeatherAPIClient) *getWeatherCmdHandler {
	return &getWeatherCmdHandler{
		log:           log,
		cfg:           cfg,
		weatherClient: weatherClient,
	}
}

func (c *getWeatherCmdHandler) Handle(ctx context.Context, command *GetWeatherCommand) (*models.Weather, error) {
	ctx, span := tracing.StartSpan(ctx, "getWeatherCmdHandler.Handle")
	defer span.End()

	c.log.Infof("Getting weather for %s, %s", command.City, command.CountryCode)
	return c.weatherClient.GetWeather(ctx, command.City, command.CountryCode)
}