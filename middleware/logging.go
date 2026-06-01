package middleware

import (
	"github.com/ZiyoevaAdiba/httpPractice/pkg/logger"

	"go.uber.org/zap"

	"net/http"
)

func Logging(next http.Handler, log *logger.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Info("Request data:",
			zap.String("method", r.Method),
			zap.String("url", r.URL.Path),
			zap.String("id", r.PathValue("id")),
		)

		next.ServeHTTP(w, r)
	})
}
