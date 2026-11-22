package main

import (
	"curso/ex10/tasks"
	"fmt"
	"html/template"
	"net/http"
)

const PORT = 2525

type Handler struct {
	HomeTemplate   *template.Template
	FilterTemplate *template.Template
	t              *[]tasks.Task
}

type TaskPage struct {
	Title string
	H1    string
	List  []tasks.Task
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	tp := TaskPage{
		Title: "Todas as tarefaças",
		H1:    "Todas a tarefas",
		List:  *h.t,
	}
	if err := h.HomeTemplate.ExecuteTemplate(w, "base", tp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) Filter(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	list := []tasks.Task{}
	var done bool
	tp := TaskPage{}

	switch status {
	case "pendente":
		done = false
		tp.Title = "Lista de tarefas pendentes"
		tp.H1 = "Lista de tarefas pendentes"
	case "concluida":
		done = true
		tp.Title = "Lista de tarefas concluídas"
		tp.H1 = "Lista de tarefas concluídas"
	default:
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	for _, v := range *h.t {
		if v.Done == done {
			list = append(list, v)
		}
	}

	tp.List = list

	if err := h.FilterTemplate.ExecuteTemplate(w, "base", tp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func NewHandler(home, filter *template.Template, t *[]tasks.Task) *Handler {
	return &Handler{
		HomeTemplate:   home,
		FilterTemplate: filter,
		t:              t,
	}
}

func main() {
	t := tasks.Tasks

	homeTmpl, err := template.ParseFiles(
		"./ex10/base.html",
		"./ex10/header.html",
		"./ex10/loop.html",
		"./ex10/home.html",
	)
	if err != nil {
		panic(err)
	}

	filterTmpl, err := template.ParseFiles(
		"./ex10/base.html",
		"./ex10/header.html",
		"./ex10/loop.html",
		"./ex10/filter.html",
	)
	if err != nil {
		panic(err)
	}

	h := NewHandler(homeTmpl, filterTmpl, &t)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", h.Home)
	mux.HandleFunc("GET /filter/", h.Filter)
	fmt.Printf("Servidor rodando em http://localhost:%d\n", PORT)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", PORT), mux); err != nil {
		panic(err)
	}
}
