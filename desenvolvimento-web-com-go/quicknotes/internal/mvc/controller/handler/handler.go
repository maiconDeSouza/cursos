package handler

import (
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"time"
)

type TemplateData struct {
	Date string
	Note string
}

type HandlerInterface interface {
	Home(w http.ResponseWriter, r *http.Request)
	View(w http.ResponseWriter, r *http.Request)
}

type Handler struct {
	templateHome *template.Template
	templateView *template.Template
}

func NewHandler() *Handler {
	// funcMap := template.FuncMap{}
	pHome := []string{
		"./internal/mvc/view/templates/base/base.html",
		"./internal/mvc/view/templates/partials/header.html",
		"./internal/mvc/view/templates/pages/home.html",
	}

	tHome, err := template.New("base").ParseFiles(pHome...)
	if err != nil {
		slog.Error("falha ao iniciar template home", slog.Any("error", err))
		os.Exit(1)
	}

	pView := []string{
		"./internal/mvc/view/templates/base/base.html",
		"./internal/mvc/view/templates/partials/header.html",
		"./internal/mvc/view/templates/pages/view.html",
	}

	tView, err := template.New("base").ParseFiles(pView...)
	if err != nil {
		slog.Error("falha ao iniciar template view", slog.Any("error", err))
		os.Exit(1)
	}

	return &Handler{
		templateHome: tHome,
		templateView: tView,
	}
}

func (h *Handler) newDate() string {
	n := time.Now()
	return n.Format("02/01/2006")
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	td := &TemplateData{
		Date: h.newDate(),
	}

	if err := h.templateHome.ExecuteTemplate(w, "base.html", td); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) View(w http.ResponseWriter, r *http.Request) {
	note := r.PathValue("note")

	td := &TemplateData{
		Date: h.newDate(),
		Note: note,
	}

	if err := h.templateView.ExecuteTemplate(w, "base.html", td); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
