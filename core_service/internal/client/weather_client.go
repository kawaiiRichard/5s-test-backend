package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/testovoleg/5s-microservice-template/core_service/internal/models"
	"github.com/testovoleg/5s-microservice-template/pkg/logger"
)

type WeatherAPIClient struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	logger     logger.Logger
}

func NewWeatherAPIClient(apiKey, baseURL string, logger logger.Logger) *WeatherAPIClient {
	return &WeatherAPIClient{
		apiKey:     strings.TrimSpace(apiKey), 
		baseURL:    strings.TrimSpace(baseURL), 
		httpClient: &http.Client{Timeout: 10 * time.Second},
		logger:     logger,
	}
}

func (c *WeatherAPIClient) GetWeather(ctx context.Context, city, countryCode string) (*models.Weather, error) {
	city = strings.TrimSpace(city)
	countryCode = strings.ToUpper(strings.TrimSpace(countryCode))

	url := fmt.Sprintf("%s/weather?q=%s,%s&appid=%s&units=metric",
		c.baseURL, 
		city,
		countryCode,
		c.apiKey,
	)

	c.logger.Infof("🔍 Weather API request: city=%s, country=%s", city, countryCode)
	c.logger.Debugf("🔍 Full URL (truncated key): %s&appid=%s...", c.baseURL, c.apiKey[:5])

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	c.logger.Infof("🔍 Weather API response: status=%d, body=%s", resp.StatusCode, string(bodyBytes))

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("weather API error: %d - %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		Name string `json:"name"`
		Sys  struct {
			Country string `json:"country"`
		} `json:"sys"`
		Main struct {
			Temp     float64 `json:"temp"`
			Humidity int     `json:"humidity"`
		} `json:"main"`
		Weather []struct {
			Description string `json:"description"`
		} `json:"weather"`
		Wind struct {
			Speed float64 `json:"speed"`
		} `json:"wind"`
	}

	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(result.Weather) == 0 {
		return nil, fmt.Errorf("no weather data returned")
	}

	return &models.Weather{
		City:        result.Name,
		CountryCode: result.Sys.Country,
		Temperature: result.Main.Temp,
		Condition:   result.Weather[0].Description,
		Humidity:    result.Main.Humidity,
		WindSpeed:   result.Wind.Speed,
	}, nil
}
