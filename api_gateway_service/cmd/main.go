package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/testovoleg/5s-microservice-template/api_gateway_service/config"
	"github.com/testovoleg/5s-microservice-template/api_gateway_service/internal/server"
	_ "github.com/testovoleg/5s-microservice-template/docs"
	"github.com/testovoleg/5s-microservice-template/pkg/logger"
)

// @title API Gateway Service
// @version 1.0
// @description 5Systems API Gateway
// @host localhost:5001
// @BasePath /v1
// @schemes http
//
// @contact.name Oleg Testov
// @contact.url https://github.com/testovoleg
// @contact.email o.testov@5systems.ru
//
// @securityDefinitions.apikey BearerToken
// @in header
// @name Authorization
// @description Bearer token. Example: 'Bearer xxxxxxxxxxxxxxxx'
func main() {
	flag.Parse()

	cfg, err := config.InitConfig()
	if err != nil {
		log.Fatal(err)
	}

	appLogger := logger.NewAppLogger(cfg.Logger)
	appLogger.InitLogger()
	appLogger.WithName("ApiGateway")

	s := server.NewServer(appLogger, cfg)
	appLogger.Fatal(s.Run())
}

func init() {
	if err := godotenv.Load(); err != nil {
		os.Chdir("../../")
		if err := godotenv.Load(); err != nil {
			fmt.Printf("No .env file found")
		}
	}
}
