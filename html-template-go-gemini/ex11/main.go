package main

import (
	"curso/ex10/tasks"
	"fmt"
	"html/template"
	"net/http"
	"strings"
)

const PORT = 2626

type Handler struct {
	HomeTemplate    *template.Template
	FilterTemplate  *template.Template
	DetailsTemplate *template.Template
	AboutTemplate   *template.Template
	t               *[]tasks.Task
}

type TaskPage struct {
	Title string
	H1    string
	List  []tasks.Task
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	tp := TaskPage{
		Title: "Todas as tarefas",
		H1:    "Todas as tarefas",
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

func (h *Handler) Detail(w http.ResponseWriter, r *http.Request) {
	s := strings.TrimSpace(r.URL.Query().Get("name"))
	list := []tasks.Task{}

	if len(s) == 0 {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	for _, task := range *h.t {
		titleLower := strings.ToLower(task.Title)
		sLower := strings.ToLower(s)

		if strings.Contains(titleLower, sLower) {
			list = append(list, task)
		}
	}

	tp := TaskPage{
		Title: "Busca",
		H1:    fmt.Sprintf("Busca para o termo: %s", s),
		List:  list,
	}

	if err := h.DetailsTemplate.ExecuteTemplate(w, "base", tp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) About(w http.ResponseWriter, r *http.Request) {
	tp := TaskPage{
		Title: "Sobre",
		H1:    "Sobre",
	}

	if err := h.AboutTemplate.ExecuteTemplate(w, "base", tp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func NewHandler(home, filter, details, about *template.Template, t *[]tasks.Task) *Handler {
	return &Handler{
		HomeTemplate:    home,
		FilterTemplate:  filter,
		DetailsTemplate: details,
		AboutTemplate:   about,
		t:               t,
	}
}

func main() {
	t := tasks.Tasks

	homeTmpl, err := template.ParseFiles(
		"./ex11/base.html",
		"./ex11/header.html",
		"./ex11/loop.html",
		"./ex11/home.html",
	)
	if err != nil {
		panic(err)
	}

	filterTmpl, err := template.ParseFiles(
		"./ex11/base.html",
		"./ex11/header.html",
		"./ex11/loop.html",
		"./ex11/filter.html",
	)
	if err != nil {
		panic(err)
	}

	detailsTmpl, err := template.ParseFiles(
		"./ex11/base.html",
		"./ex11/header.html",
		"./ex11/loop.html",
		"./ex11/details.html",
	)
	if err != nil {
		panic(err)
	}

	aboutTmpl, err := template.ParseFiles(
		"./ex11/base.html",
		"./ex11/header.html",
		"./ex11/about.html",
	)
	if err != nil {
		panic(err)
	}

	h := NewHandler(homeTmpl, filterTmpl, detailsTmpl, aboutTmpl, &t)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", h.Home)
	mux.HandleFunc("GET /filter/", h.Filter)
	mux.HandleFunc("GET /details/", h.Detail)
	mux.HandleFunc("GET /about/", h.About)

	fmt.Printf("Servidor rodando em http://localhost:%d\n", PORT)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", PORT), mux); err != nil {
		panic(err)
	}
}
