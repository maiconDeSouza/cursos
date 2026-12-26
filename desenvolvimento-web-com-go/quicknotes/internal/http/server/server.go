package server

import (
	"fmt"
	"net/http"

	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/config"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/http/handler"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/http/middleware"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/platform/applogger"
)

type Server struct {
	mux         *http.ServeMux
	port        string
	handlerNote handler.HandlerNoteInterface
	handlerUser handler.HandlerUserInterface
	middleware  middleware.MiddlewareInterface
}

func NewServer(
	env *config.Env,
	handlerNote handler.HandlerNoteInterface,
	handlerUser handler.HandlerUserInterface,
	middleware middleware.MiddlewareInterface,
) *Server {
	return &Server{
		mux:         http.NewServeMux(),
		port:        env.ServerPort,
		handlerNote: handlerNote,
		handlerUser: handlerUser,
		middleware:  middleware,
	}
}

func (s *Server) Run() error {
	s.Routes()
	applogger.InfoLogger.Info(fmt.Sprintf("Servidor rodando em http://localhost:%s", s.port), "porta", s.port)
	if err := http.ListenAndServe(fmt.Sprintf(":%s", s.port), s.mux); err != nil {
		return err
	}
	return nil
}

func (s *Server) Routes() {
	fs := http.FileServer(http.Dir("./web/static"))
	s.mux.Handle("GET /static/", http.StripPrefix("/static/", fs))

	s.mux.HandleFunc("GET /", s.middleware.Logged(s.handlerUser.PageLogin))
	s.mux.HandleFunc("POST /", s.handlerUser.PageLoginPost)
	s.mux.HandleFunc("GET /register", s.middleware.Logged(s.handlerUser.PageRegister))
	s.mux.HandleFunc("POST /register", s.handlerUser.PageRegisterPost)

	s.mux.HandleFunc("GET /note", s.middleware.Auth(s.handlerNote.PageNotes))
	s.mux.HandleFunc("GET /note/{id}", s.middleware.Auth(s.handlerNote.PageNote))
	s.mux.HandleFunc("GET /new", s.middleware.Auth(s.handlerNote.PageNoteNew))
	s.mux.HandleFunc("POST /new", s.middleware.Auth(s.handlerNote.PageNoteNewPost))
	s.mux.HandleFunc("GET /note/edit/{id}", s.middleware.Auth(s.handlerNote.PageEdit))
	s.mux.HandleFunc("POST /note/edit/{id}", s.middleware.Auth(s.handlerNote.PageEditPost))
	s.mux.HandleFunc("DELETE /delete/{id}", s.middleware.Auth(s.handlerNote.DeleteNote))
}
