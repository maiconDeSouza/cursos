package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

type Product struct {
	Name      string
	Price     float64
	Available bool
}

type Store struct {
	Products []Product
}

const PORT = 2323

type Handler struct {
	Template *template.Template
	Store    Store
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	fmt.Println(h.Store.Products)
	if err := h.Template.Execute(w, h.Store); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func main() {
	mux := http.NewServeMux()
	t, err := template.ParseFiles("./ex06/index.html")
	if err != nil {
		panic(err)
	}

	products := []Product{
		{
			Name:      "Notebook Dell Inspiron",
			Price:     3500.00,
			Available: true,
		},
		{
			Name:      "Mouse Sem Fio Logitech",
			Price:     120.50,
			Available: true,
		},
		{
			Name:      "Monitor Ultrawide 29\"",
			Price:     1199.90,
			Available: false,
		},
	}

	store := Store{
		Products: products,
	}

	h := Handler{Template: t, Store: store}

	mux.HandleFunc("GET /", h.Home)

	fmt.Printf("🚀 Servidor iniciado com sucesso na porta: %d", PORT)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", PORT), mux); err != nil {
		log.Fatal(err)
	}
}
