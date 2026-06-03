package main

import (
	http2 "github.com/ZiyoevaAdiba/httpPractice/http"
	"github.com/ZiyoevaAdiba/httpPractice/internal/models"
	"github.com/ZiyoevaAdiba/httpPractice/internal/services"
	"github.com/ZiyoevaAdiba/httpPractice/internal/storage"
	"github.com/ZiyoevaAdiba/httpPractice/pkg/auditLogger"
	"github.com/ZiyoevaAdiba/httpPractice/pkg/logger"
	"net/http"

	"github.com/ZiyoevaAdiba/httpPractice/handlers"
)

func main() {
	eventsBus := make(chan models.Event)

	log := logger.New(true)
	auditLog := auditLogger.New(true)

	userStorage := storage.New("data/users.json", log)
	userService := services.New(userStorage, log)
	userHandler := handlers.New(userService, log, eventsBus)

	handler := http2.New(userHandler, auditLog, eventsBus)

	err := http.ListenAndServe(":8080", handler)
	if err != nil {
		return
	}
}
