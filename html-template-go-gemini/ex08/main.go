package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

const PORT = 2121

type Product struct {
	Name  string
	Price float64
}

type Register struct {
	Products []Product
}

func NewRegister() *Register {
	return &Register{
		Products: make([]Product, 0),
	}
}

func (r *Register) Add(name string, price float64) {
	p := Product{
		Name:  name,
		Price: price,
	}

	for _, v := range r.Products {
		if v.Name == name {
			return
		}
	}

	r.Products = append(r.Products, p)
}

func (r *Register) GetAll() []Product {
	return r.Products
}

func (r *Register) Get(name string) Product {
	var p Product

	for _, v := range r.Products {
		if v.Name == name {
			p = v
		}
	}

	return p
}

type Handler struct {
	HomeTemplate     *template.Template
	RegisterTemplate *template.Template
	r                *Register
}

func NewHandler(home, register *template.Template, r *Register) *Handler {
	return &Handler{
		HomeTemplate:     home,
		RegisterTemplate: register,
		r:                r,
	}
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	if err := h.HomeTemplate.ExecuteTemplate(w, "base", h.r); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) ShowRegister(w http.ResponseWriter, r *http.Request) {
	if err := h.RegisterTemplate.ExecuteTemplate(w, "base", nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	n := strings.TrimSpace(r.FormValue("name"))
	p := strings.ReplaceAll(strings.TrimSpace(r.FormValue("price")), ",", ".")

	if n == "" || p == "" {
		http.Error(w, "Preencha corretamente o formulário", http.StatusBadRequest)
		return
	}

	v, err := strconv.ParseFloat(p, 64)
	if err != nil {
		http.Error(w, "Preço inválido", http.StatusBadRequest)
		return
	}

	h.r.Add(n, v)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func main() {
	homeTmpl, err := template.ParseFiles(
		"./ex07/home.html",
		"./ex08/base.html",
	)
	if err != nil {
		panic(err)
	}

	registerTmpl, err := template.ParseFiles(
		"./ex08/showRegister.html",
		"./ex08/base.html",
	)
	if err != nil {
		panic(err)
	}

	r := NewRegister()
	r.Add("Caneta", 1.23)
	h := NewHandler(homeTmpl, registerTmpl, r)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", h.Home)
	mux.HandleFunc("GET /register", h.ShowRegister)
	mux.HandleFunc("POST /register", h.Register)

	fmt.Printf("Servidor rodando em http://localhost:%d\n", PORT)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", PORT), mux); err != nil {
		panic(err)
	}
}
