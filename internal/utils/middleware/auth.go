package middleware

import (
	"net/http"

	"github.com/number571/hidden-lake/pkg/api"
)

func AuthMiddlewareHandler(expectedToken string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get(api.CHeaderAuthToken)
		if authHeader != expectedToken {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
