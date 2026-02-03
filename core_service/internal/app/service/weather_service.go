package service

import (
	"context"

	"github.com/testovoleg/5s-microservice-template/core_service/internal/client"
	"github.com/testovoleg/5s-microservice-template/core_service/internal/models"
	"github.com/testovoleg/5s-microservice-template/pkg/logger"
)

type WeatherService struct {
	weatherClient *client.WeatherAPIClient
	logger        logger.Logger
}

func NewWeatherService(weatherClient *client.WeatherAPIClient, logger logger.Logger) *WeatherService {
	return &WeatherService{
		weatherClient: weatherClient,
		logger:        logger,
	}
}

func (s *WeatherService) GetWeather(ctx context.Context, city, countryCode string) (*models.Weather, error) {
	s.logger.Infof("Getting weather for %s, %s", city, countryCode)
	return s.weatherClient.GetWeather(ctx, city, countryCode)
}
