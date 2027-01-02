package middleware

import (
	"net"
	"net/http"
	"strings"
)

// TODO:
func LocalSecurityMiddleware(bindAddr string, next http.Handler) http.Handler {
	bindHost, allowedPort, _ := net.SplitHostPort(bindAddr)
	isLoopbackBind := bindHost == "127.0.0.1" || bindHost == "localhost" || bindHost == "::1"

	isLoopbackHost := func(h string) bool {
		host, port, err := net.SplitHostPort(h)
		if err != nil {
			return false
		}
		if allowedPort != "" && port != allowedPort {
			return false
		}
		return host == "127.0.0.1" || host == "localhost" || host == "::1"
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isLoopbackBind && !isLoopbackHost(r.Host) {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}

		if origin := r.Header.Get("Origin"); origin != "" {
			originHost := strings.TrimPrefix(strings.TrimPrefix(origin, "http://"), "https://")
			if !isLoopbackHost(originHost) && originHost != r.Host {
				http.Error(w, "forbidden origin", http.StatusForbidden)
				return
			}
		}

		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodDelete {
			if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
				http.Error(w, "cross-site request forbidden", http.StatusForbidden)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}
