package main

import (
	"flag"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/kawaiiRichard/5s-test-backend/core_service/config"
	"github.com/kawaiiRichard/5s-test-backend/core_service/internal/server"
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
	appLogger.WithName("coreService")

	s := server.NewServer(appLogger, cfg) 
	
	appLogger.Fatal(s.Run()) 
}

func init() {
	if err := godotenv.Load(); err != nil {
		if err := os.Chdir("../../"); err == nil {
			_ = godotenv.Load()
		}
	}
}
