package main

import (
	http2 "github.com/ZiyoevaAdiba/httpPractice/http"
	"github.com/ZiyoevaAdiba/httpPractice/pkg/logger"
	"github.com/ZiyoevaAdiba/httpPractice/services"
	"net/http"

	"github.com/ZiyoevaAdiba/httpPractice/handlers"
	"github.com/ZiyoevaAdiba/httpPractice/storage"
)

func main() {
	log := logger.New(true)

	userStorage := storage.New("data/users.json", log)
	userService := services.New(userStorage, log)
	userHandler := handlers.New(userService, log)

	handler := http2.New(userHandler, log)

	err := http.ListenAndServe(":8080", handler)
	if err != nil {
		return
	}
}
