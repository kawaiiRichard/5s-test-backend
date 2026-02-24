package service

import (
	"github.com/kawaiiRichard/5s-test-backend/api_gateway_service/config"
	"github.com/kawaiiRichard/5s-test-backend/api_gateway_service/internal/app/commands"
	coreService "github.com/kawaiiRichard/5s-test-backend/core_service/proto"
	kafkaClient "github.com/kawaiiRichard/5s-test-backend/pkg/kafka"
	"github.com/kawaiiRichard/5s-test-backend/pkg/logger"
)
type Service struct {
	log           logger.Logger
	cfg           *config.Config
	kafkaProducer kafkaClient.Producer
	csClient      coreService.CoreServiceClient
	weatherClient coreService.WeatherServiceClient
	Commands      *commands.Commands
}
func NewAppService(
	log logger.Logger,
	cfg *config.Config,
	kafkaProducer kafkaClient.Producer,
	csClient coreService.CoreServiceClient,
	weatherClient coreService.WeatherServiceClient,
) *Service {
	deleteProductHandler := commands.NewDeleteProductHandler(log, cfg, kafkaProducer)
	
	updateProductHandler := commands.NewUpdateProductHandler(log, cfg, kafkaProducer)
	
	invoiceHandlersListHandler := commands.NewInvoiceHandlersListHandler(log, cfg, csClient)
	
	getWeatherHandler := commands.NewGetWeatherHandler(log, weatherClient)

	cmds := commands.NewCommands(
		invoiceHandlersListHandler,
		updateProductHandler,
		deleteProductHandler,
		getWeatherHandler,
	)

	return &Service{
		log:           log,
		cfg:           cfg,
		kafkaProducer: kafkaProducer,
		csClient:      csClient,
		weatherClient: weatherClient,
		Commands:      cmds,
	}
}
