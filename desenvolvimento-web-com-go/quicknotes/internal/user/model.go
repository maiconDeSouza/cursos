package user

import (
	"strings"
	"time"
	"uuid"

	"gorm.io/gorm"
)

type User struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Email     string    `gorm:"type:varchar(255);uniqueIndex;not null"`
	Password  string    `gorm:"type:varchar(255);not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

type UseCreateReq struct {
	Email          string `validate:"required,email,max=255"`
	Password       string `validate:"required,min=6,max=25"`
	RepeatPassword string `validate:"required,eqfield=Password"`
}

type UserLoginReq struct {
	Email    string `validate:"required,email,max=255"`
	Password string `validate:"required,min=6,max=25"`
}

func (u *User) BeforeSave(tx *gorm.DB) (err error) {
	u.Email = strings.ToLower(strings.TrimSpace(u.Email))
	return nil
}
