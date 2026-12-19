package model

import (
	"time"
	"uuid"
)

type User struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Email     string    `gorm:"type:text;not null"`
	Password  string    `gorm:"type:text;not null"`
	Active    bool      `gorm:"type:boolean;not null;default:false"`
	CreatedAt time.Time `gorm:"type:timestamp"`
	UpdatedAt time.Time `gorm:"type:timestamp"`
}

type UserRequest struct {
	Email          string `validate:"required,email"`
	Password       string `validate:"required,min=8,max=64"`
	ReapetPassword string `validate:"required,min=8,max=64"`
}
