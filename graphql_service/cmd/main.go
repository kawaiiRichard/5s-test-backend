package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/kawaiiRichard/5s-test-backend/graphql_service/config"
	"github.com/kawaiiRichard/5s-test-backend/graphql_service/internal/server"
	"github.com/kawaiiRichard/5s-test-backend/pkg/logger"
)

func main() {
	flag.Parse()

	cfg, err := config.InitConfig()
	if err != nil {
		log.Fatal(err)
	}

	appLogger := logger.NewAppLogger(cfg.Logger)
	appLogger.InitLogger()
	appLogger.WithName("GraphQLServer")

	s := server.NewServer(appLogger, cfg)
	appLogger.Fatal(s.Run())
}

func init() {
	//init env
	if err := godotenv.Load(); err != nil {
		os.Chdir("../../")
		if err := godotenv.Load(); err != nil {
			fmt.Printf("No .env file found")
		}
	}
}
