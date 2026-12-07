package handler

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/hidden-lake/internal/services/publisher/internal/message"
	"github.com/number571/hidden-lake/internal/utils/broker"
	std_logger "github.com/number571/hidden-lake/internal/utils/logger/std"
	"github.com/number571/hidden-lake/pkg/api/services/publisher/client/dto"
)

func TestHandleMsgboxListenAPI(t *testing.T) {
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

	msg := dto.NewMessage(
		dto.NewMessageHead(dto.CIncomingState, dto.NewMessageUID()),
		dto.NewMessageBody([]byte("hello, world!"), time.Now()),
	)
	msgBroker := broker.NewDataBroker(8, 1)
	go func() {
		time.Sleep(100 * time.Millisecond)
		msgBroker.Produce(message.NewMessageContainer("abc", 0, msg))
	}()

	handlerX := HandleMsgboxListenAPI(ctx, httpLogger, msgBroker)
	if err := chatSubscribeRequestOK(handlerX, msg, "111"); err != nil {
		t.Fatal(err)
	}
	if err := chatSubscribeRequestOK(handlerX, msg, "222"); err == nil {
		t.Fatal("success double subscribe with has limit of subscribers")
	}
	if err := chatSubscribeRequestInvalidMethod(handlerX); err != nil {
		t.Fatal(err)
	}

	msgBroker.Produce("hello")
	if err := chatSubscribeRequestOK(handlerX, msg, "111"); err == nil {
		t.Fatal("success consume message with invalid type")
	}
}

func chatSubscribeRequestOK(handler http.HandlerFunc, msgSend dto.IMessage, sid string) error {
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

	msgBody, err := dto.LoadMessageBody(body)
	if err != nil {
		return err
	}
	if msgBody.ToString() != msgSend.GetBody().ToString() {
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
