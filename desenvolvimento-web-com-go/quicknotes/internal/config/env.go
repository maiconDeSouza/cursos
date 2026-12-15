package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Env struct {
	SERVER_PORT   string
	DATABASE_URL  string
	POSTGRES_PORT string
}

func InitENV() (*Env, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, err
	}

	return &Env{
		SERVER_PORT:   os.Getenv("SERVER_PORT"),
		DATABASE_URL:  os.Getenv("DATABASE_URL"),
		POSTGRES_PORT: os.Getenv("POSTGRES_PORT"),
	}, nil
}
