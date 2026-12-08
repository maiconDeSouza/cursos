package handler

import (
	"curso/ex14/internal/service"
	"net/http"
)

type HandlerInterface interface {
	Home(w http.ResponseWriter, r *http.Request)
	Catalog(w http.ResponseWriter, r *http.Request)
	Filter(w http.ResponseWriter, r *http.Request)
}

type Handler struct {
	service service.ServiceInterface
}

func NewHandler(s service.ServiceInterface) *Handler {
	return &Handler{
		service: s,
	}
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	u := h.service.Home()

	if err := u.Template.ExecuteTemplate(w, "base.html", u); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) Catalog(w http.ResponseWriter, r *http.Request) {
	dp := h.service.Catalog()

	if err := dp.Template.ExecuteTemplate(w, "base.html", dp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) Filter(w http.ResponseWriter, r *http.Request) {
	filter := r.URL.Query().Get("f")
	if filter == "" {
		http.Redirect(w, r, "/catalog", http.StatusFound)
		return
	}

	dp, err := h.service.Filter(filter)
	if err != nil {
		http.Redirect(w, r, "/catalog", http.StatusFound)
		return
	}

	if err := dp.Template.ExecuteTemplate(w, "base.html", dp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
