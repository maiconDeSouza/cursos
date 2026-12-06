package service

import (
	"curso/ex13/internal/model"
	"fmt"
	"html/template"
	"uuid"
)

type ServiceInterface interface {
	Home() *model.Pages
	Details(idStr string) (*model.PagesDetails, error)
	Available(res, idStr string) error
	Release(idStr string) error
	Filter(filter string) (*model.Pages, error)
}

type Service struct {
	funcMap template.FuncMap
	Rooms   *[]model.Room
}

type StatusBadge string

const (
	Available = "Disponível"
	Reserved  = "Reservada"
)

type CapacityLabel string

const (
	Large  CapacityLabel = "Grande"
	Medium CapacityLabel = "Média"
	Small  CapacityLabel = "Pequena"
)

func NewService(rooms *[]model.Room) *Service {
	funcMap := template.FuncMap{
		"statusBadge": func(booked bool) StatusBadge {
			if booked {
				return Reserved
			}
			return Available
		},
		"capacityLabel": func(capacity int) CapacityLabel {
			if capacity >= 0 && capacity <= 8 {
				return Small
			}

			if capacity >= 9 && capacity <= 15 {
				return Medium
			}

			return Large
		},
	}

	return &Service{
		funcMap: funcMap,
		Rooms:   rooms,
	}
}

func (s *Service) Home() *model.Pages {
	tmpl, err := template.New("base").Funcs(s.funcMap).ParseFiles(
		"./ex13/templates/base/base.html",
		"./ex13/templates/partials/header.html",
		"./ex13/templates/partials/footer.html",
		"./ex13/templates/partials/list.html",
		"./ex13/templates/partials/article.html",
		"./ex13/templates/pages/home.html",
	)
	if err != nil {
		panic(err)
	}

	p := &model.Pages{
		Rooms:    s.Rooms,
		Template: tmpl,
		Title:    "Sistema de reservas de salas",
	}

	return p
}

func (s *Service) Details(idStr string) (*model.PagesDetails, error) {
	uuid, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}
	tmpl, err := template.New("base").Funcs(s.funcMap).ParseFiles(
		"./ex13/templates/base/base.html",
		"./ex13/templates/partials/header.html",
		"./ex13/templates/partials/footer.html",
		"./ex13/templates/partials/action-available.html",
		"./ex13/templates/partials/action-reserved.html",
		"./ex13/templates/pages/details.html",
	)
	if err != nil {
		panic(err)
	}

	r := model.Room{}
	rooms := *s.Rooms

	for _, room := range rooms {
		if room.ID == uuid {
			r = room
		}
	}

	if r.Name == "" {
		return nil, fmt.Errorf("Objeto não encontrado")
	}

	pd := &model.PagesDetails{
		Room:     r,
		Template: tmpl,
		Title:    fmt.Sprintf("Quarto: %s", r.Name),
	}

	return pd, nil
}

func (s *Service) Available(res, idStr string) error {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return err
	}

	rooms := *s.Rooms
	for i := range rooms {
		if rooms[i].ID == id {
			rooms[i].Booked = true
			rooms[i].BookedBy = res
			return nil
		}
	}

	return fmt.Errorf("sala não encontrada")
}

func (s *Service) Release(idStr string) error {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return err
	}

	rooms := *s.Rooms
	for i := range rooms {
		if rooms[i].ID == id {
			rooms[i].Booked = false
			rooms[i].BookedBy = ""
			return nil
		}
	}

	return fmt.Errorf("sala não encontrada")
}

func (s *Service) Filter(filter string) (*model.Pages, error) {
	tmpl, err := template.New("base").Funcs(s.funcMap).ParseFiles(
		"./ex13/templates/base/base.html",
		"./ex13/templates/partials/header.html",
		"./ex13/templates/partials/footer.html",
		"./ex13/templates/partials/list.html",
		"./ex13/templates/partials/article.html",
		"./ex13/templates/pages/home.html",
	)
	if err != nil {
		panic(err)
	}

	r := []model.Room{}

	switch filter {
	case "disponiveis":
		for _, room := range *s.Rooms {
			if !room.Booked {
				r = append(r, room)
			}
		}
	case "indisponiveis":
		for _, room := range *s.Rooms {
			if room.Booked {
				r = append(r, room)
			}
		}
	default:
		return nil, fmt.Errorf("Filtro errado")
	}

	p := &model.Pages{
		Rooms:    &r,
		Template: tmpl,
		Title:    filter,
	}

	return p, nil
}
