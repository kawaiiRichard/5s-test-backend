package commands

import (
	"context"

	"github.com/kawaiiRichard/5s-test-backend/core_service/config"
	"github.com/kawaiiRichard/5s-test-backend/core_service/internal/app/repository"
	"github.com/kawaiiRichard/5s-test-backend/pkg/logger"
)

type UpdateProductCmdHandler interface {
	Handle(ctx context.Context, command *UpdateProductCommand) error
}

type updateProductCmdHandler struct {
	log       logger.Logger
	cfg       *config.Config
	redisRepo repository.CacheRepository
}

func NewUpdateProductCmdHandler(log logger.Logger, cfg *config.Config, redisRepo repository.CacheRepository) *updateProductCmdHandler {
	return &updateProductCmdHandler{log: log, cfg: cfg, redisRepo: redisRepo}
}

func (c *updateProductCmdHandler) Handle(ctx context.Context, command *UpdateProductCommand) error {
	// ctx, span := tracing.StartSpan(ctx, "updateProductCmdHandler.Handle")
	// defer span.End()

	// product := &models.Product{
	// 	ProductID:   command.ProductID,
	// 	Name:        command.Name,
	// 	Description: command.Description,
	// 	Price:       command.Price,
	// 	UpdatedAt:   command.UpdatedAt,
	// }

	// c.redisRepo.PutProduct(ctx, updated.ProductID, updated)
	return nil
}
