package models

type Weather struct {
	City        string  `json:"city"`
	CountryCode string  `json:"country_code"`
	Temperature float64 `json:"temperature"`
	Condition   string  `json:"condition"`
	Humidity    int     `json:"humidity"`  	
	WindSpeed   float64 `json:"wind_speed"`
}