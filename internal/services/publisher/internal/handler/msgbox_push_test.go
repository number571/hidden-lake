package handler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/hidden-lake/internal/services/publisher/internal/handler/process"
	std_logger "github.com/number571/hidden-lake/internal/utils/logger/std"
	"github.com/number571/hidden-lake/pkg/api/services/publisher/client/dto"
	"github.com/number571/hidden-lake/pkg/api/services/publisher/limiter"
	"github.com/number571/hidden-lake/pkg/network/response"
)

func TestHandleMsgboxPushAPI(t *testing.T) {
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

	resp := response.NewResponseBuilder().WithCode(200).WithBody([]byte{1})

	if _, err := limiter.GetLimitOnPushRequestSize(ctx, newTsHLKClient(true, true, true, resp)); err == nil {
		t.Fatal("success get limit payload with incorrect size")
	}

	processManager := process.NewPublishProcessManager()

	handlerX := HandleMsgboxPushAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, true, false, resp), newTsDatabase(true, true, true), processManager)
	if err := chatMessageGetRequestOK(handlerX); err != nil {
		t.Fatal(err)
	}

	handlerY := HandleMsgboxPushAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(false, true, false, resp), newTsDatabase(true, true, true), processManager)
	if err := chatMessageGetRequestOK(handlerY); err == nil {
		t.Fatal("success request with get settings error")
	}

	if err := chatMessagePostRequestOK(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatMessagePostRequestOKWithoutUID(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatMessagePostRequestOKWithPublic(handlerX, http.StatusOK); err != nil {
		t.Fatal(err)
	}
	if err := chatMessagePostRequestUIDIsInvalid(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatMessagePostRequestPublicIsInvalid(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatMessagePostRequesRemoteIsInvalid(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatMessagePostRequestFriendIsNull(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatMessageRequestInvalidMethod(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatMessageRequestInvalidMessage(handlerX); err != nil {
		t.Fatal(err)
	}

	handlerA := HandleMsgboxPushAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, false, false, resp), newTsDatabase(true, true, true), processManager)
	if err := chatMessagePostRequestOK(handlerA); err == nil {
		t.Fatal("success request with send message error")
	}
	handlerB := HandleMsgboxPushAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, true, false, resp), newTsDatabase(true, false, true), processManager)
	if err := chatMessagePostRequestOK(handlerB); err == nil {
		t.Fatal("success request with size message error")
	}
	handlerC := HandleMsgboxPushAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, true, false, resp), newTsDatabase(false, true, true), processManager)
	if err := chatMessagePostRequestOK(handlerC); err == nil {
		t.Fatal("success request with load message error")
	}
	handlerD := HandleMsgboxPushAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(false, true, false, resp), newTsDatabase(true, true, true), processManager)
	if err := chatMessagePostRequestOKWithPublic(handlerD, http.StatusAccepted); err != nil {
		t.Fatal(err)
	}
	handlerE := HandleMsgboxPushAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(false, true, false, resp), newTsDatabase(true, true, true), processManager)
	if err := chatMessagePostRequestOKWithRemote(handlerE); err != nil {
		t.Fatal(err)
	}
	handlerF := HandleMsgboxPushAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(false, false, false, resp), newTsDatabase(true, true, true), processManager)
	if err := chatMessagePostRequestOKWithRemote(handlerF); err == nil {
		t.Fatal("success push message with node.send error")
	}
	handlerG := HandleMsgboxPushAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(false, true, false, resp), newTsDatabase(true, true, false), processManager)
	if err := chatMessagePostRequestOK(handlerG); err == nil {
		t.Fatal("success push message with db.recv error")
	}

	resp2 := response.NewResponseBuilder().WithCode(400).WithBody([]byte{1})
	handlerH := HandleMsgboxPushAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, true, false, resp2), newTsDatabase(true, true, true), processManager)
	if err := chatMessagePostRequestOK(handlerH); err == nil {
		t.Fatal("success push message with invalid response code")
	}
}

func chatMessageGetRequestOK(handler http.HandlerFunc) error {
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

func chatMessagePostRequestOK(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/?friend=abc&remote=1&uid="+dto.NewMessageUID(), bytes.NewBuffer([]byte("hello, world!")))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatMessagePostRequestOKWithRemote(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/?friend=abc&remote=%d&uid=%s", 2, dto.NewMessageUID()), bytes.NewBuffer([]byte("hello, world!")))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusCreated {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatMessagePostRequestOKWithoutUID(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/?friend=abc&remote=1", bytes.NewBuffer([]byte("hello, world!")))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatMessagePostRequestOKWithPublic(handler http.HandlerFunc, code int) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/?friend=abc&pub&remote=1&uid="+dto.NewMessageUID(), bytes.NewBuffer([]byte("hello, world!")))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != code {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatMessagePostRequestUIDIsInvalid(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/?friend=abc&remote=1&uid=123", bytes.NewBuffer([]byte("hello, world!")))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatMessagePostRequestPublicIsInvalid(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/?friend=abc&pub=12345&remote=1&uid="+dto.NewMessageUID(), bytes.NewBuffer([]byte("hello, world!")))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}
func chatMessagePostRequesRemoteIsInvalid(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/?friend=abc&remote=999&uid="+dto.NewMessageUID(), bytes.NewBuffer([]byte("hello, world!")))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatMessagePostRequestFriendIsNull(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/?friend=&remote=1&uid="+dto.NewMessageUID(), bytes.NewBuffer([]byte("hello, world!")))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatMessageRequestInvalidMethod(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusMethodNotAllowed {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatMessageRequestInvalidMessage(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBuffer([]byte("")))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}
