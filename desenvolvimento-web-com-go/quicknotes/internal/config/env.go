package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Env struct {
	ServerPort   string
	DatabaseURL  string
	PostgresPort string
	CookieAuth   string
}

func InitENV() (*Env, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, err
	}
	sp := os.Getenv("SERVER_PORT")
	du := os.Getenv("DATABASE_URL")
	pp := os.Getenv("POSTGRES_PORT")
	ca := os.Getenv("COOKIE_AUTH")

	if blank := isBlank(sp, du, pp, ca); blank {
		return nil, fmt.Errorf("Uma ou mais variáveis de ambiente obrigatórias não foram definidas ou estão vazias no arquivo .env.")
	}

	return &Env{
		ServerPort:   sp,
		DatabaseURL:  du,
		PostgresPort: pp,
		CookieAuth:   ca,
	}, nil
}

func isBlank(str ...string) bool {
	blank := false

	for _, s := range str {
		if strings.TrimSpace(s) == "" {
			blank = true
		}
	}

	return blank
}
