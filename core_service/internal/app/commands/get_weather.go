package commands

import (
	"context"

	"github.com/testovoleg/5s-microservice-template/core_service/config"
	"github.com/testovoleg/5s-microservice-template/core_service/internal/client"
	"github.com/testovoleg/5s-microservice-template/core_service/internal/models"
	"github.com/testovoleg/5s-microservice-template/pkg/logger"
	"github.com/testovoleg/5s-microservice-template/pkg/tracing"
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
	weatherClient *client.WeatherAPIClient
}

func NewGetWeatherCmdHandler(log logger.Logger, cfg *config.Config, weatherClient *client.WeatherAPIClient) *getWeatherCmdHandler {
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