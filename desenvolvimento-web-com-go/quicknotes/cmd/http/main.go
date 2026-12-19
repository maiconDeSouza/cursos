package main

import (
	"os"

	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/config"
	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/mvc/controller"
	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/mvc/controller/handler"
	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/mvc/model/repository"
	"github.com/maiconDeSouza/cursos/tree/main/desenvolvimento-web-com-go/quicknotes/internal/server"
)

func main() {
	config.InitLogger()

	env, err := config.InitENV()
	if err != nil {
		config.ErrorLogger.Error("Erro ao carregar arquivo .env", "error", err)
		os.Exit(1)
	}

	db, err := config.ConnectDB(env)
	if err != nil {
		config.ErrorLogger.Error("Erro ao subir db", "error", err)
		os.Exit(1)
	}

	repoNote := repository.NewNoteRepo(db)
	repoUser := repository.NewUserRepo(db)
	controller := controller.NewController(repoNote, repoUser)

	handler, err := handler.NewHandler(controller)
	if err != nil {
		config.ErrorLogger.Error("Erro ao gerar templates", "error", err)
		os.Exit(1)
	}

	server := server.NewServer(env.SERVER_PORT, handler)
	err = server.Run()
	if err != nil {
		config.ErrorLogger.Error("Erro subir servidor", "error", err)
		os.Exit(1)
	}
}
