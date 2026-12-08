package server

import (
	"curso/ex14/internal/handler"
	"fmt"
	"net/http"
)

type Server struct {
	mux     *http.ServeMux
	port    int
	handler handler.HandlerInterface
}

func NewServer(port int, h handler.HandlerInterface) *Server {
	return &Server{
		mux:     http.NewServeMux(),
		port:    port,
		handler: h,
	}
}

func (s *Server) Routes() {
	fs := http.FileServer(http.Dir("./ex14/static"))
	s.mux.Handle("GET /static/", http.StripPrefix("/static/", fs))

	s.mux.HandleFunc("GET /", s.handler.Home)
	s.mux.HandleFunc("GET /catalog", s.handler.Catalog)
	s.mux.HandleFunc("GET /catalog/filter", s.handler.Filter)

}

func (s *Server) Run() {
	s.Routes()
	fmt.Printf("Servidor rodando em http://localhost:%d\n", s.port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", s.port), s.mux); err != nil {
		panic(err)
	}
}
