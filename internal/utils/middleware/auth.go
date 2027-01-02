package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/number571/hidden-lake/pkg/api"
)

func AuthorizationMiddleware(expectedToken string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get(api.CHeaderAuthToken)
		if subtle.ConstantTimeCompare([]byte(authHeader), []byte(expectedToken)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
