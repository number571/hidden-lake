package handler

// import (
// 	"errors"
// 	"io"
// 	"net/http"
// 	"net/http/httptest"
// 	"testing"

// 	"github.com/number571/go-peer/pkg/logger"
// )

// func TestHandleConfigSettingsAPI(t *testing.T) {
// 	t.Parallel()

// 	log := logger.NewLogger(
// 		logger.NewSettings(&logger.SSettings{}),
// 		func(_ logger.ILogArg) string { return "" },
// 	)

// 	handler := HandleConfigSettingsAPI(&tsConfig{}, log)
// 	if err := settingsAPIRequestOK(handler); err != nil {
// 		t.Fatal(err)
// 	}

// 	if err := settingsAPIRequestMethod(handler); err == nil {
// 		t.Fatal("request success with invalid method")
// 	}
// }

// func settingsAPIRequestOK(handler http.HandlerFunc) error {
// 	w := httptest.NewRecorder()
// 	req := httptest.NewRequest(http.MethodGet, "/", nil)

// 	handler(w, req)
// 	res := w.Result()
// 	defer func() { _ = res.Body.Close() }()

// 	if res.StatusCode != http.StatusOK {
// 		return errors.New("bad status code") //nolint: err113
// 	}

// 	if _, err := io.ReadAll(res.Body); err != nil {
// 		return err
// 	}

// 	return nil
// }

// func settingsAPIRequestMethod(handler http.HandlerFunc) error {
// 	w := httptest.NewRecorder()
// 	req := httptest.NewRequest(http.MethodPost, "/", nil)

// 	handler(w, req)
// 	res := w.Result()
// 	defer func() { _ = res.Body.Close() }()

// 	if res.StatusCode != http.StatusOK {
// 		return errors.New("bad status code") //nolint: err113
// 	}

// 	if _, err := io.ReadAll(res.Body); err != nil {
// 		return err
// 	}

// 	return nil
// }
