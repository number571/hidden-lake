package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/hidden-lake/internal/services/publisher/pkg/settings"
	std_logger "github.com/number571/hidden-lake/internal/utils/logger/std"
	"github.com/number571/hidden-lake/pkg/api/services/publisher/client/dto"
	"github.com/number571/hidden-lake/pkg/network/response"
)

func TestHandleMsgboxLoadAPI(t *testing.T) {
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

	testdb := newTsDatabase(true, true, true)
	msg := dto.NewMessage(
		dto.NewMessageHead(dto.CIncomingState, dto.NewMessageUID()),
		dto.NewMessageBody([]byte{1}, time.Now()),
	)
	if _, err := testdb.Push("", msg); err != nil {
		t.Fatal(err)
	}

	resp := response.NewResponseBuilder().
		WithCode(200).
		WithHead(map[string]string{
			settings.CHeaderAnotherMessageIDOnLoad: msg.GetHead().GetUID(),
		}).
		WithBody([]byte{1})

	handlerX := HandleMsgboxLoadAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, true, true, resp), testdb)
	if err := chatHistoryLoadRequestOK(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistoryLoadRequestOKWithRemote(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistoryLoadRequestInvalidNID(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistoryLoadRequestInvalidUID(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistoryLoadRequestOKWithPublic(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistoryLoadRequestPublicIsInvalid(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistoryLoadRequestWithUnsupportedRemote(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistoryLoadRequestRemoteIsInvalid(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistoryLoadRequestFriendIsNull(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistoryLoadRequestWithDoubleID(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistoryLoadRequestInvalidMethod(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistoryLoadRequestCountParse(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := chatHistoryLoadRequestStartParse(handlerX); err != nil {
		t.Fatal(err)
	}

	handlerY := HandleMsgboxLoadAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, true, true, resp), newTsDatabase(true, true, true))
	if err := chatHistoryLoadRequestOK(handlerY); err == nil {
		t.Fatal("success request with not found message")
	}

	handlerZ := HandleMsgboxLoadAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, true, true, resp), newTsDatabase(false, true, true))
	if err := chatHistoryLoadRequestOK(handlerZ); err == nil {
		t.Fatal("success request with load message error")
	}

	resp2 := response.NewResponseBuilder().
		WithCode(200).
		WithHead(map[string]string{
			settings.CHeaderAnotherMessageIDOnLoad: msg.GetHead().GetUID(),
			settings.CHeaderMessageStateOnLoad:     fmt.Sprintf("%d", dto.CIncomingState),
		}).
		WithBody([]byte{1})

	handlerA := HandleMsgboxLoadAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, true, true, resp2), newTsDatabase(true, true, true))
	if err := chatHistoryLoadRequestOKWithPublicAndUIDAndRemote(handlerA); err != nil {
		t.Fatal(err)
	}

	handlerB := HandleMsgboxLoadAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, false, true, resp2), newTsDatabase(true, true, true))
	if err := chatHistoryLoadRequestOKWithPublicAndUIDAndRemote(handlerB); err == nil {
		t.Fatal("success load with response error")
	}

	resp3 := response.NewResponseBuilder().
		WithCode(400).
		WithHead(map[string]string{
			settings.CHeaderAnotherMessageIDOnLoad: msg.GetHead().GetUID(),
			settings.CHeaderMessageStateOnLoad:     fmt.Sprintf("%d", dto.CIncomingState),
		}).
		WithBody([]byte{1})

	handlerC := HandleMsgboxLoadAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, true, true, resp3), newTsDatabase(true, true, true))
	if err := chatHistoryLoadRequestOKWithPublicAndUIDAndRemote(handlerC); err == nil {
		t.Fatal("success load with bad response status code")
	}

	resp4 := response.NewResponseBuilder().
		WithCode(200).
		WithHead(map[string]string{
			settings.CHeaderAnotherMessageIDOnLoad: msg.GetHead().GetUID(),
			settings.CHeaderMessageStateOnLoad:     fmt.Sprintf("%d", dto.CIncomingState),
		})

	handlerD := HandleMsgboxLoadAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, true, true, resp4), newTsDatabase(true, true, true))
	if err := chatHistoryLoadRequestOKWithPublicAndUIDAndRemote(handlerD); err == nil {
		t.Fatal("success load with invalid response body")
	}

	resp5 := response.NewResponseBuilder().
		WithCode(200).
		WithHead(map[string]string{
			settings.CHeaderAnotherMessageIDOnLoad: msg.GetHead().GetUID(),
		}).
		WithBody([]byte{1})

	handlerE := HandleMsgboxLoadAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, true, true, resp5), newTsDatabase(true, true, true))
	if err := chatHistoryLoadRequestOKWithPublicAndUIDAndRemote(handlerE); err == nil {
		t.Fatal("success load with invalid message state on load")
	}

	handlerF := HandleMsgboxLoadAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, true, true, resp2), newTsDatabase(true, false, true))
	if err := chatHistoryLoadRequestOKWithPublicAndUIDAndRemote(handlerF); err == nil {
		t.Fatal("success load with db.push error")
	}

	resp6 := response.NewResponseBuilder().
		WithCode(200).
		WithHead(map[string]string{
			settings.CHeaderMessageStateOnLoad: fmt.Sprintf("%d", dto.CIncomingState),
		}).
		WithBody([]byte{1})

	handlerG := HandleMsgboxLoadAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, true, true, resp6), newTsDatabase(true, true, true))
	if err := chatHistoryLoadRequestOKWithRemote(handlerG); err == nil {
		t.Fatal("success load with invalid message id on load")
	}

	handlerH := HandleMsgboxLoadAPI(ctx, httpLogger, &tsConfig{}, newTsHLKClient(true, true, true, resp2), newTsDatabase(false, true, true))
	if err := chatHistoryLoadRequestOKWithRemote(handlerH); err == nil {
		t.Fatal("success load with db.load error")
	}
}

func chatHistoryLoadRequestOK(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&nid=0", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistoryLoadRequestOKWithRemote(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&nid=0&remote=1", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistoryLoadRequestInvalidUID(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&uid=123", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistoryLoadRequestInvalidNID(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&nid=qwerty", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistoryLoadRequestOKWithPublic(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&nid=0&pub", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistoryLoadRequestOKWithPublicAndUIDAndRemote(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&remote=1&pub&uid="+dto.NewMessageUID(), nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistoryLoadRequestWithUnsupportedRemote(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&nid=0&remote=2", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusUnsupportedMediaType {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistoryLoadRequestPublicIsInvalid(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&nid=0&pub=12345", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistoryLoadRequestRemoteIsInvalid(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&nid=0&remote=12345", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistoryLoadRequestFriendIsNull(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=&nid=0", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistoryLoadRequestWithDoubleID(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&nid=0&uid="+dto.NewMessageUID(), nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistoryLoadRequestInvalidMethod(handler http.HandlerFunc) error {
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

func chatHistoryLoadRequestCountParse(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&count=qqq", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func chatHistoryLoadRequestStartParse(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}
