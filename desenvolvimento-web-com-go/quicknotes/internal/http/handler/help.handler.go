package handler

import (
	"fmt"
	"html/template"

	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/note"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/platform/apperr"
)

type pageModel string

const (
	PageUser pageModel = "User"
	PageNote pageModel = "Note"
)

type ErrResult struct {
	Errors []apperr.FieldError
}

type RenderTemplate struct {
	Title      string
	Model      pageModel
	Notes      []note.Note
	Note       *note.Note
	ErroResult *ErrResult
}

func parseFiles(page string) (*template.Template, error) {
	funcMap := template.FuncMap{}
	files := []string{
		"./web/templates/base/base.html",
		"./web/templates/partials/header.html",
		"./web/templates/partials/footer.html",
		"./web/templates/partials/list.html",
		"./web/templates/partials/note.html",
		"./web/templates/partials/notes-empty.html",
		fmt.Sprintf("./web/templates/pages/%s", page),
	}

	t, err := template.New("base").Funcs(funcMap).ParseFiles(files...)

	return t, err
}
