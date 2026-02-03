package main

import (
	"flag"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/testovoleg/5s-microservice-template/core_service/config"
	"github.com/testovoleg/5s-microservice-template/core_service/internal/server"
	"github.com/testovoleg/5s-microservice-template/pkg/logger"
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
