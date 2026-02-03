package grpc

import (
	"context"

	"github.com/testovoleg/5s-microservice-template/core_service/internal/app/service"
	pb "github.com/testovoleg/5s-microservice-template/core_service/proto"
)

type WeatherHandler struct {
	pb.UnimplementedWeatherServiceServer
	weatherService *service.WeatherService
}

func NewWeatherHandler(weatherService *service.WeatherService) *WeatherHandler {
	return &WeatherHandler{
		weatherService: weatherService,
	}
}

func (h *WeatherHandler) GetWeather(ctx context.Context, req *pb.GetWeatherRequest) (*pb.GetWeatherResponse, error) {
	weather, err := h.weatherService.GetWeather(ctx, req.City, req.CountryCode)
	if err != nil {
		return nil, err
	}

	return &pb.GetWeatherResponse{
		City:        weather.City,
		CountryCode: weather.CountryCode,
		Temperature: weather.Temperature,
		Condition:   weather.Condition,
	}, nil
}