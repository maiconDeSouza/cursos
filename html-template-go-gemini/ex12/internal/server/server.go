package server

import (
	"curso/ex12/internal/handler"
	"fmt"
	"net/http"
)

type Server struct {
	Handler handler.HandlerInterface
	mux     *http.ServeMux
	port    int
}

func NewServer(handler handler.HandlerInterface, port int) *Server {
	return &Server{
		Handler: handler,
		mux:     http.NewServeMux(),
		port:    port,
	}
}

func (s *Server) Routes() {
	fs := http.FileServer(http.Dir("./ex12/static"))
	s.mux.Handle("GET /static/", http.StripPrefix("/static/", fs))

	s.mux.HandleFunc("GET /", s.Handler.Home)
	s.mux.HandleFunc("GET /{id}", s.Handler.DetailsPage)
	s.mux.HandleFunc("GET /search/", s.Handler.SearchBooks)
	s.mux.HandleFunc("GET /edit/{id}", s.Handler.EditBook)
	s.mux.HandleFunc("POST /update/{id}", s.Handler.UpdateBook)
}

func (s *Server) Run() {
	s.Routes()
	fmt.Printf("Servidor rodando em http://localhost:%d\n", s.port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", s.port), s.mux); err != nil {
		panic(err)
	}
}
