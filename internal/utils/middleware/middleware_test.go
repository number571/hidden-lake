package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/number571/hidden-lake/pkg/api"
)

func TestAuthorizationMiddleware(t *testing.T) {
	t.Parallel()

	nextCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusOK)
	})

	handler := AuthorizationMiddleware("secret-token", next)

	// 1. Без токена -> 401
	rec1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodGet, "/", nil)
	handler.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusUnauthorized || nextCalled {
		t.Fatalf("expected 401, got %d (nextCalled=%v)", rec1.Code, nextCalled)
	}

	// 2. Неверный токен -> 401
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.Header.Set(api.CHeaderAuthToken, "wrong-token")
	handler.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusUnauthorized || nextCalled {
		t.Fatalf("expected 401, got %d", rec2.Code)
	}

	// 3. Корректный токен -> 200
	rec3 := httptest.NewRecorder()
	req3 := httptest.NewRequest(http.MethodGet, "/", nil)
	req3.Header.Set(api.CHeaderAuthToken, "secret-token")
	handler.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusOK || !nextCalled {
		t.Fatalf("expected 200 and nextCalled=true, got %d, %v", rec3.Code, nextCalled)
	}
}

func TestLocalSecurityMiddleware(t *testing.T) {
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	tests := []struct {
		name           string
		allowedPort    uint16
		method         string
		host           string
		origin         string
		secFetchSite   string
		expectedStatus int
		expectedBody   string
	}{
		// --- Валидные сценарии ---
		{
			name:           "valid ipv4 loopback with exact port",
			allowedPort:    8080,
			method:         http.MethodGet,
			host:           "127.0.0.1:8080",
			expectedStatus: http.StatusOK,
			expectedBody:   "ok",
		},
		{
			name:           "valid localhost with matching origin",
			allowedPort:    8080,
			method:         http.MethodPost,
			host:           "localhost:8080",
			origin:         "http://localhost:8080",
			secFetchSite:   "same-origin",
			expectedStatus: http.StatusOK,
			expectedBody:   "ok",
		},
		{
			name:           "valid ipv6 loopback with https origin",
			allowedPort:    8080,
			method:         http.MethodPost,
			host:           "[::1]:8080",
			origin:         "https://[::1]:8080",
			expectedStatus: http.StatusOK,
			expectedBody:   "ok",
		},
		{
			name:           "valid any port when allowedPort is 0",
			allowedPort:    0,
			method:         http.MethodGet,
			host:           "127.0.0.1:54321",
			origin:         "http://localhost:9999",
			expectedStatus: http.StatusOK,
			expectedBody:   "ok",
		},
		{
			name:           "GET request with cross-site Sec-Fetch-Site is allowed if Host/Origin valid",
			allowedPort:    8080,
			method:         http.MethodGet,
			host:           "127.0.0.1:8080",
			secFetchSite:   "cross-site",
			expectedStatus: http.StatusOK,
			expectedBody:   "ok",
		},

		// --- Защита Host (DNS Rebinding) ---
		{
			name:           "forbidden external host",
			allowedPort:    8080,
			method:         http.MethodGet,
			host:           "evil.com:8080",
			expectedStatus: http.StatusForbidden,
			expectedBody:   "forbidden host",
		},
		{
			name:           "forbidden subdomain spoofing localhost",
			allowedPort:    8080,
			method:         http.MethodGet,
			host:           "https://evil.com",
			expectedStatus: http.StatusForbidden,
			expectedBody:   "forbidden host",
		},
		{
			name:           "forbidden wrong port",
			allowedPort:    8080,
			method:         http.MethodGet,
			host:           "127.0.0.1:9090",
			expectedStatus: http.StatusForbidden,
			expectedBody:   "forbidden host",
		},
		{
			name:           "forbidden host without port",
			allowedPort:    8080,
			method:         http.MethodGet,
			host:           "localhost",
			expectedStatus: http.StatusForbidden,
			expectedBody:   "forbidden host",
		},

		// --- Защита Origin (CSRF) ---
		{
			name:           "forbidden external origin",
			allowedPort:    8080,
			method:         http.MethodPost,
			host:           "127.0.0.1:8080",
			origin:         "https://example.com",
			expectedStatus: http.StatusForbidden,
			expectedBody:   "forbidden origin",
		},
		{
			name:           "forbidden origin with wrong port",
			allowedPort:    8080,
			method:         http.MethodPost,
			host:           "127.0.0.1:8080",
			origin:         "http://127.0.0.1:3000",
			expectedStatus: http.StatusForbidden,
			expectedBody:   "forbidden origin",
		},
		{
			name:           "forbidden null origin",
			allowedPort:    8080,
			method:         http.MethodPost,
			host:           "127.0.0.1:8080",
			origin:         "null",
			expectedStatus: http.StatusForbidden,
			expectedBody:   "forbidden origin",
		},

		// --- Защита Sec-Fetch-Site (CSRF без preflight) ---
		{
			name:           "forbidden cross-site POST",
			allowedPort:    8080,
			method:         http.MethodPost,
			host:           "127.0.0.1:8080",
			secFetchSite:   "cross-site",
			expectedStatus: http.StatusForbidden,
			expectedBody:   "cross-site request forbidden",
		},
		{
			name:           "forbidden cross-site PUT",
			allowedPort:    8080,
			method:         http.MethodPut,
			host:           "127.0.0.1:8080",
			secFetchSite:   "cross-site",
			expectedStatus: http.StatusForbidden,
			expectedBody:   "cross-site request forbidden",
		},
		{
			name:           "forbidden cross-site DELETE",
			allowedPort:    8080,
			method:         http.MethodDelete,
			host:           "127.0.0.1:8080",
			secFetchSite:   "cross-site",
			expectedStatus: http.StatusForbidden,
			expectedBody:   "cross-site request forbidden",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			handler := LocalSecurityMiddleware(tc.allowedPort, okHandler)

			req := httptest.NewRequest(tc.method, "http://"+tc.host+"/api/test", nil)
			req.Host = tc.host
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if tc.secFetchSite != "" {
				req.Header.Set("Sec-Fetch-Site", tc.secFetchSite)
			}

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tc.expectedStatus {
				t.Errorf("expected status %d, got %d", tc.expectedStatus, rec.Code)
			}
			if !strings.Contains(rec.Body.String(), tc.expectedBody) {
				t.Errorf("expected body to contain %q, got %q", tc.expectedBody, rec.Body.String())
			}
		})
	}
}
