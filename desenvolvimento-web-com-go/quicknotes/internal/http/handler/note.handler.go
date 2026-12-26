package handler

import (
	"fmt"
	"html/template"
	"net/http"
	"uuid"

	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/config"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/http/middleware"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/note"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/platform/apperr"
)

type HandlerNoteInterface interface {
	PageNotes(w http.ResponseWriter, r *http.Request)
	PageNoteNew(w http.ResponseWriter, r *http.Request)
	PageNoteNewPost(w http.ResponseWriter, r *http.Request)
	PageEdit(w http.ResponseWriter, r *http.Request)
	PageEditPost(w http.ResponseWriter, r *http.Request)
	DeleteNote(w http.ResponseWriter, r *http.Request)
	PageNote(w http.ResponseWriter, r *http.Request)
}

type HandlerNote struct {
	env           *config.Env
	service       note.ServiceNoteInterface
	templateNotes *template.Template
	templateNew   *template.Template
	templateEdit  *template.Template
	templateView  *template.Template
}

func NewHandlerNote(env *config.Env, service note.ServiceNoteInterface) (*HandlerNote, error) {
	tNotes, err := parseFiles("notes.html")
	if err != nil {
		return nil, err
	}
	tNew, err := parseFiles("new.html")
	if err != nil {
		return nil, err
	}

	tEdit, err := parseFiles("edit.html")
	if err != nil {
		return nil, err
	}

	tView, err := parseFiles("view.html")
	if err != nil {
		return nil, err
	}
	return &HandlerNote{
		env:           env,
		service:       service,
		templateNotes: tNotes,
		templateNew:   tNew,
		templateEdit:  tEdit,
		templateView:  tView,
	}, nil
}

func (h *HandlerNote) PageNotes(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)

	if !ok {
		http.Error(w, "Usuário não identificado no contexto", http.StatusBadRequest)
		return
	}

	notes, err := h.service.GetAllNotes(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	renderTemplate := RenderTemplate{
		Title: "Notas",
		Model: PageNote,
		Notes: notes,
		Note:  nil,
	}

	if err := h.templateNotes.ExecuteTemplate(w, "base.html", renderTemplate); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *HandlerNote) PageNoteNew(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
	if !ok {
		http.Error(w, "Usuário não identificado no contexto", http.StatusBadRequest)
		return
	}

	exist, err := h.service.UserExists(userID)
	if !exist {
		http.Error(w, "Usuário não identificado no contexto", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "Erro no servidor", http.StatusInternalServerError)
		return
	}

	renderTemplate := RenderTemplate{
		Title:      "Criando uma nova nota",
		Model:      PageNote,
		Notes:      nil,
		Note:       nil,
		ErroResult: nil,
	}

	if err := h.templateNew.ExecuteTemplate(w, "base.html", renderTemplate); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *HandlerNote) PageNote(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
	if !ok {
		http.Error(w, "Usuário não identificado no contexto", http.StatusBadRequest)
		return
	}

	exist, err := h.service.UserExists(userID)
	if !exist {
		http.Error(w, "Usuário não identificado no contexto", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "Erro no servidor", http.StatusInternalServerError)
		return
	}

	idStr := r.PathValue("id")
	id, errID := uuid.Parse(idStr)
	if errID != nil {
		http.Error(w, "UUID da nota incorreto", http.StatusBadRequest)
		return
	}

	note, err := h.service.GetNoteByID(id)
	if err != nil {
		if err.TypeErr == apperr.TypeNotFound {
			http.Error(w, "UUID da nota incorreto", http.StatusBadRequest)
			return
		}
		http.Error(w, "Erro no servidor", http.StatusInternalServerError)
		return
	}

	renderTemplate := RenderTemplate{
		Title:      fmt.Sprintf("Nota: %s", note.Title),
		Model:      PageNote,
		Notes:      nil,
		Note:       note,
		ErroResult: nil,
	}

	if err := h.templateView.ExecuteTemplate(w, "base.html", renderTemplate); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *HandlerNote) PageNoteNewPost(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
	if !ok {
		http.Error(w, "Usuário não identificado no contexto", http.StatusBadRequest)
		return
	}

	exist, err := h.service.UserExists(userID)
	if !exist {
		http.Error(w, "Usuário não identificado no contexto", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "Erro no servidor", http.StatusInternalServerError)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")
	color := r.FormValue("color")

	err = h.service.CreateNote(userID, title, content, color)
	if err != nil {
		if err.TypeErr == apperr.TypeValidation {
			e := &ErrResult{Errors: err.Fields}
			renderTemplate := RenderTemplate{
				Title:      "Criando uma nova nota",
				Model:      PageNote,
				Notes:      nil,
				Note:       nil,
				ErroResult: e,
			}
			if err := h.templateNew.ExecuteTemplate(w, "base.html", renderTemplate); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			http.Error(w, "Erro no servidor", http.StatusInternalServerError)
			return
		}
	}

	http.Redirect(w, r, "/note", http.StatusSeeOther)
}

func (h *HandlerNote) PageEdit(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
	if !ok {
		http.Error(w, "Usuário não identificado no contexto", http.StatusBadRequest)
		return
	}

	exist, err := h.service.UserExists(userID)
	if !exist {
		http.Error(w, "Usuário não identificado no contexto", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "Erro no servidor", http.StatusInternalServerError)
		return
	}

	idStr := r.PathValue("id")
	id, errID := uuid.Parse(idStr)
	if errID != nil {
		http.Error(w, "UUID da nota incorreto", http.StatusBadRequest)
		return
	}

	note, err := h.service.GetNoteByID(id)
	if err != nil {
		if err.TypeErr == apperr.TypeNotFound {
			http.Error(w, "UUID da nota incorreto", http.StatusBadRequest)
			return
		}
		http.Error(w, "Erro no servidor", http.StatusInternalServerError)
		return
	}

	renderTemplate := RenderTemplate{
		Title:      fmt.Sprintf("Editando a nota: %s", note.Title),
		Model:      PageNote,
		Notes:      nil,
		Note:       note,
		ErroResult: nil,
	}

	if err := h.templateEdit.ExecuteTemplate(w, "base.html", renderTemplate); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *HandlerNote) PageEditPost(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
	if !ok {
		http.Error(w, "Usuário não identificado no contexto", http.StatusBadRequest)
		return
	}

	exist, err := h.service.UserExists(userID)
	if !exist {
		http.Error(w, "Usuário não identificado no contexto", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "Erro no servidor", http.StatusInternalServerError)
		return
	}

	idStr := r.PathValue("id")
	id, errID := uuid.Parse(idStr)
	if errID != nil {
		http.Error(w, "UUID da nota incorreto", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")
	color := r.FormValue("color")

	note, err := h.service.GetNoteByID(id)
	if err != nil {
		if err.TypeErr == apperr.TypeNotFound {
			http.Error(w, "UUID da nota incorreto", http.StatusBadRequest)
			return
		}
		http.Error(w, "Erro no servidor", http.StatusInternalServerError)
		return
	}

	if err := h.service.UpdateNote(userID, id, title, content, color); err != nil {
		if err.TypeErr == apperr.TypeValidation {
			e := &ErrResult{Errors: err.Fields}
			renderTemplate := RenderTemplate{
				Title:      fmt.Sprintf("Editando a nota: %s", note.Title),
				Model:      PageNote,
				Notes:      nil,
				Note:       note,
				ErroResult: e,
			}
			if err := h.templateEdit.ExecuteTemplate(w, "base.html", renderTemplate); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}

		if err.TypeErr == apperr.TypeNotFound {
			http.Error(w, "UUID da nota incorreto", http.StatusBadRequest)
			return
		}

		http.Error(w, "Erro no servidor", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/note", http.StatusSeeOther)
}

func (h *HandlerNote) DeleteNote(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
	if !ok {
		http.Error(w, "Usuário não identificado no contexto", http.StatusBadRequest)
		return
	}

	exist, err := h.service.UserExists(userID)
	if !exist {
		http.Error(w, "Usuário não identificado no contexto", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "Erro no servidor", http.StatusInternalServerError)
		return
	}

	idStr := r.PathValue("id")
	id, errID := uuid.Parse(idStr)
	if errID != nil {
		http.Error(w, "UUID da nota incorreto", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteNote(userID, id); err != nil {
		if err.TypeErr == apperr.TypeNotFound {
			http.Error(w, "UUID da nota incorreto", http.StatusBadRequest)
			return
		}

		http.Error(w, "Erro no servidor", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/note", http.StatusSeeOther)
}
