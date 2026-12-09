package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"
)

type TemplateData struct {
	Date string
	Note string
}

func Home(w http.ResponseWriter, r *http.Request) {
	n := time.Now()
	td := &TemplateData{
		Date: n.Format("02/01/2006"),
	}

	p := []string{
		"./view/templates/base/base.html",
		"./view/templates/partials/header.html",
		"./view/templates/pages/home.html",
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

func View(w http.ResponseWriter, r *http.Request) {
	note := r.PathValue("note")
	n := time.Now()
	td := &TemplateData{
		Date: n.Format("02/01/2006"),
		Note: note,
	}

	p := []string{
		"./view/templates/base/base.html",
		"./view/templates/pages/view.html",
	}

	t, err := template.New("base").ParseFiles(p...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	if err := t.ExecuteTemplate(w, "base.html", td); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func Create(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Criar uma tarefa")
}

func main() {
	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("./view/static"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fs))

	mux.HandleFunc("GET /", Home)
	mux.HandleFunc("GET /view/{note}", View)
	mux.HandleFunc("POST /create", Create)

	fmt.Printf("🚀 Servidor rodando em http://localhost:%d", 2008)
	log.Fatal(http.ListenAndServe(":2008", mux))
}
