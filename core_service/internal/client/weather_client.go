package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/testovoleg/5s-microservice-template/core_service/internal/models"
	"github.com/testovoleg/5s-microservice-template/pkg/logger"
)

type WeatherAPIClient struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	logger     logger.Logger
}

func NewWeatherAPIClient(apiKey string, logger logger.Logger) *WeatherAPIClient {
	return &WeatherAPIClient{
		apiKey:     apiKey,
		baseURL:    "https://api.openweathermap.org/data/2.5",
		httpClient: &http.Client{},
		logger:     logger,
	}
}

func (c *WeatherAPIClient) GetWeather(ctx context.Context, city, countryCode string) (*models.Weather, error) {
	city = strings.ReplaceAll(city, " ", "%20")
    countryCode = strings.ToUpper(strings.TrimSpace(countryCode))
    
    url := fmt.Sprintf("%s/weather?q=%s,%s&appid=%s&units=metric", 
        c.baseURL, city, countryCode, c.apiKey)
    
    // ✅ ЛОГИРУЕМ URL ДЛЯ ОТЛАДКИ
    // c.logger.Infof("🔍 WEATHER API REQUEST URL: %s", url)
    // c.logger.Infof("🔍 API KEY LENGTH: %d", len(c.apiKey))
    // c.logger.Infof("🔍 API KEY PREFIX: %s...", c.apiKey[:5])
    
	c.logger.Infof("🔍 API KEY LENGTH: %d", len(c.apiKey))
	if len(c.apiKey) > 0 {
		c.logger.Infof("🔍 API KEY PREFIX: %s...", c.apiKey[:5])
	} else {
		c.logger.Infof("🔍 API KEY PREFIX: EMPTY!")
	}

    req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
    if err != nil {
        return nil, err
    }

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    // ✅ ЛОГИРУЕМ СТАТУС ОТВЕТА
    c.logger.Infof("🔍 WEATHER API RESPONSE STATUS: %d", resp.StatusCode)

    if resp.StatusCode != http.StatusOK {
        // ✅ ЛОГИРУЕМ ТЕЛО ОТВЕТА ПРИ ОШИБКЕ
        bodyBytes, _ := io.ReadAll(resp.Body)
        c.logger.Errorf("🔍 WEATHER API ERROR BODY: %s", string(bodyBytes))
        return nil, fmt.Errorf("weather API error: %d - %s", resp.StatusCode, string(bodyBytes))
    }
	// city = strings.ReplaceAll(city, " ", "%20")
	// countryCode = strings.ToUpper(strings.TrimSpace(countryCode))

	// url := fmt.Sprintf("%s/weather?q=%s,%s&appid=%s&units=metric", c.baseURL, city, countryCode, c.apiKey)

	// req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	// if err != nil {
	// 	return nil, err
	// }

	// resp, err := c.httpClient.Do(req)
	// if err != nil {
	// 	return nil, err
	// }
	// defer resp.Body.Close()

	// if resp.StatusCode != http.StatusOK {
	// 	return nil, fmt.Errorf("weather API error: %d", resp.StatusCode)
	// }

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

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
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

