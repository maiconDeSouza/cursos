package handler

import (
	"html/template"
	"net/http"
	"time"

	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/config"
	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/mvc/controller"
	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/mvc/model"
)

type TemplateData struct {
	TitlePage string
	Date      string
	Note      *model.Note
	Notes     []model.Note
	Err       string
	Errors    []string
	Logged    bool
}

type HandlerInterface interface {
	Home(w http.ResponseWriter, r *http.Request)
	Note(w http.ResponseWriter, r *http.Request)
	New(w http.ResponseWriter, r *http.Request)
	Create(w http.ResponseWriter, r *http.Request)
	Delete(w http.ResponseWriter, r *http.Request)
	Edit(w http.ResponseWriter, r *http.Request)
	Update(w http.ResponseWriter, r *http.Request)
}

type Handler struct {
	templateHome *template.Template
	templateNote *template.Template
	TemplateNew  *template.Template
	TemplateEdit *template.Template
	controller   controller.ControllerInterface
}

func NewHandler(controller controller.ControllerInterface) (*Handler, error) {
	// funcMap := template.FuncMap{}
	pHome := []string{
		"./internal/mvc/view/templates/base/base.html",
		"./internal/mvc/view/templates/partials/header.html",
		"./internal/mvc/view/templates/partials/note.html",
		"./internal/mvc/view/templates/pages/home.html",
	}

	tHome, err := template.New("base").ParseFiles(pHome...)
	if err != nil {
		return nil, err
	}

	pNote := []string{
		"./internal/mvc/view/templates/base/base.html",
		"./internal/mvc/view/templates/partials/header.html",
		"./internal/mvc/view/templates/partials/note.html",
		"./internal/mvc/view/templates/pages/note.html",
	}

	tNote, err := template.New("base").ParseFiles(pNote...)
	if err != nil {
		return nil, err
	}

	pNew := []string{
		"./internal/mvc/view/templates/base/base.html",
		"./internal/mvc/view/templates/partials/header.html",
		"./internal/mvc/view/templates/partials/new-note.html",
		"./internal/mvc/view/templates/pages/new.html",
	}

	tNew, err := template.New("base").ParseFiles(pNew...)
	if err != nil {
		return nil, err
	}

	pEdit := []string{
		"./internal/mvc/view/templates/base/base.html",
		"./internal/mvc/view/templates/partials/header.html",
		"./internal/mvc/view/templates/partials/edit-note.html",
		"./internal/mvc/view/templates/pages/edit.html",
	}

	tEdit, err := template.New("base").ParseFiles(pEdit...)
	if err != nil {
		return nil, err
	}

	return &Handler{
		templateHome: tHome,
		templateNote: tNote,
		TemplateNew:  tNew,
		TemplateEdit: tEdit,
		controller:   controller,
	}, nil
}

func (h *Handler) newDate() string {
	n := time.Now()
	return n.Format("02/01/2006")
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	notes, err := h.controller.GetNotesAll()
	if err != nil {
		http.Error(w, err.Error(), err.Code)
		return
	}
	td := &TemplateData{
		TitlePage: "QuickNotes",
		Date:      h.newDate(),
		Notes:     notes,
	}

	if err := h.templateHome.ExecuteTemplate(w, "base.html", td); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) Note(w http.ResponseWriter, r *http.Request) {
	idString := r.PathValue("id")

	note, apperr := h.controller.GetNoteByID(idString)
	if apperr != nil {
		http.Error(w, apperr.Error(), apperr.Code)
	}

	td := &TemplateData{
		TitlePage: note.Title,
		Date:      h.newDate(),
		Note:      note,
	}

	if err := h.templateNote.ExecuteTemplate(w, "base.html", td); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) New(w http.ResponseWriter, r *http.Request) {
	td := &TemplateData{
		TitlePage: "Criar nota",
		Date:      h.newDate(),
	}

	if err := h.TemplateNew.ExecuteTemplate(w, "base.html", td); err != nil {
		config.ErrorLogger.Error("Erro ao renderizar New:", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	title := r.FormValue("title")
	content := r.FormValue("content")

	if apperr := h.controller.NewNote(title, content); apperr != nil {
		if apperr.Code == http.StatusBadRequest {
			td := &TemplateData{
				TitlePage: "Criar nota",
				Date:      h.newDate(),
				Err:       apperr.Error(),
			}
			if err := h.TemplateNew.ExecuteTemplate(w, "base.html", td); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}

		http.Error(w, apperr.Error(), apperr.Code)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	idString := r.PathValue("id")

	if apperr := h.controller.DeleteNoteByID(idString); apperr != nil {
		config.ErrorLogger.Error("Erro ao renderizar New:", "error", apperr)
		http.Redirect(w, r, "/", apperr.Code)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) Edit(w http.ResponseWriter, r *http.Request) {
	idString := r.PathValue("id")

	note, apperr := h.controller.GetNoteByID(idString)
	if apperr != nil {
		http.Error(w, apperr.Error(), apperr.Code)
	}

	td := &TemplateData{
		TitlePage: note.Title,
		Date:      h.newDate(),
		Note:      note,
	}

	if err := h.TemplateEdit.ExecuteTemplate(w, "base.html", td); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	idString := r.PathValue("id")
	title := r.FormValue("title")
	color := r.FormValue("color")
	content := r.FormValue("content")

	if apperr := h.controller.UpdateNoteByID(idString, title, content, color); apperr != nil {
		http.Error(w, apperr.Error(), apperr.Code)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
// 	user := &model.UserRequest{
// 		Email:          r.FormValue("email"),
// 		Password:       r.FormValue("pass"),
// 		ReapetPassword: r.FormValue("reapet"),
// 	}

// 	if apperr := h.controller.CreateUser(user); apperr != nil {

// 	}

// }
