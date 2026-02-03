package service

import (
	"context"

	pb "github.com/testovoleg/5s-microservice-template/core_service/proto"
	"github.com/testovoleg/5s-microservice-template/pkg/logger"
)

type WeatherHandler struct {
	pb.UnimplementedWeatherServiceServer
	service *WeatherService
	log     logger.Logger
}

func NewWeatherHandler(service *WeatherService, log logger.Logger) *WeatherHandler {
	return &WeatherHandler{
		service: service,
		log:     log,
	}
}

func (h *WeatherHandler) GetWeather(ctx context.Context, req *pb.GetWeatherRequest) (*pb.GetWeatherResponse, error) {
	h.log.Infof("GetWeather request: city=%s, country_code=%s", req.City, req.CountryCode)

	weather, err := h.service.GetWeather(ctx, req.City, req.CountryCode)
	if err != nil {
		h.log.Errorf("GetWeather error: %v", err)
		return nil, err
	}

	return &pb.GetWeatherResponse{
		City:        weather.City,
		CountryCode: weather.CountryCode,
		Temperature: weather.Temperature,
		Condition:   weather.Condition,
		Humidity:    int32(weather.Humidity), 
		WindSpeed:   weather.WindSpeed,
	}, nil
}
