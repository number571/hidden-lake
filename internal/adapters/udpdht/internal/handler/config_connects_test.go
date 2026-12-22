package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/hidden-lake/internal/adapters/udpdht/pkg/app/config"
	std_logger "github.com/number571/hidden-lake/internal/utils/logger/std"
)

func TestHandleConfigConnectsAPI(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	log := logger.NewLogger(
		logger.NewSettings(&logger.SSettings{}),
		func(_ logger.ILogArg) string { return "" },
	)

	handler := HandleConfigConnectsAPI(ctx, &tsConfigWrapper{}, log)
	if err := configConnectsRequestMethod(handler); err != nil {
		t.Fatal(err)
	}
	if err := configConnectsRequestGET(handler); err != nil {
		t.Fatal(err)
	}
	if err := configConnectsRequestURLParse(handler); err != nil {
		t.Fatal(err)
	}
	if err := configConnectsRequestURLScheme(handler); err != nil {
		t.Fatal(err)
	}
	if err := configConnectsRequestAddConnection(handler, http.StatusOK); err != nil {
		t.Fatal(err)
	}
	if err := configConnectsRequestDelConnection(handler, http.StatusOK); err != nil {
		t.Fatal(err)
	}

	handlerFail := HandleConfigConnectsAPI(ctx, &tsConfigWrapper{fWithFail: true}, log)
	if err := configConnectsRequestAddConnection(handlerFail, http.StatusInternalServerError); err != nil {
		t.Fatal(err)
	}
	if err := configConnectsRequestDelConnection(handlerFail, http.StatusInternalServerError); err != nil {
		t.Fatal(err)
	}
}

func configConnectsRequestMethod(handler http.HandlerFunc) error {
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

func configConnectsRequestGET(handler http.HandlerFunc) error {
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

func configConnectsRequestURLParse(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(":::invalid_url"))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusTeapot {
		return errors.New("bad status code") //nolint: err113
	}
	return nil
}

func configConnectsRequestURLScheme(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("http://abc"))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusAccepted {
		return errors.New("bad status code") //nolint: err113
	}
	return nil
}

func configConnectsRequestAddConnection(handler http.HandlerFunc, code int) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("udpdht://room_key_1"))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != code {
		return errors.New("bad status code") //nolint: err113
	}
	return nil
}

func configConnectsRequestDelConnection(handler http.HandlerFunc, code int) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/", strings.NewReader("udpdht://room_key_1"))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != code {
		return errors.New("bad status code") //nolint: err113
	}
	return nil
}

var (
	_ config.IWrapper        = &tsConfigWrapper{}
	_ config.IConfig         = &tsConfig{}
	_ config.IEditor         = &tsEditor{}
	_ config.IConfigSettings = &tsConfigSettings{}
	_ config.IAddress        = &tsAddress{}
)

type tsConfigWrapper struct {
	fWithFail bool
}

func (p *tsConfigWrapper) GetConfig() config.IConfig { return &tsConfig{} }
func (p *tsConfigWrapper) GetEditor() config.IEditor { return &tsEditor{p.fWithFail} }

type tsConfig struct{}

func (p *tsConfig) GetLogging() std_logger.ILogging     { return nil }
func (p *tsConfig) GetSettings() config.IConfigSettings { return &tsConfigSettings{} }
func (p *tsConfig) GetAddress() config.IAddress         { return &tsAddress{} }
func (p *tsConfig) GetEndpoints() []string              { return []string{"127.0.0.1:9571"} }
func (p *tsConfig) GetConnections() []string            { return []string{"room_key_0"} }
func (p *tsConfig) GetBootstrapAddrs() []string         { return []string{"127.0.0.1:6881"} }

type tsAddress struct{}

func (p *tsAddress) GetExternal() string { return "127.0.0.1:9501" }
func (p *tsAddress) GetInternal() string { return "127.0.0.1:9502" }

type tsEditor struct {
	fWithFail bool
}

func (p *tsEditor) UpdateConnections([]string) error {
	if p.fWithFail {
		return errors.New("some error") //nolint: err113
	}
	return nil
}

type tsConfigSettings struct{}

func (p *tsConfigSettings) GetWorkSizeBits() uint64           { return 10 }
func (p *tsConfigSettings) GetNetworkKey() string             { return "_" }
func (p *tsConfigSettings) GetMessageSizeBytes() uint64       { return 435 }
func (p *tsConfigSettings) GetDatabaseEnabled() bool          { return false }
func (p *tsConfigSettings) GetBootstrapAddrsEnabled() bool    { return true }
func (p *tsConfigSettings) GetRegisterPeriod() time.Duration  { return 15 * time.Minute }
func (p *tsConfigSettings) GetFinderPeriod() time.Duration    { return 5 * time.Minute }
func (p *tsConfigSettings) GetCleanerPeriod() time.Duration   { return time.Minute }
func (p *tsConfigSettings) GetKeepAlivePeriod() time.Duration { return 10 * time.Second }
