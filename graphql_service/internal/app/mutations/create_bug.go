package mutations

import (
	"context"

	coreService "github.com/kawaiiRichard/5s-test-backend/core_service/proto"
	"github.com/kawaiiRichard/5s-test-backend/graphql_service/config"
	model "github.com/kawaiiRichard/5s-test-backend/graphql_service/internal/graph_model"
	kafkaClient "github.com/kawaiiRichard/5s-test-backend/pkg/kafka"
	"github.com/kawaiiRichard/5s-test-backend/pkg/logger"
	"github.com/kawaiiRichard/5s-test-backend/pkg/tracing"
)

type CreateBugHandler interface {
	Handle(ctx context.Context, command *CreateBugCommand) (*model.Bug, error)
}

type createBugHandler struct {
	log           logger.Logger
	cfg           *config.Config
	kafkaProducer kafkaClient.Producer
	coreClient    coreService.CoreServiceClient
}

func NewCreateBugHandler(
	log logger.Logger,
	cfg *config.Config,
	kafkaProducer kafkaClient.Producer,
	coreClient coreService.CoreServiceClient,
) *createBugHandler {
	return &createBugHandler{
		log:           log,
		cfg:           cfg,
		kafkaProducer: kafkaProducer,
		coreClient:    coreClient,
	}
}

func (c *createBugHandler) Handle(ctx context.Context, command *CreateBugCommand) (*model.Bug, error) {
	ctx, span := tracing.StartSpan(ctx, "createBugHandler.Handle")
	defer span.End()

	ctx = tracing.InjectTextMapCarrierToGrpcMetaData(ctx, span.SpanContext())
	// res, err := c.coreClient.CreateBug(ctx, &coreService.CreateBugReq{
	// 	AccessToken:        command.AccessToken,
	// 	Name:               command.Name,
	// 	Description:        command.Description,
	// 	CreateForReleaseID: command.CreateForReleaseID,
	// 	FileID:             command.Files,
	// })
	// if err != nil {
	// 	return nil, err
	// }

	// bug := res.GetBug()

	// if len(command.Files) == 0 {
	// 	return model.BugFromGrpcMessage(bug), nil
	// }

	// createPreviewDto := &kafkaMessages.UploadedFiles{
	// 	BugID:     bug.BugID,
	// 	CommentID: "",
	// 	FileID:    command.Files,
	// }

	// dtoBytes, err := proto.Marshal(createPreviewDto)
	// if err != nil {
	// 	return nil, err
	// }

	// err = c.kafkaProducer.PublishMessage(ctx, kafka.Message{
	// 	Topic:   c.cfg.KafkaTopics.FileUploaded.TopicName,
	// 	Value:   dtoBytes,
	// 	Time:    time.Now().UTC(),
	// 	Headers: tracing.GetKafkaTracingHeadersFromSpanCtx(ctx),
	// })

	// return model.BugFromGrpcMessage(bug), nil
	return nil, nil
}
