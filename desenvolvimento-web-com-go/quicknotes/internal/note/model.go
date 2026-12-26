package note

import (
	"time"
	"uuid"

	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/user"
)

type Note struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index"`
	User      user.User `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Title     string    `gorm:"type:varchar(255);not null"`
	Content   string    `gorm:"type:text"`
	Color     string    `gorm:"type:varchar(7);not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

type NoteReq struct {
	UserID  uuid.UUID `validate:"required"`
	Title   string    `validate:"required,min=3,max=255"`
	Content string    `validate:"max=5000"`
	Color   string    `validate:"required,hexcolor,len=7"`
}
