package middleware

import (
	"net/http"
)

var authorizedUsers = map[string]struct{}{
	"user1": {},
	"user2": {},
	"user3": {},
	"user4": {},
	"user5": {},
}

func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		token := r.Header.Get("Authorization")

		if _, ok := authorizedUsers[token]; !ok {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}
