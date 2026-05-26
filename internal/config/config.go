package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	App
	Currency
}

type App struct {
	ServiceName string
	Version     string
	Author      string
	Port        string
	Environment string
}

type Currency struct {
	URL string
}

func NewConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("Can't find ENV. Using default values")
	}
	return &Config{
		App: App{
			ServiceName: getENV("SERVICE_NAME", "currency", false),
			Version:     getENV("VERSION", "1.0.0", false),
			Author:      getENV("AUTHOR", "m.nasonov", false),
			Port:        ":" + getENV("PORT", "8000", false),
			Environment: getENV("APP_ENVIRONMENT", "local", false),
		},
		Currency: Currency{
			URL: getENV("CURRENCY_URL", "https://www.cbr.ru/scripts/XML_daily_eng.asp", false),
		},
	}
}

func getENV(key, defaultValue string, required bool) string {
	value := os.Getenv(key)
	if value == "" {
		if required {
			panic("Error! Required ENV missing!")
		}
		value = defaultValue
	}
	return value
}
