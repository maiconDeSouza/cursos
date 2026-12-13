package main

import (
	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/config"
	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/mvc/controller/handler"
	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/server"
)

func main() {
	config.InitLogger()
	env := config.InitENV()
	handler := handler.NewHandler()

	server := server.NewServer(env.SERVER_PORT, handler)

	server.Run()

}
