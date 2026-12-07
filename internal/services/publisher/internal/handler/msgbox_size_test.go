package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/number571/go-peer/pkg/logger"
	std_logger "github.com/number571/hidden-lake/internal/utils/logger/std"
	"github.com/number571/hidden-lake/pkg/network/response"
)

func TestHandleMsgboxSizeAPI(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	httpLogger := std_logger.NewStdLogger(
		func() std_logger.ILogging {
			logging, err := std_logger.LoadLogging([]string{})
			if err != nil {
				panic(err)
			}
			return logging
		}(),
		func(_ logger.ILogArg) string {
			return ""
		},
	)

	resp := response.NewResponseBuilder().WithCode(200).WithBody([]byte("1"))

	handlerX := HandleMsgboxSizeAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, true, true, resp), newTsDatabase(true, true, true))
	if err := chatHistorySizeRequestOK(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistorySizeRequestOKWithRemote(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistorySizeRequestOKWithPublic(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistorySizeRequestPublicIsInvalid(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistorySizeRequestFriendIsNull(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistorySizeRequestRemoteIsInvalid(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistorySizeRequestRemoteUnsupported(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistorySizeRequestInvalidMethod(handlerX); err != nil {
		t.Fatal(err)
	}

	handlerY := HandleMsgboxSizeAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, false, true, resp), newTsDatabase(true, true, true))
	if err := chatHistorySizeRequestOKWithRemote(handlerY); err == nil {
		t.Fatal("success get size with node.fetch error")
	}

	resp2 := response.NewResponseBuilder().WithCode(400).WithBody([]byte("1"))
	handlerZ := HandleMsgboxSizeAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, true, true, resp2), newTsDatabase(true, true, true))
	if err := chatHistorySizeRequestOKWithRemote(handlerZ); err == nil {
		t.Fatal("success get size with invalid response code")
	}

	resp3 := response.NewResponseBuilder().WithCode(200).WithBody([]byte("qwerty"))
	handlerA := HandleMsgboxSizeAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, true, true, resp3), newTsDatabase(true, true, true))
	if err := chatHistorySizeRequestOKWithRemote(handlerA); err == nil {
		t.Fatal("success get size with invalid response body")
	}
}

func chatHistorySizeRequestOK(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistorySizeRequestOKWithRemote(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&remote=1", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistorySizeRequestOKWithPublic(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&pub", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistorySizeRequestFriendIsNull(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistorySizeRequestPublicIsInvalid(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&pub=12345", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistorySizeRequestRemoteIsInvalid(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&remote=1234", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistorySizeRequestRemoteUnsupported(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&remote=2", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusUnsupportedMediaType {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistorySizeRequestInvalidMethod(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusMethodNotAllowed {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}
