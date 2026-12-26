package note

import (
	"errors"
	"uuid"

	"github.com/go-playground/validator/v10"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/platform/apperr"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/platform/appvalidator"
	"gorm.io/gorm"
)

type ServiceNoteInterface interface {
	CreateNote(userID uuid.UUID, title, content, color string) *apperr.Error
	GetAllNotes(id uuid.UUID) ([]Note, *apperr.Error)
	UserExists(id uuid.UUID) (bool, *apperr.Error)
	GetNoteByID(id uuid.UUID) (*Note, *apperr.Error)
	UpdateNote(userID, id uuid.UUID, title, content, color string) *apperr.Error
	DeleteNote(userID, id uuid.UUID) *apperr.Error
}

type ServiceNote struct {
	repo     RepoNoteInterface
	validate *validator.Validate
}

func NewServiceNote(repo RepoNoteInterface) *ServiceNote {
	return &ServiceNote{
		repo:     repo,
		validate: validator.New(validator.WithRequiredStructEnabled()),
	}
}

func (s *ServiceNote) CreateNote(userID uuid.UUID, title, content, color string) *apperr.Error {
	req := NoteReq{
		UserID:  userID,
		Title:   title,
		Content: content,
		Color:   color,
	}
	if err := s.validate.Struct(req); err != nil {
		msg := "Campos Inválidos!"
		fieldErrors := appvalidator.ParseFieldErrors(err)
		e := apperr.NewError(apperr.TypeValidation, msg, fieldErrors, err)

		return e
	}

	note := Note{
		UserID:  req.UserID,
		Title:   req.Title,
		Content: req.Content,
		Color:   req.Color,
	}

	if err := s.repo.Create(note); err != nil {
		msg := "Erro no servidor"
		e := apperr.NewError(apperr.TypeInternal, msg, nil, err)

		return e
	}

	return nil
}

func (s *ServiceNote) GetAllNotes(id uuid.UUID) ([]Note, *apperr.Error) {
	notes := &[]Note{}
	if err := s.repo.FindAllNotes(id, notes); err != nil {
		msg := "Erro no Servidor!"
		e := apperr.NewError(apperr.TypeInternal, msg, nil, err)
		return nil, e
	}

	return *notes, nil
}

func (s *ServiceNote) UserExists(userID uuid.UUID) (bool, *apperr.Error) {
	exist, err := s.repo.UserExists(userID)
	if err != nil {
		msg := "Erro no Servidor!"
		e := apperr.NewError(apperr.TypeInternal, msg, nil, err)
		return exist, e
	}
	return exist, nil
}

func (s *ServiceNote) GetNoteByID(id uuid.UUID) (*Note, *apperr.Error) {
	note := Note{}
	err := s.repo.FindNoteByID(id, &note)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			msg := "Nota não encontrada"
			e := apperr.NewError(apperr.TypeNotFound, msg, nil, err)
			return nil, e
		}
		msg := "Erro no Servidor!"
		e := apperr.NewError(apperr.TypeInternal, msg, nil, err)
		return nil, e
	}

	return &note, nil
}

func (s *ServiceNote) UpdateNote(userID, id uuid.UUID, title, content, color string) *apperr.Error {
	req := NoteReq{
		UserID:  userID,
		Title:   title,
		Content: content,
		Color:   color,
	}
	if err := s.validate.Struct(req); err != nil {
		msg := "Campos Inválidos!"
		fieldErrors := appvalidator.ParseFieldErrors(err)
		e := apperr.NewError(apperr.TypeValidation, msg, fieldErrors, err)

		return e
	}

	note := Note{
		ID:      id,
		UserID:  req.UserID,
		Title:   req.Title,
		Content: req.Content,
		Color:   req.Color,
	}

	if err := s.repo.Update(note); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			msg := "Nota não encontrada"
			e := apperr.NewError(apperr.TypeNotFound, msg, nil, err)

			return e
		}
		msg := "Erro no servidor"
		e := apperr.NewError(apperr.TypeInternal, msg, nil, err)

		return e
	}

	return nil
}

func (s *ServiceNote) DeleteNote(userID, id uuid.UUID) *apperr.Error {
	if err := s.repo.Delete(id, userID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			msg := "Nota não encontrada"
			e := apperr.NewError(apperr.TypeNotFound, msg, nil, err)
			return e
		}

		msg := "Erro no servidor"
		e := apperr.NewError(apperr.TypeInternal, msg, nil, err)

		return e
	}

	return nil
}
