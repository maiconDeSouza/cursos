package controller

import (
	"fmt"
	"net/http"
	"strings"
	"uuid"

	"github.com/go-playground/validator/v10"
	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/config"
	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/mvc/model"
	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/mvc/model/repository"
)

var validate = validator.New()

type ControllerInterface interface {
	GetNotesAll() ([]model.Note, *config.Apperr)
	GetNoteByID(idString string) (*model.Note, *config.Apperr)
	NewNote(title, content string) *config.Apperr
	DeleteNoteByID(idString string) *config.Apperr
	UpdateNoteByID(idString, title, content, color string) *config.Apperr
	CreateUser(userReq *model.UserRequest) *config.Apperr
}

type Controller struct {
	noteRepo repository.NoteInterface
	userRepo repository.UserInterface
}

func NewController(noteRepo repository.NoteInterface, userRepo repository.UserInterface) *Controller {
	return &Controller{
		noteRepo: noteRepo,
		userRepo: userRepo,
	}
}

func (c *Controller) GetNotesAll() ([]model.Note, *config.Apperr) {
	notes, err := c.noteRepo.FindAll()
	if err != nil {
		apperr := config.NewApperr(err, http.StatusInternalServerError)
		return nil, apperr
	}
	return notes, nil
}

func (c *Controller) GetNoteByID(idString string) (*model.Note, *config.Apperr) {
	id, err := uuid.Parse(idString)
	if err != nil {
		apperr := config.NewApperr(fmt.Errorf("UUID inválido"), http.StatusBadRequest)
		return nil, apperr
	}

	note, err := c.noteRepo.FindByID(id)
	if err != nil {
		apperr := config.NewApperr(err, http.StatusInternalServerError)
		return nil, apperr
	}

	if note == nil {
		apperr := config.NewApperr(fmt.Errorf("Nota não encontrado"), http.StatusNotFound)
		return nil, apperr
	}

	return note, nil
}

func (c *Controller) NewNote(title, content string) *config.Apperr {
	t := strings.TrimSpace(title)
	co := strings.TrimSpace(content)

	if t == "" || co == "" {
		return config.NewApperr(fmt.Errorf("Preencha os dois campos"), http.StatusBadRequest)
	}

	note := model.Note{
		Title:   title,
		Content: content,
		Color:   "#f9fafb",
	}

	err := c.noteRepo.Create(&note)
	if err != nil {
		apperr := config.NewApperr(err, http.StatusInternalServerError)
		return apperr
	}
	return nil
}

func (c *Controller) DeleteNoteByID(idString string) *config.Apperr {
	id, err := uuid.Parse(idString)
	if err != nil {
		apperr := config.NewApperr(fmt.Errorf("UUID inválido"), http.StatusBadRequest)
		return apperr
	}

	if err := c.noteRepo.DeleteByID(id); err != nil {
		apperr := config.NewApperr(err, http.StatusInternalServerError)
		return apperr
	}

	return nil
}

func (c *Controller) UpdateNoteByID(idString, title, content, color string) *config.Apperr {
	id, err := uuid.Parse(idString)
	if err != nil {
		apperr := config.NewApperr(fmt.Errorf("UUID inválido"), http.StatusBadRequest)
		return apperr
	}

	t := strings.TrimSpace(title)
	co := strings.TrimSpace(content)

	if t == "" || co == "" {
		return config.NewApperr(fmt.Errorf("Preencha os dois campos"), http.StatusBadRequest)
	}

	note := model.Note{
		ID:      id,
		Title:   t,
		Content: co,
		Color:   color,
	}

	if err := c.noteRepo.UpdateByID(id, note); err != nil {
		return config.NewApperr(fmt.Errorf("Erro no servidor"), http.StatusInternalServerError)
	}

	return nil
}

func (c *Controller) CreateUser(userReq *model.UserRequest) *config.Apperr {
	if err := validate.Struct(userReq); err != nil {
		return config.NewApperr(err, http.StatusBadRequest)
	}

	if userReq.Password != userReq.ReapetPassword {
		return config.NewApperr(fmt.Errorf("As senhas tem que ser iguais"), http.StatusBadRequest)
	}

	user := &model.User{
		Email:    userReq.Email,
		Password: userReq.Password,
	}

	if err := c.userRepo.Create(user); err != nil {
		return config.NewApperr(fmt.Errorf("Erro no servidor"), http.StatusInternalServerError)
	}

	return nil
}
