package handler

import (
	"curso/ex13/internal/service"
	"net/http"
)

type HaldlerInterface interface {
	Home(w http.ResponseWriter, r *http.Request)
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
	p := h.service.Home()

	if err := p.Template.ExecuteTemplate(w, "base.html", p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
