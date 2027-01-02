package middleware

import (
	"net/http"
	"net/http/httptest"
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
