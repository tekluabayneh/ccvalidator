package app

import (
	"fmt"
	"log"
	"net/http"
)

type App struct {
	router http.Handler
}

func New() *App {
	app := &App{
		router: loadRouter(),
	}

	return app
}

func (app *App) Start() {

	server := &http.Server{
		Addr:    ":3000",
		Handler: app.router,
	}

	fmt.Println("server is running")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal("failed to start server", err)

	}
}
