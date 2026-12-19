package repository

import (
	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/mvc/model"
	"gorm.io/gorm"
)

type UserInterface interface {
	Create(user *model.User) error
}

type UserRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(user *model.User) error {
	result := r.db.Create(user)
	if result.Error != nil {
		return result.Error
	}

	return nil
}
