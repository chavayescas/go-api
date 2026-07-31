package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBName string
	Port   string
}

func Load() Config {

	godotenv.Load()

	return Config{
		DBName: os.Getenv("DB_NAME"),
		Port:   os.Getenv("PORT"),
	}
}
