package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

type Product struct {
	ID        string
	Name      string
	Price     float64
	Available bool
}

type Store struct {
	Products []Product
}

const PORT = 2323

type Handler struct {
	HomeTemplate *template.Template
	ViewTemplate *template.Template
	Store        Store
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	if err := h.HomeTemplate.ExecuteTemplate(w, "base", h.Store); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) View(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	v := Product{}

	for _, p := range h.Store.Products {
		if id == p.ID {
			v = p
		}
	}

	if err := h.ViewTemplate.ExecuteTemplate(w, "base", v); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func main() {
	mux := http.NewServeMux()

	// 📂 Compilamos conjuntos de templates separados para cada página na inicialização
	homeTmpl, err := template.ParseFiles(
		"./ex07/base.html",
		"./ex07/header.html",
		"./ex07/footer.html",
		"./ex07/home.html",
	)
	if err != nil {
		panic(err)
	}

	viewTmpl, err := template.ParseFiles(
		"./ex07/base.html",
		"./ex07/header.html",
		"./ex07/footer.html",
		"./ex07/view.html",
	)
	if err != nil {
		panic(err)
	}

	products := []Product{
		{
			ID:        "1",
			Name:      "Notebook Dell Inspiron",
			Price:     3500.00,
			Available: true,
		},
		{
			ID:        "2",
			Name:      "Mouse Sem Fio Logitech",
			Price:     120.50,
			Available: true,
		},
		{
			ID:        "3",
			Name:      "Monitor Ultrawide 29\"",
			Price:     1199.90,
			Available: false,
		},
	}

	store := Store{
		Products: products,
	}

	h := Handler{
		HomeTemplate: homeTmpl,
		ViewTemplate: viewTmpl,
		Store:        store,
	}

	mux.HandleFunc("GET /", h.Home)
	mux.HandleFunc("GET /{id}", h.View)

	fmt.Printf("🚀 Servidor iniciado com sucesso na porta: %d\n", PORT)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", PORT), mux); err != nil {
		log.Fatal(err)
	}
}
