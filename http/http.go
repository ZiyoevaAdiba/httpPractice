package http

import (
	"github.com/ZiyoevaAdiba/httpPractice/handlers"
	"github.com/ZiyoevaAdiba/httpPractice/middleware"
	"github.com/ZiyoevaAdiba/httpPractice/pkg/logger"
	"net/http"
)

func New(userHandler *handlers.UserHandler, logger *logger.Logger) http.Handler {

	mux := http.NewServeMux()

	handler := middleware.Logging(
		middleware.Auth(mux),
		logger,
	)

	mux.HandleFunc("GET /users", userHandler.GetUsers)
	mux.HandleFunc("GET /users/{id}", userHandler.GetUserByID)
	mux.HandleFunc("POST /users", userHandler.CreateUser)
	mux.HandleFunc("PUT /users/{id}", userHandler.UpdateUser)

	return handler
}
