package repository

import (
	"uuid"

	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/mvc/model"
	"gorm.io/gorm"
)

type NoteInterface interface {
	FindAll() ([]model.Note, error)
	Create(note *model.Note) error
	FindByID(id uuid.UUID) (*model.Note, error)
	DeleteByID(id uuid.UUID) error
	UpdateByID(id uuid.UUID, note model.Note) error
}

type NoteRepo struct {
	db *gorm.DB
}

func NewNoteRepo(db *gorm.DB) *NoteRepo {
	return &NoteRepo{db: db}
}

func (r *NoteRepo) Create(note *model.Note) error {
	result := r.db.Create(note)
	if result.Error != nil {
		return result.Error
	}

	return nil
}

func (r *NoteRepo) FindAll() ([]model.Note, error) {
	var notes []model.Note

	result := r.db.Find(&notes)
	if result.Error != nil {
		return nil, result.Error
	}

	return notes, nil
}

func (r *NoteRepo) FindByID(id uuid.UUID) (*model.Note, error) {
	var note model.Note

	result := r.db.First(&note, "id = ?", id)
	if result.Error != nil {
		return nil, result.Error
	}

	return &note, nil
}

func (r *NoteRepo) DeleteByID(id uuid.UUID) error {
	result := r.db.Delete(&model.Note{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}

	return nil
}

func (r *NoteRepo) UpdateByID(id uuid.UUID, note model.Note) error {
	result := r.db.Model(&model.Note{}).Where("id = ?", id).Updates(note)
	if result.Error != nil {
		return result.Error
	}

	return nil
}
