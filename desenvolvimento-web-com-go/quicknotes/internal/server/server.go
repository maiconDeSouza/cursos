package server

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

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
	s.mux.HandleFunc("GET /view/{note}", s.handler.View)

}

func (s *Server) Run() {
	s.Routes()
	fmt.Printf("Servidor rodando em http://localhost:%s\n", s.port)
	if err := http.ListenAndServe(fmt.Sprintf(":%s", s.port), s.mux); err != nil {
		slog.Error("falha ao iniciar servidor", slog.Any("error", err))
		os.Exit(1)
	}
}
