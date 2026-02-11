package server

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/heptiolabs/healthcheck"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/pkg/errors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/testovoleg/5s-microservice-template/core_service/internal/app/commands"
	"github.com/testovoleg/5s-microservice-template/pkg/constants"
	kafkaClient "github.com/testovoleg/5s-microservice-template/pkg/kafka"
)

const (
	stackSize = 1 << 10 // 1 KB
)

func (s *server) connectKafkaBrokers(ctx context.Context) error {
	kafkaConn, err := kafkaClient.NewKafkaConn(ctx, s.cfg.Kafka)
	if err != nil {
		return errors.Wrap(err, "kafka.NewKafkaCon")
	}

	s.kafkaConn = kafkaConn

	brokers, err := kafkaConn.Brokers()
	if err != nil {
		return errors.Wrap(err, "kafkaConn.Brokers")
	}

	s.log.Infof("kafka connected to brokers: %+v", brokers)

	return nil
}

func (s *server) getConsumerGroupTopics() []string {
	return []string{
		s.cfg.KafkaTopics.ProductCreated.TopicName,
		s.cfg.KafkaTopics.ProductUpdated.TopicName,
		s.cfg.KafkaTopics.ProductDeleted.TopicName,
	}
}

// fixPort добавляет двоеточие к порту если его нет
func fixPort(port string) string {
	if port == "" {
		return ":3003" // дефолтный порт
	}
	
	// Если порт уже начинается с двоеточия, возвращаем как есть
	if strings.HasPrefix(port, ":") {
		return port
	}
	
	// Если это просто число, добавляем двоеточие
	return ":" + port
}

func (s *server) runHTTPAndHealthCheck(ctx context.Context) {
	// Создаем Echo сервер для HTTP API
	e := echo.New()
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogURI:    true,
		LogStatus: true,
		LogMethod: true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			s.log.Infof("HTTP %s %s %d", v.Method, v.URI, v.Status)
			return nil
		},
	}))

	// Health check endpoints
	health := healthcheck.NewHandler()
	health.AddLivenessCheck(s.cfg.ServiceName, healthcheck.AsyncWithContext(ctx, func() error {
		return nil
	}, time.Duration(s.cfg.Probes.CheckIntervalSeconds)*time.Second))

	health.AddReadinessCheck(constants.Redis, healthcheck.AsyncWithContext(ctx, func() error {
		return s.redisClient.Ping(ctx).Err()
	}, time.Duration(s.cfg.Probes.CheckIntervalSeconds)*time.Second))

	health.AddReadinessCheck(constants.Kafka, healthcheck.AsyncWithContext(ctx, func() error {
		_, err := s.kafkaConn.Brokers()
		if err != nil {
			return err
		}
		return nil
	}, time.Duration(s.cfg.Probes.CheckIntervalSeconds)*time.Second))

	// Регистрируем health check endpoints в Echo
	e.GET(s.cfg.Probes.ReadinessPath, echo.WrapHandler(health))
	e.GET(s.cfg.Probes.LivenessPath, echo.WrapHandler(health))

	// Weather HTTP endpoint - теперь вызывает команду через общий сервис
	e.GET("/weather", func(c echo.Context) error {
		city := c.QueryParam("city")
		country := c.QueryParam("country_code")
		
		if city == "" || country == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "city and country_code are required",
			})
		}

		// Используем команду через общий сервис
		weather, err := s.svc.Commands.GetWeather.Handle(
			c.Request().Context(),
			commands.NewGetWeatherCommand(city, country),
		)
		
		if err != nil {
			s.log.Errorf("Failed to get weather: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": err.Error(),
			})
		}

		return c.JSON(http.StatusOK, weather)
	})

	// Metrics
	if s.cfg.Probes.PrometheusPath != "" && s.cfg.Probes.PrometheusPort != "" {
		metricsServer := echo.New()
		go func() {
			metricsServer.Use(middleware.Recover())
			metricsServer.GET(s.cfg.Probes.PrometheusPath, echo.WrapHandler(promhttp.Handler()))
			port := fixPort(s.cfg.Probes.PrometheusPort)
			s.log.Infof("Metrics server is running on port: %s", port)
			if err := metricsServer.Start(port); err != nil {
				s.log.Errorf("Metrics server error: %v", err)
			}
		}()
	}

	// Запускаем основной HTTP сервер
	go func() {
		port := fixPort(s.cfg.Probes.Port)
		s.log.Infof("HTTP server (API + Health) listening on port: %s", port)
		if err := e.Start(port); err != nil && err != http.ErrServerClosed {
			s.log.Errorf("HTTP server error: %v", err)
		}
	}()
}
