package handler

import (
	"curso/ex13/internal/service"
	"fmt"
	"net/http"
	"strings"
)

type HaldlerInterface interface {
	Home(w http.ResponseWriter, r *http.Request)
	Details(w http.ResponseWriter, r *http.Request)
	Available(w http.ResponseWriter, r *http.Request)
	Release(w http.ResponseWriter, r *http.Request)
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
	p := h.service.Home()

	if err := p.Template.ExecuteTemplate(w, "base.html", p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) Details(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("uuid")
	p, err := h.service.Details(idStr)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	if err := p.Template.ExecuteTemplate(w, "base.html", p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) Available(w http.ResponseWriter, r *http.Request) {
	res := strings.TrimSpace(r.FormValue("res"))
	idStr := strings.TrimSpace(r.FormValue("idStr"))

	if res == "" || idStr == "" {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	if err := h.service.Available(res, idStr); err != nil {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/%s", idStr), http.StatusFound)
}

func (h *Handler) Release(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimSpace(r.FormValue("idStr"))
	if idStr == "" {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	if err := h.service.Release(idStr); err != nil {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/%s", idStr), http.StatusFound)
}

func (h *Handler) Filter(w http.ResponseWriter, r *http.Request) {
	filter := r.URL.Query().Get("f")

	if filter == "" {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	p, err := h.service.Filter(filter)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	if err := p.Template.ExecuteTemplate(w, "base.html", p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
