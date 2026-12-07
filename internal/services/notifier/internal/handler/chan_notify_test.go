package handler

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/hidden-lake/internal/services/notifier/internal/message"
	"github.com/number571/hidden-lake/internal/utils/broker"
	std_logger "github.com/number571/hidden-lake/internal/utils/logger/std"
)

func TestHandleChanNotifyAPI(t *testing.T) {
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

	msg := []byte("hello, world!")
	msgBroker := broker.NewDataBroker(8, 1)
	go func() {
		time.Sleep(100 * time.Millisecond)
		msgBroker.Produce(message.NewMessageContainer("abc", msg))
	}()

	handlerX := HandleChanNotifyAPI(ctx, httpLogger, newTsHLKClient(true, false))
	if err := chatNotifyRequestOK(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatNotifyRequestOKWithWait(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatNotifyRequestGetOK(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatNotifyRequestInvalidMethod(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatNotifyRequestFriendIsNull(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatNotifyRequestWaitIsInvalid(handlerX); err != nil {
		t.Fatal(err)
	}

	handlerY := HandleChanNotifyAPI(ctx, httpLogger, newTsHLKClient(true, true))
	if err := chatNotifyRequestGetOK(handlerY); err == nil {
		t.Fatal("success GET with limit payload")
	}

	handlerZ := HandleChanNotifyAPI(ctx, httpLogger, newTsHLKClient(false, false))
	if err := chatNotifyRequestOK(handlerZ); err == nil {
		t.Fatal("success do request with error")
	}
}

func chatNotifyRequestOK(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/?friend=abc", bytes.NewBuffer([]byte("hello, world!")))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatNotifyRequestOKWithWait(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/?friend=abc&wait", bytes.NewBuffer([]byte("hello, world!")))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatNotifyRequestFriendIsNull(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/?friend=", bytes.NewBuffer([]byte("hello, world!")))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatNotifyRequestWaitIsInvalid(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/?friend=abc&wait=12345", bytes.NewBuffer([]byte("hello, world!")))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatNotifyRequestGetOK(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatNotifyRequestInvalidMethod(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/?friend=abc", bytes.NewBuffer([]byte("hello, world!")))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusMethodNotAllowed {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}
