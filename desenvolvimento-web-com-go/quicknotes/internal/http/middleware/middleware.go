package middleware

import (
	"context"
	"errors"
	"net/http"
	"uuid"

	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/config"
)

type contextKey string

const UserIDKey contextKey = "userID"

type MiddlewareInterface interface {
	Auth(next http.HandlerFunc) http.HandlerFunc
	Logged(next http.HandlerFunc) http.HandlerFunc
}

type Middleware struct {
	env *config.Env
}

func NewMiddleware(env *config.Env) *Middleware {
	return &Middleware{
		env: env,
	}
}

func (m *Middleware) Auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(m.env.CookieAuth)
		if err != nil {
			if errors.Is(err, http.ErrNoCookie) {
				http.Error(w, "Sessão não encontrada", http.StatusUnauthorized)
				return
			}
			http.Error(w, "Erro ao ler cookie", http.StatusBadRequest)
			return
		}

		if cookie.Value == "" {
			http.Error(w, "Sessão inválida", http.StatusUnauthorized)
			return
		}

		userID, err := uuid.Parse(cookie.Value)
		if err != nil {
			http.Error(w, "Sessão inválida", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), UserIDKey, userID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (m *Middleware) Logged(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(m.env.CookieAuth)
		if err != nil || cookie.Value == "" {
			next(w, r)
			return
		}

		if _, err := uuid.Parse(cookie.Value); err != nil {
			next(w, r)
			return
		}

		http.Redirect(w, r, "/note", http.StatusSeeOther)
	}
}
