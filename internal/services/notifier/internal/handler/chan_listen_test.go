package handler

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/hidden-lake/internal/services/notifier/internal/message"
	"github.com/number571/hidden-lake/internal/utils/broker"
	std_logger "github.com/number571/hidden-lake/internal/utils/logger/std"
)

func TestHandleChanListenAPI(t *testing.T) {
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

	handlerX := HandleChanListenAPI(ctx, httpLogger, msgBroker)
	if err := chatSubscribeRequestOK(handlerX, msg, "111"); err != nil {
		t.Fatal(err)
	}
	if err := chatSubscribeRequestOK(handlerX, msg, "222"); err == nil {
		t.Fatal("success listen with limit of subscribers")
	}
	if err := chatSubscribeRequestInvalidMethod(handlerX); err != nil {
		t.Fatal(err)
	}

	msgBroker.Produce("aaa")
	if err := chatSubscribeRequestOK(handlerX, msg, "111"); err == nil {
		t.Fatal("success listen message with invalid type")
	}

	msg1 := []byte{1}
	msgBroker.Produce(message.NewMessageContainer("abc", msg1))
	if err := chatSubscribeRequestOK(handlerX, msg1, "111"); err != nil {
		t.Fatal(err)
	}
}

func chatSubscribeRequestOK(handler http.HandlerFunc, msgSend []byte, sid string) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&sid="+sid, nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if !bytes.Equal(body, msgSend) {
		return errors.New("invalid message") // nolint: err113
	}

	return nil
}

// func chatSubscribeRequestNoContent(handler http.HandlerFunc) error {
// 	w := httptest.NewRecorder()
// 	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&sid=111", nil)

// 	handler(w, req)
// 	res := w.Result()
// 	defer func() { _ = res.Body.Close() }()

// 	if res.StatusCode != http.StatusNoContent {
// 		return errors.New("bad status code") // nolint: err113
// 	}

// 	return nil
// }

func chatSubscribeRequestInvalidMethod(handler http.HandlerFunc) error {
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
