package service

import (
	coreService "github.com/kawaiiRichard/5s-test-backend/core_service/proto"
	"github.com/kawaiiRichard/5s-test-backend/graphql_service/config"
	"github.com/kawaiiRichard/5s-test-backend/graphql_service/internal/app/mutations"
	"github.com/kawaiiRichard/5s-test-backend/graphql_service/internal/app/queries"
	kafkaClient "github.com/kawaiiRichard/5s-test-backend/pkg/kafka"
	"github.com/kawaiiRichard/5s-test-backend/pkg/logger"
)

type BugsService struct {
	Mutations *mutations.Mutations
	Queries   *queries.Queries
}

func NewBugsService(
	log logger.Logger,
	cfg *config.Config,
	kafkaProducer kafkaClient.Producer,
	coreClient coreService.CoreServiceClient,
) *BugsService {

	createBugHandler := mutations.NewCreateBugHandler(log, cfg, kafkaProducer, coreClient)

	getBugsHandler := queries.NewGetBugsHandler(log, cfg, coreClient)

	m := mutations.NewMutations(createBugHandler)
	q := queries.NewQueries(getBugsHandler)

	return &BugsService{Mutations: m, Queries: q}
}
