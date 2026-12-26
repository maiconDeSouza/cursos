package main

import (
	"os"

	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/config"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/http/handler"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/http/middleware"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/http/server"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/note"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/platform/applogger"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/platform/database"
	"github.com/maiconDeSouza/cursos/desenvolvimento-web-com-go/quicknotes/internal/user"
)

func main() {
	applogger.InitLogger()

	env, err := config.InitENV()
	if err != nil {
		applogger.ErrorLogger.Error("Erro ao carregar arquivo .env", "erro", err)
		os.Exit(1)
	}

	db, err := database.ConnectDB(env)
	if err != nil {
		applogger.ErrorLogger.Error("Erro ao subir db", "erro", err)
		os.Exit(1)
	}

	repoNote := note.NewNoteRepo(db)
	repoUser := user.NewUserRepo(db)

	serviceNote := note.NewServiceNote(repoNote)
	serviceUser := user.NewServiceUser(repoUser)

	middleware := middleware.NewMiddleware(env)
	handlerNote, err := handler.NewHandlerNote(env, serviceNote)
	if err != nil {
		applogger.ErrorLogger.Error("Erro ao parsear templates", "erro", err)
		os.Exit(1)
	}
	handlerUser, err := handler.NewHandlerUser(env, serviceUser)
	if err != nil {
		applogger.ErrorLogger.Error("Erro ao parsear templates", "erro", err)
		os.Exit(1)
	}

	httpServer := server.NewServer(env, handlerNote, handlerUser, middleware)

	if err := httpServer.Run(); err != nil {
		applogger.ErrorLogger.Error("Erro subir servidor", "erro", err)
		os.Exit(1)
	}
}
