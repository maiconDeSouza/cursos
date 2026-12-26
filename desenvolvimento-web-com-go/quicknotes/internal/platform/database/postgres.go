package database

import (
	"errors"
	"fmt"

	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/config"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/note"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/platform/applogger"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/user"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDB(env *config.Env) (*gorm.DB, error) {
	dsn := env.DatabaseURL

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	if err := sqlDB.Ping(); err != nil {
		if closeErr := sqlDB.Close(); closeErr != nil {
			return nil, errors.Join(err, fmt.Errorf("erro ao fechar pool: %w", closeErr))
		}
		return nil, err
	}

	if err := db.AutoMigrate(&user.User{}, &note.Note{}); err != nil {
		if closeErr := sqlDB.Close(); closeErr != nil {
			return nil, errors.Join(err, fmt.Errorf("erro ao fechar pool: %w", closeErr))
		}
		return nil, err
	}

	applogger.InfoLogger.Info("Banco de dados conectado", "port", env.PostgresPort)
	return db, nil
}
