package main

import (
	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/config"
	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/mvc/model"
	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/mvc/model/repository"
)

type TemplateData struct {
	Name string
}

// func main() {
// 	d := TemplateData{Name: "Dante"}

// 	t, err := template.New("test").Parse("<h1>Hello {{.Name}}</h1>")
// 	if err != nil {
// 		log.Fatal(err)
// 	}

//		if err := t.Execute(os.Stdout, d); err != nil {
//			log.Fatal(err)
//		}
//	}
func main() {
	notes := []model.Note{
		{
			Title:   "Estudar Go",
			Content: "Estudar GORM, PostgreSQL e interfaces em Go.",
			Color:   "#3498db",
		},
		{
			Title:   "Projeto QuickNotes",
			Content: "Implementar CRUD de notas utilizando Go e GORM.",
			Color:   "#2ecc71",
		},
		{
			Title:   "Ler um livro",
			Content: "Ler pelo menos 20 páginas por dia.",
			Color:   "#f1c40f",
		},
		{
			Title:   "Organizar tarefas",
			Content: "Organizar as atividades e prioridades da semana.",
			Color:   "#e74c3c",
		},
		{
			Title:   "Estudar PostgreSQL",
			Content: "Praticar consultas SQL, relacionamentos e migrations.",
			Color:   "#9b59b6",
		},
	}

	env, err := config.InitENV()
	if err != nil {
		panic(err)
	}
	db, err := config.ConnectDB(env)
	if err != nil {
		panic(err)
	}
	repo := repository.NewNoteRepo(db)
	for _, note := range notes {
		err := repo.Create(&note)
		if err != nil {
			continue
		}
	}
}
