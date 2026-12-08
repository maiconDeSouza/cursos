package service

import (
	"curso/ex14/internal/model"
	"fmt"
	"html/template"
)

type ServiceInterface interface {
	Home() *model.UserPage
	Catalog() *model.DeckPage
	Filter(filter string) (*model.DeckPage, error)
}

type Service struct {
	cards       *[]model.Card
	HomeTmpl    *template.Template
	CatalogTmpl *template.Template
	user        *model.UserPage
}

func NewService(c *[]model.Card, u *model.UserPage) *Service {
	funcMap := template.FuncMap{
		"colorType": func(cardType string) string {
			switch cardType {
			case "Feitiço":
				return "cor-feitico"
			case "Criatura":
				return "cor-criatura"
			case "Artefato":
				return "cor-artefato"
			case "Encantamento":
				return "cor-encantamento"
			case "Terreno":
				return "cor-terreno"
			default:
				return "cor-terreno"
			}
		},
		"colorRarity": func(cardRarity string) string {
			switch cardRarity {
			case "Comum":
				return "cor-raridade-comum"
			case "Incomum":
				return "cor-raridade-incomum"
			case "Rara":
				return "cor-raridade-rara"
			case "Épica":
				return "cor-raridade-epica"
			case "Lendária":
				return "cor-raridade-lendaria"
			default:
				return "cor-raridade-comum"
			}
		},
	}

	homeTmpl, err := template.New("base").Funcs(funcMap).ParseFiles(
		"./ex14/templates/base/base.html",
		"./ex14/templates/partials/header.html",
		"./ex14/templates/partials/footer.html",
		"./ex14/templates/partials/sidebar.html",
		"./ex14/templates/pages/home.html",
	)
	if err != nil {
		panic(err)
	}

	catalogTmpl, err := template.New("base").Funcs(funcMap).ParseFiles(
		"./ex14/templates/base/base.html",
		"./ex14/templates/partials/header.html",
		"./ex14/templates/partials/footer.html",
		"./ex14/templates/partials/sidebar.html",
		"./ex14/templates/partials/nav-types.html",
		"./ex14/templates/partials/card-list.html",
		"./ex14/templates/partials/list.html",
		"./ex14/templates/pages/catalog.html",
	)
	if err != nil {
		panic(err)
	}

	return &Service{
		cards:       c,
		user:        u,
		HomeTmpl:    homeTmpl,
		CatalogTmpl: catalogTmpl,
	}
}

func (s *Service) Home() *model.UserPage {
	return &model.UserPage{
		Nickname:   s.user.Nickname,
		Template:   s.HomeTmpl,
		ActivePage: "home",
	}
}

func (s *Service) Catalog() *model.DeckPage {
	return &model.DeckPage{
		Title:        "Catálogo de Cartas Místicas",
		Cards:        s.cards,
		Template:     s.CatalogTmpl,
		ActivePage:   "catalogo",
		ActiveFilter: "All",
	}
}

func (s *Service) Filter(filter string) (*model.DeckPage, error) {
	cards := []model.Card{}

	for _, c := range *s.cards {
		if c.Type == filter {
			cards = append(cards, c)
		}
	}

	if len(cards) <= 0 {
		return nil, fmt.Errorf("Filtro não encontrado")
	}

	dp := &model.DeckPage{
		Title:        filter,
		Cards:        &cards,
		Template:     s.CatalogTmpl,
		ActivePage:   "catalogo",
		ActiveFilter: filter,
	}

	return dp, nil
}
