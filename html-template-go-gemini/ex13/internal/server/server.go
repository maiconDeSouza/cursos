package server

import (
	"curso/ex13/internal/handler"
	"fmt"
	"net/http"
)

type Server struct {
	mux     *http.ServeMux
	port    int
	handler handler.HaldlerInterface
}

func NewServer(port int, h handler.HaldlerInterface) *Server {
	return &Server{
		mux:     http.NewServeMux(),
		port:    port,
		handler: h,
	}
}

func (s *Server) Routes() {
	fs := http.FileServer(http.Dir("./ex13/static"))
	s.mux.Handle("GET /static/", http.StripPrefix("/static/", fs))

	s.mux.HandleFunc("GET /", s.handler.Home)
	s.mux.HandleFunc("GET /{uuid}", s.handler.Details)
	s.mux.HandleFunc("POST /available", s.handler.Available)
	s.mux.HandleFunc("POST /release", s.handler.Release)
	s.mux.HandleFunc("GET /filter", s.handler.Filter)
}

func (s *Server) Run() {
	s.Routes()
	fmt.Printf("Servidor rodando em http://localhost:%d\n", s.port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", s.port), s.mux); err != nil {
		panic(err)
	}
}
