package handler

import (
	"curso/ex12/internal/service"
	"fmt"
	"net/http"
	"strings"
)

type HandlerInterface interface {
	Home(w http.ResponseWriter, r *http.Request)
	DetailsPage(w http.ResponseWriter, r *http.Request)
	SearchBooks(w http.ResponseWriter, r *http.Request)
	EditBook(w http.ResponseWriter, r *http.Request)
	UpdateBook(w http.ResponseWriter, r *http.Request)
}

type Handler struct {
	service service.ServiceInterface
}

func NewHandler(service service.ServiceInterface) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	cp := h.service.Home()
	if err := cp.Template.ExecuteTemplate(w, "base.html", cp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) DetailsPage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	dp, err := h.service.GetBook(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := dp.Template.ExecuteTemplate(w, "base.html", dp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) SearchBooks(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))

	if len(q) == 0 {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	cp := h.service.SearchBooks(q)
	if err := cp.Template.ExecuteTemplate(w, "base.html", cp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) EditBook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	dp, err := h.service.EditBook(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := dp.Template.ExecuteTemplate(w, "base.html", dp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	n := r.FormValue("pg")

	if err := h.service.UpdateBook(id, n); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/%s", id), http.StatusFound)
}
