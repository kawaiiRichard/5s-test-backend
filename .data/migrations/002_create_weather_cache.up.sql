CREATE TABLE IF NOT EXISTS weather_cache (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    city VARCHAR(100) NOT NULL,
    country_code VARCHAR(10) NOT NULL,
    temperature NUMERIC(5,2) NOT NULL,
    condition VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(city, country_code)
);

CREATE INDEX idx_weather_city_country ON weather_cache(city, country_code);