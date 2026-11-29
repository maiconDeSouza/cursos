package main

import (
	"curso/ex12/internal/handler"
	"curso/ex12/internal/model"
	"curso/ex12/internal/server"
	"curso/ex12/internal/service"
)

func main() {
	books := model.NewBooks()
	service := service.NewService(books)
	handler := handler.NewHandler(service)
	server := server.NewServer(handler, 1935)

	server.Run()
}
