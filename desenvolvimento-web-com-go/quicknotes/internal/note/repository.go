package note

import (
	"uuid"

	"gorm.io/gorm"
)

type RepoNoteInterface interface {
	Create(note Note) error
	FindAllNotes(userID uuid.UUID, notes *[]Note) error
	UserExists(userID uuid.UUID) (bool, error)
	FindNoteByID(id uuid.UUID, note *Note) error
	Update(note Note) error
	Delete(id, userID uuid.UUID) error
}

type RepoNote struct {
	db *gorm.DB
}

func NewNoteRepo(db *gorm.DB) *RepoNote {
	return &RepoNote{db: db}
}

func (r *RepoNote) Create(note Note) error {
	return r.db.Create(&note).Error
}

func (r *RepoNote) FindAllNotes(userID uuid.UUID, notes *[]Note) error {
	if err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(notes).Error; err != nil {
		return err
	}
	return nil
}

func (r *RepoNote) UserExists(userID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.Table("users").Where("id = ?", userID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *RepoNote) FindNoteByID(id uuid.UUID, note *Note) error {
	return r.db.Where("id = ?", id).First(note).Error
}

func (r *RepoNote) Update(note Note) error {
	result := r.db.Model(&Note{}).
		Where("id = ? AND user_id = ?", note.ID, note.UserID).
		Updates(note)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *RepoNote) Delete(id, userID uuid.UUID) error {
	result := r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&Note{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
