package service

import (
	"github.com/kawaiiRichard/5s-test-backend/core_service/config"
	"github.com/kawaiiRichard/5s-test-backend/core_service/internal/app/commands"
	"github.com/kawaiiRichard/5s-test-backend/core_service/internal/app/repository"
	"github.com/kawaiiRichard/5s-test-backend/pkg/logger"
)

type Service struct {
	Commands *commands.Commands
}

func NewAppService(
	log logger.Logger,
	cfg *config.Config,
	redisRepo repository.CacheRepository,
	cloakRepo repository.IDMRepository,
	weatherClient *repository.WeatherAPIClient,
) *Service {

	invoiceHandlersListCmdHandler := commands.NewInvoiceHandlersListHandler(log, cfg, redisRepo)
	deleteProductCmdHandler := commands.NewDeleteProductCmdHandler(log, cfg, redisRepo)
	updateProductCmdHandler := commands.NewUpdateProductCmdHandler(log, cfg, redisRepo)
	getWeatherCmdHandler := commands.NewGetWeatherCmdHandler(log, cfg, weatherClient)

	commands := commands.NewCommands(invoiceHandlersListCmdHandler, updateProductCmdHandler, deleteProductCmdHandler, getWeatherCmdHandler,)

	return &Service{Commands: commands}
}
