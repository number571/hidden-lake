package incoming

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/number571/go-peer/pkg/logger"
	hlk_settings "github.com/number571/hidden-lake/internal/kernel/pkg/settings"
	"github.com/number571/hidden-lake/internal/services/publisher/pkg/app/config"
	"github.com/number571/hidden-lake/internal/utils/broker"
	std_logger "github.com/number571/hidden-lake/internal/utils/logger/std"
	"github.com/number571/hidden-lake/pkg/api/services/publisher/client/dto"
)

func TestHandleIncomingSizeHTTP(t *testing.T) {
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

	msg := dto.NewMessage(
		dto.NewMessageHead(dto.CIncomingState, dto.NewMessageUID()),
		dto.NewMessageBody([]byte("hello, world!"), time.Now()),
	)
	db := newTsDatabase(true, true)
	_, _ = db.Push("", msg)

	handler := HandleIncomingSizeHTTP(ctx, httpLogger, cfg, db, msgBroker)
	if err := incomingSizeRequestOK(handler); err != nil {
		t.Fatal(err)
	}
	if err := incomingSizeRequestOKWithPublic(handler); err != nil {
		t.Fatal(err)
	}
	if err := incomingSizeRequestInvalidMethod(handler); err != nil {
		t.Fatal(err)
	}
	if err := incomingSizeRequestFriendIsNull(handler); err != nil {
		t.Fatal(err)
	}
	if err := incomingSizeRequestInvalidPublic(handler); err != nil {
		t.Fatal(err)
	}
}

func incomingSizeRequestOK(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()

	req := httptest.NewRequest(http.MethodGet, "/size", nil)

	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingSizeRequestOKWithPublic(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()

	req := httptest.NewRequest(http.MethodGet, "/size?pub", nil)

	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingSizeRequestInvalidMethod(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()

	req := httptest.NewRequest(http.MethodPost, "/size", nil)

	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusMethodNotAllowed {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingSizeRequestFriendIsNull(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()

	req := httptest.NewRequest(http.MethodGet, "/size", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadGateway {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingSizeRequestInvalidPublic(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()

	req := httptest.NewRequest(http.MethodGet, "/size?pub=12345", nil)

	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}
