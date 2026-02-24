package service

import (
	"context"

	"github.com/kawaiiRichard/5s-test-backend/core_service/internal/app/repository"
	"github.com/kawaiiRichard/5s-test-backend/core_service/internal/models"
	"github.com/kawaiiRichard/5s-test-backend/pkg/logger"
)

type WeatherService struct {
	weatherClient *repository.WeatherAPIClient
	logger        logger.Logger
}

func NewWeatherService(weatherClient *repository.WeatherAPIClient, logger logger.Logger) *WeatherService {
	return &WeatherService{
		weatherClient: weatherClient,
		logger:        logger,
	}
}

func (s *WeatherService) GetWeather(ctx context.Context, city, countryCode string) (*models.Weather, error) {
	s.logger.Infof("Getting weather for %s, %s", city, countryCode)
	return s.weatherClient.GetWeather(ctx, city, countryCode)
}
