package commands

import (
	"context"
	"time"

	"github.com/kawaiiRichard/5s-test-backend/api_gateway_service/config"
	kafkaClient "github.com/kawaiiRichard/5s-test-backend/pkg/kafka"
	"github.com/kawaiiRichard/5s-test-backend/pkg/logger"
	"github.com/kawaiiRichard/5s-test-backend/pkg/tracing"
	kafkaMessages "github.com/kawaiiRichard/5s-test-backend/proto/kafka"
	"github.com/segmentio/kafka-go"
	"google.golang.org/protobuf/proto"
)

type DeleteProductCmdHandler interface {
	Handle(ctx context.Context, command *DeleteProductCommand) error
}

type deleteProductHandler struct {
	log           logger.Logger
	cfg           *config.Config
	kafkaProducer kafkaClient.Producer
}

func NewDeleteProductHandler(log logger.Logger, cfg *config.Config, kafkaProducer kafkaClient.Producer) *deleteProductHandler {
	return &deleteProductHandler{log: log, cfg: cfg, kafkaProducer: kafkaProducer}
}

func (c *deleteProductHandler) Handle(ctx context.Context, command *DeleteProductCommand) error {
	ctx, span := tracing.StartSpan(ctx, "deleteProductHandler.Handle")
	defer span.End()

	createDto := &kafkaMessages.ProductDelete{ProductID: command.ProductID.String()}

	dtoBytes, err := proto.Marshal(createDto)
	if err != nil {
		return err
	}

	return c.kafkaProducer.PublishMessage(ctx, kafka.Message{
		Topic:   c.cfg.KafkaTopics.ProductDelete.TopicName,
		Value:   dtoBytes,
		Time:    time.Now().UTC(),
		Headers: tracing.GetKafkaTracingHeadersFromSpanCtx(ctx),
	})
}
