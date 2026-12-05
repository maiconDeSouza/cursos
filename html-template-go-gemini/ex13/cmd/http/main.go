package main

import (
	"curso/ex13/internal/handler"
	"curso/ex13/internal/model"
	"curso/ex13/internal/server"
	"curso/ex13/internal/service"
)

const PORT = 5555

func main() {
	rooms := model.NewRoom()
	service := service.NewService(rooms)
	handler := handler.NewHandler(service)
	server := server.NewServer(PORT, handler)
	server.Run()
}
