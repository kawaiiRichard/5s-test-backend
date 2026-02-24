package dto

type GetWeatherRequest struct {
	City        string `json:"city" query:"city" validate:"required"`
	CountryCode string `json:"country_code" query:"country_code"`
}

type GetWeatherResponse struct {
	Location    string  `json:"location"`
	Temperature float64 `json:"temperature"`
	FeelsLike   float64 `json:"feels_like"`
	Humidity    int32   `json:"humidity"`
	Pressure    int32   `json:"pressure"`
	Description string  `json:"description"`
	WindSpeed   float64 `json:"wind_speed"`
	Country     string  `json:"country"`
}