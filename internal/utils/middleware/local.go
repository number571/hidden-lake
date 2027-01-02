package middleware

import (
	"net"
	"net/http"
	"strconv"
	"strings"
)

func LocalSecurityMiddleware(allowedPort uint16, next http.Handler) http.Handler {
	isAllowedHost := func(h string) bool {
		host, port, err := net.SplitHostPort(h)
		if err != nil {
			return false
		}
		if allowedPort != 0 && port != strconv.Itoa(int(allowedPort)) {
			return false
		}
		return host == "127.0.0.1" || host == "localhost" || host == "::1"
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isAllowedHost(r.Host) {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}

		if origin := r.Header.Get("Origin"); origin != "" {
			originHost := strings.TrimPrefix(strings.TrimPrefix(origin, "http://"), "https://")
			if !isAllowedHost(originHost) {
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
