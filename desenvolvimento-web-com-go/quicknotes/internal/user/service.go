package user

import (
	"strings"

	"github.com/alexedwards/argon2id"
	"github.com/go-playground/validator/v10"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/platform/apperr"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/platform/appvalidator"
)

type ServiceUserInterface interface {
	CreateUser(email, password, repeatPassword string) *apperr.Error
	LoginUser(email, password string) (*User, *apperr.Error)
}

type ServiceUser struct {
	repo     RepoUserInterface
	validate *validator.Validate
}

func NewServiceUser(repo RepoUserInterface) *ServiceUser {
	return &ServiceUser{
		repo:     repo,
		validate: validator.New(validator.WithRequiredStructEnabled()),
	}
}

func (s *ServiceUser) CreateUser(email, password, repeatPassword string) *apperr.Error {
	userReq := UseCreateReq{
		Email:          strings.TrimSpace(email),
		Password:       strings.TrimSpace(password),
		RepeatPassword: strings.TrimSpace(repeatPassword),
	}
	if err := s.validate.Struct(userReq); err != nil {
		msg := "Campos Inválidos!"
		fieldErrors := appvalidator.ParseFieldErrors(err)
		e := apperr.NewError(apperr.TypeValidation, msg, fieldErrors, err)

		return e
	}

	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		msg := "Erro ao gerar hash"
		e := apperr.NewError(apperr.TypeInternal, msg, nil, err)

		return e
	}

	user := User{
		Email:    userReq.Email,
		Password: hash,
	}

	if err := s.repo.Create(user); err != nil {
		msg := "Erro ao criar usuário"
		e := apperr.NewError(apperr.TypeInternal, msg, nil, err)

		return e
	}
	return nil
}

func (s *ServiceUser) LoginUser(email, password string) (*User, *apperr.Error) {
	userReq := UserLoginReq{
		Email:    strings.TrimSpace(email),
		Password: strings.TrimSpace(password),
	}

	if err := s.validate.Struct(userReq); err != nil {
		msg := "Campos Inválidos!"
		fieldErrors := appvalidator.ParseFieldErrors(err)
		e := apperr.NewError(apperr.TypeValidation, msg, fieldErrors, err)

		return nil, e
	}

	user := &User{}

	if err := s.repo.FindByEmail(userReq.Email, user); err != nil {
		msg := "Erro ao fazer login"
		e := apperr.NewError(apperr.TypeInternal, msg, nil, err)

		return nil, e
	}

	match, err := argon2id.ComparePasswordAndHash(password, user.Password)
	if err != nil {
		return nil, apperr.NewError(apperr.TypeInternal, "Erro ao verificar senha", nil, err)
	}

	if !match {
		msg := "Erro ao fazer login"
		fieldErrors := appvalidator.ParseFieldErrors(err)
		e := apperr.NewError(apperr.TypeValidation, msg, fieldErrors, err)

		return nil, e
	}
	return user, nil
}
