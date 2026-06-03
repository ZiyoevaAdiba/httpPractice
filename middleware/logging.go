package middleware

import (
	"github.com/ZiyoevaAdiba/httpPractice/internal/models"
	"github.com/ZiyoevaAdiba/httpPractice/pkg/auditLogger"
	"net/http"
)

func Logging(next http.Handler, log *auditLogger.AuditLogger, events <-chan models.Event) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		go func() {
			log.EventConsumer(events)
		}()

		next.ServeHTTP(w, r)
	})
}
