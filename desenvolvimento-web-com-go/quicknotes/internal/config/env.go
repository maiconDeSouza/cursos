package config

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

type Env struct {
	SERVER_PORT string
}

func InitENV() *Env {
	err := godotenv.Load()
	if err != nil {
		slog.Error("Error loading .env file")
		os.Exit(1)
	}

	return &Env{
		SERVER_PORT: os.Getenv("SERVER_PORT"),
	}
}
