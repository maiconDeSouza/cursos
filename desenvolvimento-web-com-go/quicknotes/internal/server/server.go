package server

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/mvc/controller/handler"
)

type Server struct {
	mux     *http.ServeMux
	port    string
	handler handler.HandlerInterface
}

func NewServer(port string, h handler.HandlerInterface) *Server {
	return &Server{
		mux:     http.NewServeMux(),
		port:    port,
		handler: h,
	}
}

func (s *Server) Routes() {
	fs := http.FileServer(http.Dir("./internal/mvc/view/static"))
	s.mux.Handle("GET /static/", http.StripPrefix("/static/", fs))

	s.mux.HandleFunc("GET /", s.handler.Home)
	s.mux.HandleFunc("GET /note/{id}", s.handler.Note)
	s.mux.HandleFunc("GET /note/new", s.handler.New)
	s.mux.HandleFunc("POST /note/new", s.handler.Create)
	s.mux.HandleFunc("DELETE /note/delete/{id}", s.handler.Delete)
	s.mux.HandleFunc("GET /note/edit/{id}", s.handler.Edit)
	s.mux.HandleFunc("POST /note/edit/{id}", s.handler.Update)

}

func (s *Server) Run() error {
	s.Routes()
	slog.Info(fmt.Sprintf("Servidor rodando em http://localhost:%s\n", s.port))
	if err := http.ListenAndServe(fmt.Sprintf(":%s", s.port), s.mux); err != nil {
		return err
	}
	return nil
}
