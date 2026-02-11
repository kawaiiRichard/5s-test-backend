package grpc

import (
	"context"

	"github.com/testovoleg/5s-microservice-template/core_service/internal/app/commands"
	"github.com/testovoleg/5s-microservice-template/core_service/internal/app/service"
	pb "github.com/testovoleg/5s-microservice-template/core_service/proto"
)

type WeatherHandler struct {
	pb.UnimplementedWeatherServiceServer
	service *service.Service 
}

func NewWeatherHandler(service *service.Service) *WeatherHandler {
	return &WeatherHandler{
		service: service,
	}
}

func (h *WeatherHandler) GetWeather(ctx context.Context, req *pb.GetWeatherRequest) (*pb.GetWeatherResponse, error) {
	weather, err := h.service.Commands.GetWeather.Handle(
		ctx,
		commands.NewGetWeatherCommand(req.City, req.CountryCode),
	)
	if err != nil {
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
