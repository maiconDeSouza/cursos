package main

import (
	"curso/ex09/tasks"
	"fmt"
	"html/template"
	"net/http"
)

const PORT = 2323

type Handler struct {
	HomeTemplate *template.Template
	t            *[]tasks.Task
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	if err := h.HomeTemplate.Execute(w, h.t); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func NewHandler(home *template.Template, t *[]tasks.Task) *Handler {
	return &Handler{
		HomeTemplate: home,
		t:            t,
	}
}

func main() {
	t := tasks.Tasks

	homeTmpl, err := template.ParseFiles(
		"./ex09/home.html",
	)
	if err != nil {
		panic(err)
	}

	h := NewHandler(homeTmpl, &t)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", h.Home)
	fmt.Printf("Servidor rodando em http://localhost:%d\n", PORT)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", PORT), mux); err != nil {
		panic(err)
	}
}
