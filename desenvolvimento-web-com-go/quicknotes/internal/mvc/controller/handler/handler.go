package handler

import (
	"html/template"
	"net/http"
	"time"
)

type HandlerInterface interface {
	Home(w http.ResponseWriter, r *http.Request)
	View(w http.ResponseWriter, r *http.Request)
}

type Handler struct {
}

func NewHandler() *Handler {
	return &Handler{}
}

type TemplateData struct {
	Date string
	Note string
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	n := time.Now()
	td := &TemplateData{
		Date: n.Format("02/01/2006"),
	}

	p := []string{
		"./internal/mvc/view/templates/base/base.html",
		"./internal/mvc/view/templates/partials/header.html",
		"./internal/mvc/view/templates/pages/home.html",
	}

	// funcMap := template.FuncMap{}

	t, err := template.New("base").ParseFiles(p...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	if err := t.ExecuteTemplate(w, "base.html", td); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) View(w http.ResponseWriter, r *http.Request) {
	note := r.PathValue("note")
	n := time.Now()
	td := &TemplateData{
		Date: n.Format("02/01/2006"),
		Note: note,
	}

	p := []string{
		"./internal/mvc/view/templates/base/base.html",
		"./internal/mvc/view/templates/pages/view.html",
	}

	t, err := template.New("base").ParseFiles(p...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	if err := t.ExecuteTemplate(w, "base.html", td); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
