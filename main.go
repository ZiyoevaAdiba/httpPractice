package main

import (
	"github.com/ZiyoevaAdiba/httpPractice/pkg/logger"
	"github.com/ZiyoevaAdiba/httpPractice/services"
	"net/http"

	"github.com/ZiyoevaAdiba/httpPractice/handlers"
	"github.com/ZiyoevaAdiba/httpPractice/middleware"
	"github.com/ZiyoevaAdiba/httpPractice/storage"
)

func main() {
	log := logger.New(true)

	userStorage := storage.New("data/users.json", log)
	userService := services.New(userStorage, log)
	userHandler := handlers.New(userService, log)

	mux := http.NewServeMux()

	handler := middleware.Logging(
		middleware.Auth(mux),
		log,
	)

	mux.HandleFunc("GET /users", userHandler.GetUsers)
	mux.HandleFunc("GET /users/{id}", userHandler.GetUserByID)
	mux.HandleFunc("POST /users", userHandler.CreateUser)
	mux.HandleFunc("PUT /users/{id}", userHandler.UpdateUser)

	err := http.ListenAndServe(":8080", handler)
	if err != nil {
		return
	}
}
