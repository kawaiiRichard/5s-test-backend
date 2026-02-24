package commands

import (
	"context"

	"github.com/kawaiiRichard/5s-test-backend/core_service/config"
	"github.com/kawaiiRichard/5s-test-backend/core_service/internal/app/repository"
	"github.com/kawaiiRichard/5s-test-backend/core_service/internal/models"
	"github.com/kawaiiRichard/5s-test-backend/pkg/logger"
)

type InvoiceHandlersListCmdHandler interface {
	Handle(ctx context.Context, command *InvoiceHandlersListCommand) ([]*models.InvoiceHandler, error)
}

type invoiceHandlersListHandler struct {
	log       logger.Logger
	cfg       *config.Config
	redisRepo repository.CacheRepository
}

func NewInvoiceHandlersListHandler(log logger.Logger, cfg *config.Config, redisRepo repository.CacheRepository) *invoiceHandlersListHandler {
	return &invoiceHandlersListHandler{log: log, cfg: cfg, redisRepo: redisRepo}
}

func (c *invoiceHandlersListHandler) Handle(ctx context.Context, command *InvoiceHandlersListCommand) ([]*models.InvoiceHandler, error) {
	// ctx, span := tracing.StartSpan(ctx, "invoiceHandlersListHandler.Handle")
	// defer span.End()

	// product := &models.Product{
	// 	ProductID:   command.ProductID,
	// 	Name:        command.Name,
	// 	Description: command.Description,
	// 	Price:       command.Price,
	// 	CreatedAt:   command.CreatedAt,
	// 	UpdatedAt:   command.UpdatedAt,
	// }

	// created, err := c.mongoRepo.CreateProduct(ctx, product)
	// if err != nil {
	// 	return err
	// }

	// c.redisRepo.PutProduct(ctx, created.ProductID, created)
	return nil, nil
}
