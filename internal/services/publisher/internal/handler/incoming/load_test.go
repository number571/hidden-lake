package incoming

import (
	"context"
	"errors"
	"fmt"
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

func TestHandleIncomingLoadHTTP(t *testing.T) {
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

	uid := msg.GetHead().GetUID()
	handler := HandleIncomingLoadHTTP(ctx, httpLogger, cfg, db, msgBroker)
	if err := incomingLoadRequestOKByUID(handler, uid); err != nil {
		t.Fatal(err)
	}
	if err := incomingLoadRequestOKByUIDWithPublic(handler, uid); err != nil {
		t.Fatal(err)
	}
	if err := incomingLoadRequestOKByNID(handler, 0); err != nil {
		t.Fatal(err)
	}
	if err := incomingLoadRequestInvalidMethod(handler, uid); err != nil {
		t.Fatal(err)
	}
	if err := incomingLoadRequestUnknownFriend(handler, uid); err != nil {
		t.Fatal(err)
	}
	if err := incomingLoadRequesDoubleIDParam(handler, uid, 0); err != nil {
		t.Fatal(err)
	}
	if err := incomingLoadRequestInvalidPublic(handler, uid); err != nil {
		t.Fatal(err)
	}
	if err := incomingLoadRequestUndefinedID(handler); err != nil {
		t.Fatal(err)
	}
	if err := incomingLoadRequestInvalidUID(handler); err != nil {
		t.Fatal(err)
	}
	if err := incomingLoadRequestInvalidNID(handler); err != nil {
		t.Fatal(err)
	}

	handlerX := HandleIncomingLoadHTTP(ctx, httpLogger, cfg, newTsDatabase(true, true), msgBroker)
	if err := incomingLoadRequestUnknownUID(handlerX); err != nil {
		t.Fatal(err)
	}

	handlerY := HandleIncomingLoadHTTP(ctx, httpLogger, cfg, newTsDatabase(true, false), msgBroker)
	if err := incomingLoadRequestOKByUID(handlerY, uid); err == nil {
		t.Fatal("success load with failed db.load")
	}
}

func incomingLoadRequestOKByUID(handler http.HandlerFunc, uid string) error {
	w := httptest.NewRecorder()

	path := fmt.Sprintf("/load?uid=%s", uid) // nolint:perfsprint
	req := httptest.NewRequest(http.MethodGet, path, nil)

	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingLoadRequestOKByUIDWithPublic(handler http.HandlerFunc, uid string) error {
	w := httptest.NewRecorder()

	path := fmt.Sprintf("/load?uid=%s&pub", uid) // nolint:perfsprint
	req := httptest.NewRequest(http.MethodGet, path, nil)

	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingLoadRequestInvalidMethod(handler http.HandlerFunc, uid string) error {
	w := httptest.NewRecorder()

	path := fmt.Sprintf("/load?uid=%s", uid) // nolint:perfsprint
	req := httptest.NewRequest(http.MethodPost, path, nil)

	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusMethodNotAllowed {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingLoadRequestUnknownFriend(handler http.HandlerFunc, uid string) error {
	w := httptest.NewRecorder()

	path := fmt.Sprintf("/load?uid=%s", uid) // nolint:perfsprint
	req := httptest.NewRequest(http.MethodGet, path, nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadGateway {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingLoadRequesDoubleIDParam(handler http.HandlerFunc, uid string, nid uint64) error {
	w := httptest.NewRecorder()

	path := fmt.Sprintf("/load?uid=%s&nid=%d", uid, nid) // nolint:perfsprint
	req := httptest.NewRequest(http.MethodGet, path, nil)

	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingLoadRequestOKByNID(handler http.HandlerFunc, nid uint64) error {
	w := httptest.NewRecorder()

	path := fmt.Sprintf("/load?nid=%d", nid) // nolint:perfsprint
	req := httptest.NewRequest(http.MethodGet, path, nil)

	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingLoadRequestInvalidPublic(handler http.HandlerFunc, uid string) error {
	w := httptest.NewRecorder()

	path := fmt.Sprintf("/load?uid=%s&pub=12345", uid) // nolint:perfsprint
	req := httptest.NewRequest(http.MethodGet, path, nil)

	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingLoadRequestUndefinedID(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()

	req := httptest.NewRequest(http.MethodGet, "/load", nil)

	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingLoadRequestInvalidUID(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()

	path := fmt.Sprintf("/load?uid=%s", "123") // nolint:perfsprint
	req := httptest.NewRequest(http.MethodGet, path, nil)

	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingLoadRequestInvalidNID(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()

	path := fmt.Sprintf("/load?nid=%s", "qwerty") // nolint:perfsprint
	req := httptest.NewRequest(http.MethodGet, path, nil)

	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}

func incomingLoadRequestUnknownUID(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()

	path := fmt.Sprintf("/load?uid=%s", dto.NewMessageUID()) // nolint:perfsprint
	req := httptest.NewRequest(http.MethodGet, path, nil)

	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusNotFound {
		return errors.New("bad status code") // nolint: err113
	}

	return nil
}
