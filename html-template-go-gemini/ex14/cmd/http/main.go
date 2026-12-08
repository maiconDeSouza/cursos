package main

import (
	"curso/ex14/internal/handler"
	"curso/ex14/internal/model"
	"curso/ex14/internal/server"
	"curso/ex14/internal/service"
)

const PORT = 2223

func main() {
	cards := model.NewSampleCards()
	user := model.NewUser()
	service := service.NewService(&cards, user)
	handler := handler.NewHandler(service)
	server := server.NewServer(PORT, handler)

	server.Run()
}
