package service

import (
	"context"

	"github.com/testovoleg/5s-microservice-template/api_gateway_service/config"
	"github.com/testovoleg/5s-microservice-template/api_gateway_service/internal/app/commands"
	coreService "github.com/testovoleg/5s-microservice-template/core_service/proto"
	kafkaClient "github.com/testovoleg/5s-microservice-template/pkg/kafka"
	"github.com/testovoleg/5s-microservice-template/pkg/logger"
)

type Service struct {
	Commands             *commands.Commands
	coreServiceClient    coreService.CoreServiceClient
	weatherServiceClient coreService.WeatherServiceClient // ← ДОБАВЛЕНО
}

func NewAppService(
	log logger.Logger,
	cfg *config.Config,
	kafkaProducer kafkaClient.Producer,
	csClient coreService.CoreServiceClient,
	weatherClient coreService.WeatherServiceClient, // ← ДОБАВЛЕНО
) *Service {
	invoiceHandlersList := commands.NewInvoiceHandlersListHandler(log, cfg, csClient)
	updateProductHandler := commands.NewUpdateProductHandler(log, cfg, kafkaProducer)
	deleteProductHandler := commands.NewDeleteProductHandler(log, cfg, kafkaProducer)

	cmds := commands.NewCommands(invoiceHandlersList, updateProductHandler, deleteProductHandler)

	return &Service{
		Commands:             cmds,
		coreServiceClient:    csClient,
		weatherServiceClient: weatherClient, // ← ИНИЦИАЛИЗИРОВАНО
	}
}

// Используем правильный клиент для погоды
func (s *Service) GetWeather(ctx context.Context, req *coreService.GetWeatherRequest) (*coreService.GetWeatherResponse, error) {
	return s.weatherServiceClient.GetWeather(ctx, req) // ← WeatherServiceClient вместо CoreServiceClient
}

// package service

// import (
// 	"context"

// 	"github.com/testovoleg/5s-microservice-template/api_gateway_service/config"
// 	"github.com/testovoleg/5s-microservice-template/api_gateway_service/internal/app/commands"
// 	coreService "github.com/testovoleg/5s-microservice-template/core_service/proto"
// 	kafkaClient "github.com/testovoleg/5s-microservice-template/pkg/kafka"
// 	"github.com/testovoleg/5s-microservice-template/pkg/logger"
// )

// type Service struct {
// 	Commands          *commands.Commands
// 	coreServiceClient coreService.CoreServiceClient
// }

// func NewAppService(log logger.Logger, cfg *config.Config, kafkaProducer kafkaClient.Producer, csClient coreService.CoreServiceClient) *Service {
// 	invoiceHandlersList := commands.NewInvoiceHandlersListHandler(log, cfg, csClient)
// 	updateProductHandler := commands.NewUpdateProductHandler(log, cfg, kafkaProducer)
// 	deleteProductHandler := commands.NewDeleteProductHandler(log, cfg, kafkaProducer)

// 	cmds := commands.NewCommands(invoiceHandlersList, updateProductHandler, deleteProductHandler)

// 	return &Service{
// 		Commands:          cmds,
// 		coreServiceClient: csClient,
// 	}
// }

// func (s *Service) GetWeather(ctx context.Context, req *coreService.GetWeatherRequest) (*coreService.GetWeatherResponse, error) {
// 	return s.coreServiceClient.GetWeather(ctx, req)
// }
