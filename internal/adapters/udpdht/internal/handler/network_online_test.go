package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	"github.com/number571/go-peer/pkg/logger"
	hla_udpdht "github.com/number571/hidden-lake/pkg/network/adapters/udpdht"
)

func TestHandleNetworkOnlineAPI(t *testing.T) {
	t.Parallel()

	log := logger.NewLogger(
		logger.NewSettings(&logger.SSettings{}),
		func(_ logger.ILogArg) string { return "" },
	)

	handler := HandleNetworkOnlineAPI(log, &tsUDPDHTAdapter{fDelOK: true})
	if err := networkOnlineRequestMethod(handler); err != nil {
		t.Fatal(err)
	}
	if err := networkOnlineRequestGET(handler); err != nil {
		t.Fatal(err)
	}
	if err := networkOnlineRequestURLParse(handler); err != nil {
		t.Fatal(err)
	}
	if err := networkOnlineRequestURLScheme(handler); err != nil {
		t.Fatal(err)
	}
	if err := networkOnlineRequestDelConnection(handler, http.StatusOK); err != nil {
		t.Fatal(err)
	}

	handlerFail := HandleNetworkOnlineAPI(log, &tsUDPDHTAdapter{fDelOK: false})
	if err := networkOnlineRequestDelConnection(handlerFail, http.StatusInternalServerError); err != nil {
		t.Fatal(err)
	}
}

func networkOnlineRequestMethod(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusMethodNotAllowed {
		return errors.New("bad status code") //nolint: err113
	}
	return nil
}

func networkOnlineRequestGET(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") //nolint: err113
	}
	return nil
}

func networkOnlineRequestURLParse(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/", strings.NewReader(":::invalid_url"))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusTeapot {
		return errors.New("bad status code") //nolint: err113
	}
	return nil
}

func networkOnlineRequestURLScheme(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/", strings.NewReader("http://127.0.0.1:9000"))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusAccepted {
		return errors.New("bad status code") //nolint: err113
	}
	return nil
}

func networkOnlineRequestDelConnection(handler http.HandlerFunc, code int) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/", strings.NewReader("udpdht://127.0.0.1:9001"))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != code {
		return errors.New("bad status code") //nolint: err113
	}
	return nil
}

var (
	_ hla_udpdht.IUDPDHTAdapter = &tsUDPDHTAdapter{}
)

type tsUDPDHTAdapter struct {
	fDelOK bool
}

func (p *tsUDPDHTAdapter) Run(context.Context) error                        { return nil }
func (p *tsUDPDHTAdapter) Produce(context.Context, layer1.IMessage) error   { return nil }
func (p *tsUDPDHTAdapter) Consume(context.Context) (layer1.IMessage, error) { return nil, nil }
func (p *tsUDPDHTAdapter) WithLogger(string, logger.ILogger) hla_udpdht.IUDPDHTAdapter {
	return p
}
func (p *tsUDPDHTAdapter) GetOnlines() []string {
	return []string{"127.0.0.1:9001", "127.0.0.1:9002"}
}
func (p *tsUDPDHTAdapter) DelOnline(string) bool {
	return p.fDelOK
}
