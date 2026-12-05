package service

import (
	"curso/ex12/internal/model"
	"errors"
	"fmt"
	"html/template"
	"strconv"
	"strings"
)

type ServiceInterface interface {
	Home() *model.CatalogPage
	GetBook(id string) (*model.DetailsPage, error)
	SearchBooks(q string) *model.CatalogPage
	EditBook(id string) (*model.DetailsPage, error)
	UpdateBook(id, rp string) error
}

type Service struct {
	Books   *[]model.Book
	funcMap template.FuncMap
}

func NewService(books *[]model.Book) *Service {
	funcMap := template.FuncMap{
		"daysLeft": func(totalPages, readPages int) string {
			if totalPages == readPages {
				return "Você terminou"
			}

			remaining := totalPages - readPages
			if remaining <= 0 {
				return "Calculo errado"
			}
			r := (remaining + 9) / 10

			if r == 1 {
				return fmt.Sprintf("%d dia", r)
			}
			return fmt.Sprintf("%d dias", r)
		},
	}
	return &Service{
		Books:   books,
		funcMap: funcMap,
	}
}

func (s *Service) Home() *model.CatalogPage {
	tmpl, err := template.New("base").Funcs(s.funcMap).ParseFiles(
		"./ex12/templates/base/base.html",
		"./ex12/templates/partials/header.html",
		"./ex12/templates/partials/footer.html",
		"./ex12/templates/pages/home.html",
	)
	if err != nil {
		panic(err)
	}

	cp := &model.CatalogPage{
		PageTitle: "Todos os livros",
		Books:     *s.Books,
		Template:  tmpl,
	}

	return cp
}

func (s *Service) GetBook(id string) (*model.DetailsPage, error) {
	tmpl, err := template.New("base").Funcs(s.funcMap).ParseFiles(
		"./ex12/templates/base/base.html",
		"./ex12/templates/partials/header.html",
		"./ex12/templates/partials/footer.html",
		"./ex12/templates/pages/details.html",
	)
	if err != nil {
		panic(err)
	}

	b := model.Book{}

	for _, v := range *s.Books {
		if v.ID == id {
			b = v
			break
		}
	}

	if b.ID == "" {
		return nil, fmt.Errorf("Livro não encontrado!")
	}

	dp := &model.DetailsPage{
		PageTitle: b.Title,
		Book:      b,
		Template:  tmpl,
	}

	return dp, nil
}

func (s *Service) SearchBooks(q string) *model.CatalogPage {
	tmpl, err := template.New("base").Funcs(s.funcMap).ParseFiles(
		"./ex12/templates/base/base.html",
		"./ex12/templates/partials/header.html",
		"./ex12/templates/partials/footer.html",
		"./ex12/templates/pages/search.html",
	)
	if err != nil {
		panic(err)
	}

	bs := []model.Book{}

	for _, v := range *s.Books {
		titleLower := strings.ToLower(v.Title)
		qLower := strings.ToLower(q)

		if strings.Contains(titleLower, qLower) {
			bs = append(bs, v)
		}
	}

	cp := &model.CatalogPage{
		PageTitle: fmt.Sprintf(`Pesquisa por: "%s"`, q),
		Books:     bs,
		Template:  tmpl,
	}

	return cp
}

func (s *Service) EditBook(id string) (*model.DetailsPage, error) {
	tmpl, err := template.New("base").Funcs(s.funcMap).ParseFiles(
		"./ex12/templates/base/base.html",
		"./ex12/templates/partials/header.html",
		"./ex12/templates/partials/footer.html",
		"./ex12/templates/pages/edit.html",
	)
	if err != nil {
		panic(err)
	}

	b := model.Book{}

	for _, v := range *s.Books {
		if v.ID == id {
			b = v
		}
	}

	if b.ID == "" {
		return nil, fmt.Errorf("Livro não encontrado!")
	}

	dp := &model.DetailsPage{
		PageTitle: b.Title,
		Book:      b,
		Template:  tmpl,
	}

	return dp, nil
}

func (s *Service) UpdateBook(id, rp string) error {
	rpInt, err := strconv.Atoi(rp)
	if err != nil {
		return err
	}

	if s.Books == nil {
		return errors.New("lista de livros não inicializada")
	}

	for i := range *s.Books {
		if (*s.Books)[i].ID == id {
			if rpInt < 0 || rpInt > (*s.Books)[i].TotalPages {
				return errors.New("quantidade de páginas fora do limite")
			}

			(*s.Books)[i].ReadPages = rpInt
			return nil
		}
	}

	return errors.New("livro não encontrado")
}
