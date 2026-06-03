package http

import (
	"github.com/ZiyoevaAdiba/httpPractice/handlers"
	"github.com/ZiyoevaAdiba/httpPractice/internal/models"
	"github.com/ZiyoevaAdiba/httpPractice/middleware"
	"github.com/ZiyoevaAdiba/httpPractice/pkg/auditLogger"
	"net/http"
)

func New(userHandler *handlers.UserHandler, auditLogger *auditLogger.AuditLogger, ch <-chan models.Event) http.Handler {

	mux := http.NewServeMux()

	handler := middleware.Logging(
		middleware.Auth(mux),
		auditLogger,
		ch,
	)

	mux.HandleFunc("GET /users", userHandler.GetUsers)
	mux.HandleFunc("GET /users/{id}", userHandler.GetUserByID)
	mux.HandleFunc("POST /users", userHandler.CreateUser)
	mux.HandleFunc("PUT /users/{id}", userHandler.UpdateUser)

	return handler
}
