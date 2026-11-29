package model

import (
	"html/template"
	"uuid"
)

type Book struct {
	ID         string
	Title      string
	TotalPages int
	ReadPages  int
}

type CatalogPage struct {
	PageTitle string
	Books     []Book
	Template  *template.Template
}

type DetailsPage struct {
	PageTitle string
	Book      Book
	Template  *template.Template
}

func NewBooks() *[]Book {
	books := []Book{
		{ID: uuid.New().String(), Title: "Dom Casmurro", TotalPages: 256, ReadPages: 0},
		{ID: uuid.New().String(), Title: "Memórias Póstumas de Brás Cubas", TotalPages: 368, ReadPages: 0},
		{ID: uuid.New().String(), Title: "O Cortiço", TotalPages: 304, ReadPages: 0},
		{ID: uuid.New().String(), Title: "Grande Sertão: Veredas", TotalPages: 608, ReadPages: 0},
		{ID: uuid.New().String(), Title: "Vidas Secas", TotalPages: 176, ReadPages: 0},
		{ID: uuid.New().String(), Title: "Capitães da Areia", TotalPages: 280, ReadPages: 0},
		{ID: uuid.New().String(), Title: "A Hora da Estrela", TotalPages: 88, ReadPages: 0},
		{ID: uuid.New().String(), Title: "O Alienista", TotalPages: 96, ReadPages: 0},
		{ID: uuid.New().String(), Title: "Iracema", TotalPages: 112, ReadPages: 0},
		{ID: uuid.New().String(), Title: "Quincas Borba", TotalPages: 320, ReadPages: 0},
		{ID: uuid.New().String(), Title: "1984", TotalPages: 416, ReadPages: 0},
		{ID: uuid.New().String(), Title: "A Revolução dos Bichos", TotalPages: 152, ReadPages: 0},
		{ID: uuid.New().String(), Title: "O Senhor dos Anéis: A Sociedade do Anel", TotalPages: 576, ReadPages: 0},
		{ID: uuid.New().String(), Title: "O Hobbit", TotalPages: 336, ReadPages: 0},
		{ID: uuid.New().String(), Title: "Duna", TotalPages: 680, ReadPages: 0},
		{ID: uuid.New().String(), Title: "O Pequeno Príncipe", TotalPages: 96, ReadPages: 0},
		{ID: uuid.New().String(), Title: "Cem Anos de Solidão", TotalPages: 448, ReadPages: 0},
		{ID: uuid.New().String(), Title: "Crime e Castigo", TotalPages: 592, ReadPages: 0},
		{ID: uuid.New().String(), Title: "Código Limpo", TotalPages: 425, ReadPages: 0},
		{ID: uuid.New().String(), Title: "Arquitetura Limpa", TotalPages: 432, ReadPages: 0},
	}

	return &books
}
