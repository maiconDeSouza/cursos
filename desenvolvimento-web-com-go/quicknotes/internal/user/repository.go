package user

import "gorm.io/gorm"

type RepoUserInterface interface {
	Create(user User) error
	FindByEmail(email string, user *User) error
}

type RepoUser struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *RepoUser {
	return &RepoUser{db: db}
}

func (r *RepoUser) Create(note User) error {
	return r.db.Create(&note).Error
}

func (r *RepoUser) FindByEmail(email string, user *User) error {
	return r.db.Where("email = ?", email).First(user).Error
}
