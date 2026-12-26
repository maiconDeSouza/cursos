package handler

import (
	"html/template"
	"net/http"
	"time"

	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/config"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/platform/apperr"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/user"
)

type HandlerUserInterface interface {
	PageLogin(w http.ResponseWriter, r *http.Request)
	PageRegister(w http.ResponseWriter, r *http.Request)
	PageRegisterPost(w http.ResponseWriter, r *http.Request)
	PageLoginPost(w http.ResponseWriter, r *http.Request)
}

type HandlerUser struct {
	env              *config.Env
	service          user.ServiceUserInterface
	templateHome     *template.Template
	templateRegister *template.Template
}

func NewHandlerUser(env *config.Env, service user.ServiceUserInterface) (*HandlerUser, error) {
	tHome, err := parseFiles("home.html")
	if err != nil {
		return nil, err
	}

	tRegister, err := parseFiles("register.html")
	if err != nil {
		return nil, err
	}

	return &HandlerUser{
		env:              env,
		service:          service,
		templateHome:     tHome,
		templateRegister: tRegister,
	}, nil
}

func (h *HandlerUser) PageLogin(w http.ResponseWriter, r *http.Request) {
	renderTemplate := RenderTemplate{
		Title:      "Faça seu Login",
		Model:      PageUser,
		Notes:      nil,
		Note:       nil,
		ErroResult: nil,
	}
	if err := h.templateHome.ExecuteTemplate(w, "base.html", renderTemplate); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *HandlerUser) PageLoginPost(w http.ResponseWriter, r *http.Request) {
	email := r.FormValue("email")
	password := r.FormValue("password")

	user, err := h.service.LoginUser(email, password)
	if err != nil {
		if err.TypeErr == apperr.TypeValidation {

			e := &ErrResult{Errors: err.Fields}
			renderTemplate := RenderTemplate{
				Title:      "Faça seu Login",
				Model:      PageUser,
				Notes:      nil,
				Note:       nil,
				ErroResult: e,
			}
			w.WriteHeader(http.StatusBadRequest)
			if execErr := h.templateHome.ExecuteTemplate(w, "base.html", renderTemplate); execErr != nil {
				http.Error(w, execErr.Error(), http.StatusInternalServerError)
			}
			return
		}

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     h.env.CookieAuth,
		Value:    user.ID.String(),
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(24 * time.Hour),
	})

	http.Redirect(w, r, "/note", http.StatusSeeOther)
}

func (h *HandlerUser) PageRegister(w http.ResponseWriter, r *http.Request) {
	renderTemplate := RenderTemplate{
		Title:      "Faça seu cadastro",
		Model:      PageUser,
		Notes:      nil,
		Note:       nil,
		ErroResult: nil,
	}
	if err := h.templateRegister.ExecuteTemplate(w, "base.html", renderTemplate); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *HandlerUser) PageRegisterPost(w http.ResponseWriter, r *http.Request) {
	email := r.FormValue("email")
	password := r.FormValue("password")
	reapet := r.FormValue("reapet")

	if err := h.service.CreateUser(email, password, reapet); err != nil {
		if err.TypeErr == apperr.TypeValidation {
			e := &ErrResult{Errors: err.Fields}
			renderTemplate := RenderTemplate{
				Title:      "Faça seu Login",
				Model:      PageUser,
				Notes:      nil,
				Note:       nil,
				ErroResult: e,
			}
			if err := h.templateRegister.ExecuteTemplate(w, "base.html", renderTemplate); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		}
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
