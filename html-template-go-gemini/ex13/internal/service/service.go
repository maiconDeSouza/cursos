package service

import (
	"curso/ex13/internal/model"
	"html/template"
)

type ServiceInterface interface {
	Home() *model.Pages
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
				return Available
			}
			return Reserved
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
