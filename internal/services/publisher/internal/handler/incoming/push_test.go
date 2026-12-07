package incoming

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/number571/go-peer/pkg/logger"
	hlk_settings "github.com/number571/hidden-lake/internal/kernel/pkg/settings"
	"github.com/number571/hidden-lake/internal/services/publisher/internal/database"
	"github.com/number571/hidden-lake/internal/services/publisher/pkg/app/config"
	"github.com/number571/hidden-lake/internal/utils/broker"
	std_logger "github.com/number571/hidden-lake/internal/utils/logger/std"
	"github.com/number571/hidden-lake/pkg/api/services/publisher/client/dto"
)

func TestHandleIncomingPushHTTP(t *testing.T) {
	t.Parallel()

	logging, err := std_logger.LoadLogging([]string{})
	if err != nil {
		t.Fatal(err)
	}

	httpLogger := std_logger.NewStdLogger(
		logging,
		func(_ logger.ILogArg) string {
			return ""
		},
	)

	cfg := &config.SConfig{
		FSettings: &config.SConfigSettings{},
	}

	ctx := context.Background()
	msgBroker := broker.NewDataBroker(256, 256)

	handler := HandleIncomingPushHTTP(ctx, httpLogger, cfg, newTsDatabase(true, true), msgBroker)
	if err := incomingPushRequestOK(handler); err != nil {
		t.Fatal(err)
	}
	if err := incomingPushRequestUIDIsInvalid(handler); err != nil {
		t.Fatal(err)
	}
	if err := incomingPushRequestInvalidMessage(handler); err != nil {
		t.Fatal(err)
	}
	if err := incomingPushRequestMethod(handler); err != nil {
		t.Fatal(err)
	}
	if err := incomingPushRequestFriendIsNull(handler); err != nil {
		t.Fatal(err)
	}

	msg := dto.NewMessage(
		dto.NewMessageHead(dto.CIncomingState, dto.NewMessageUID()),
		dto.NewMessageBody([]byte("hello, world!"), time.Now()),
	)
	db := newTsDatabase(true, true)
	_, _ = db.Push("", msg)

	handlerA := HandleIncomingPushHTTP(ctx, httpLogger, cfg, db, msgBroker)
	if err := incomingPushRequestOKWithExist(handlerA); err != nil {
		t.Fatal(err)
	}

	cfg1 := &config.SConfig{
		FSettings: &config.SConfigSettings{FResponseEnabled: true},
	}

	handlerB := HandleIncomingPushHTTP(ctx, httpLogger, cfg1, newTsDatabase(true, true), msgBroker)
	if err := incomingPushRequestOK(handlerB); err != nil {
		t.Fatal(err)
	}

	handlerY := HandleIncomingPushHTTP(ctx, httpLogger, cfg, newTsDatabase(false, true), msgBroker)
	if err := incomingPushRequestOK(handlerY); err == nil {
		t.Fatal("request success with invalid push message")
	}

	handlerZ := HandleIncomingPushHTTP(ctx, httpLogger, cfg, newTsDatabase(true, false), msgBroker)
	if err := incomingPushRequestOK(handlerZ); err == nil {
		t.Fatal("request success with invalid load message")
	}
}

func incomingPushRequestOK(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()

	path := fmt.Sprintf("/push?uid=%s", dto.NewMessageUID()) // nolint:perfsprint
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBuffer([]byte("hello, world!")))

	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingPushRequestOKWithExist(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()

	path := fmt.Sprintf("/push?uid=%s", dto.NewMessageUID()) // nolint:perfsprint
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBuffer([]byte("hello, world!")))

	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusAccepted {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingPushRequestUIDIsInvalid(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()

	req := httptest.NewRequest(http.MethodPost, "/push?uid=123", bytes.NewBuffer([]byte("hello, world!")))

	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingPushRequestInvalidMessage(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()

	path := fmt.Sprintf("/push?uid=%s", dto.NewMessageUID()) // nolint:perfsprint
	req := httptest.NewRequest(http.MethodPost, path, nil)

	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingPushRequestFriendIsNull(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/push", bytes.NewBuffer([]byte("hello, world!")))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadGateway {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingPushRequestMethod(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/push", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusMethodNotAllowed {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

type tsDatabase struct {
	fPushOK bool
	fLoadOK bool
	fMsg    dto.IMessage
}

func newTsDatabase(pPushOK, pLoadOK bool) *tsDatabase {
	return &tsDatabase{
		fPushOK: pPushOK,
		fLoadOK: pLoadOK,
	}
}

func (p *tsDatabase) Close() error { return nil }

func (p *tsDatabase) Size(string) uint64 {
	if p.fMsg == nil {
		return 0
	}
	return 1
}

func (p *tsDatabase) Push(_ string, pM dto.IMessage) (uint64, error) {
	if !p.fPushOK {
		return 0, errors.New("some error") // nolint: err113
	}
	p.fMsg = pM
	return 0, nil
}

func (p *tsDatabase) Recv(string, string) error {
	return nil
}

func (p *tsDatabase) LoadByUID(string, string) (uint64, dto.IMessage, error) {
	if !p.fLoadOK {
		return 0, nil, errors.New("some error") // nolint: err113
	}
	if p.fMsg == nil {
		return 0, nil, database.ErrNotFoundMessage
	}
	return 0, p.fMsg, nil
}

func (p *tsDatabase) LoadByEnum(string, uint64) (dto.IMessage, error) {
	if !p.fLoadOK {
		return nil, errors.New("some error") // nolint: err113
	}
	if p.fMsg == nil {
		return nil, database.ErrNotFoundMessage
	}
	return p.fMsg, nil
}
