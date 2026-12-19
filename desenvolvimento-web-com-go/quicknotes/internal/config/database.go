package config

import (
	"log/slog"

	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/mvc/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDB(env *Env) (*gorm.DB, error) {
	dsn := env.DATABASE_URL

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	err = db.AutoMigrate(&model.Note{})
	if err != nil {
		return nil, err
	}

	err = db.AutoMigrate(&model.User{})
	if err != nil {
		return nil, err
	}

	slog.Info("Banco de dados Postgres subiu!", "Na porta", env.POSTGRES_PORT)
	return db, nil
}
