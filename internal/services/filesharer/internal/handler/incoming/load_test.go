package incoming

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/number571/go-peer/pkg/crypto/asymmetric"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer2"
	"github.com/number571/go-peer/pkg/logger"
	hlk_settings "github.com/number571/hidden-lake/internal/kernel/pkg/settings"
	"github.com/number571/hidden-lake/internal/services/filesharer/pkg/app/config"
	std_logger "github.com/number571/hidden-lake/internal/utils/logger/std"
	hlk_client "github.com/number571/hidden-lake/pkg/api/kernel/client"
	"github.com/number571/hidden-lake/pkg/api/kernel/client/scheme"
	hls_config "github.com/number571/hidden-lake/pkg/api/kernel/config"
	"github.com/number571/hidden-lake/pkg/network/request"
	"github.com/number571/hidden-lake/pkg/network/response"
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

	ctx := context.Background()

	handler := HandleIncomingLoadHTTP(ctx, httpLogger, "./testdata", newTsHLSClient(true))
	if err := incomingLoadRequestOK(handler); err != nil {
		t.Fatal(err)
	}
	if err := incomingLoadRequestFileNotFound(handler); err != nil {
		t.Fatal(err)
	}
	if err := incomingLoadRequestMethod(handler); err == nil {
		t.Fatal("request success with invalid method")
	}
	if err := incomingLoadRequestChunk(handler); err == nil {
		t.Fatal("request success with invalid chunk")
	}
	if err := incomingLoadRequestName(handler); err == nil {
		t.Fatal("request success with invalid name")
	}
	if err := incomingLoadRequestFile(handler); err == nil {
		t.Fatal("request success with invalid file")
	}
	if err := incomingLoadRequestSize(handler); err == nil {
		t.Fatal("request success with invalid size")
	}
	if err := incomingLoadRequestNotFound(handler); err == nil {
		t.Fatal("request success with not found file")
	}
	if err := incomingLoadRequestBigChunk(handler); err != nil {
		t.Fatal(err)
	}

	handlerx := HandleIncomingLoadHTTP(ctx, httpLogger, "./testdata", newTsHLSClient(false))
	if err := incomingLoadRequestOK(handlerx); err == nil {
		t.Fatal("success request with failed get message size")
	}

	if err := incomingLoadRequestInvalidPublic(handler); err != nil {
		t.Fatal(err)
	}
	if err := incomingLoadRequestInvalidFileName(handler); err != nil {
		t.Fatal(err)
	}
	if err := incomingLoadRequestGetSharingStorage(handler); err != nil {
		t.Fatal(err)
	}
}

func incomingLoadRequestGetSharingStorage(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?name=file.txt&chunk=0", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadGateway {
		return errors.New("bad status code") //nolint: err113
	}

	if _, err := io.ReadAll(res.Body); err != nil {
		return err
	}

	return nil
}

func incomingLoadRequestInvalidPublic(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/load?name=file.txt&chunk=0&pub=qwerty", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") //nolint: err113
	}

	if _, err := io.ReadAll(res.Body); err != nil {
		return err
	}

	return nil
}

func incomingLoadRequestInvalidFileName(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?name=", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") //nolint: err113
	}

	if _, err := io.ReadAll(res.Body); err != nil {
		return err
	}

	return nil
}

func incomingLoadRequestBigChunk(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/load?name=file.txt&chunk=10000&pub=true", nil)
	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusLengthRequired {
		return errors.New("bad status code") //nolint: err113
	}

	return nil
}

func incomingLoadRequestNotFound(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/load?name=not_found.txt&chunk=0", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") //nolint: err113
	}

	if _, err := io.ReadAll(res.Body); err != nil {
		return err
	}

	return nil
}

func incomingLoadRequestOK(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/load?name=file.txt&chunk=0&pub=true", nil)
	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") //nolint: err113
	}

	if _, err := io.ReadAll(res.Body); err != nil {
		return err
	}

	return nil
}

func incomingLoadRequestFileNotFound(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/load?name=file_not_found.txt&chunk=0", nil)
	req.Header.Set(hlk_settings.CHeaderFriendName, "abc")

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusNotFound {
		return errors.New("bad status code") //nolint: err113
	}

	if _, err := io.ReadAll(res.Body); err != nil {
		return err
	}

	return nil
}

func incomingLoadRequestSize(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/load?file=file.txt&chunk=1024", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") //nolint: err113
	}

	return nil
}

func incomingLoadRequestFile(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/load?file=notfound.txt&chunk=0", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") //nolint: err113
	}

	return nil
}

func incomingLoadRequestName(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/load?chunk=0", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") //nolint: err113
	}

	return nil
}

func incomingLoadRequestChunk(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/load?name=file.txt", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") //nolint: err113
	}

	return nil
}

func incomingLoadRequestMethod(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/load", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") //nolint: err113
	}

	return nil
}

var (
	_ hlk_client.IClient = &tsHLSClient{}
)

type tsHLSClient struct {
	fSettingsOK bool
}

func newTsHLSClient(pSettingsOK bool) *tsHLSClient {
	return &tsHLSClient{
		fSettingsOK: pSettingsOK,
	}
}

func (p *tsHLSClient) GetIndex(context.Context) error { return nil }
func (p *tsHLSClient) GetSettings(context.Context) (hls_config.IConfigSettings, error) {
	if !p.fSettingsOK {
		return nil, errors.New("some error") //nolint: err113
	}
	return &hls_config.SConfigSettings{
		FPayloadSizeBytes: 1024,
	}, nil
}

func (p *tsHLSClient) GetOnlines(context.Context) ([]string, error) {
	return []string{"tcp://aaa"}, nil
}
func (p *tsHLSClient) DelOnline(context.Context, string) error { return nil }

func (p *tsHLSClient) GetFriends(context.Context, scheme.ISchemeType) (map[string]layer2.IParticipantKey, error) {
	return map[string]layer2.IParticipantKey{
		"abc": asymmetric.NewPrivKey().GetPubKey(),
	}, nil
}

func (p *tsHLSClient) AddFriend(context.Context, string, layer2.IParticipantKey) error { return nil }
func (p *tsHLSClient) DelFriend(context.Context, string) error                         { return nil }

func (p *tsHLSClient) GetConnections(context.Context) ([]string, error) {
	return []string{"tcp://aaa"}, nil
}
func (p *tsHLSClient) AddConnection(context.Context, string) error { return nil }
func (p *tsHLSClient) DelConnection(context.Context, string) error { return nil }

func (p *tsHLSClient) SendRequest(context.Context, string, request.IRequest) error {
	return nil
}

func (p *tsHLSClient) FetchRequest(context.Context, string, request.IRequest) (response.IResponse, error) {
	resp := response.NewResponseBuilder().WithCode(200).WithBody([]byte(`["file.txt"]`))
	return resp.Build(), nil
}

func TestIncomingHandlersExtraCoverage(t *testing.T) {
	t.Parallel()

	logging, err := std_logger.LoadLogging([]string{})
	if err != nil {
		t.Fatal(err)
	}
	httpLogger := std_logger.NewStdLogger(logging, func(_ logger.ILogArg) string { return "" })
	ctx := context.Background()

	tmpDir := t.TempDir()
	publicDir := filepath.Join(tmpDir, "hls-filesharer.stg", "sharing", "public")
	if err := os.MkdirAll(publicDir, 0700); err != nil {
		t.Fatal(err)
	}

	// 1. Многочанковый файл (FPayloadSizeBytes в tsHLSClient = 1024; создаём файл на 1500 байт -> 2 чанка)
	multiChunkData := make([]byte, 1500)
	for i := range multiChunkData {
		multiChunkData[i] = byte(i % 256)
	}
	multiFilePath := filepath.Join(publicDir, "multichunk.bin")
	if err := os.WriteFile(multiFilePath, multiChunkData, 0600); err != nil {
		t.Fatal(err)
	}

	loadHandler := HandleIncomingLoadHTTP(ctx, httpLogger, tmpDir, newTsHLSClient(true))

	// Чтение 0-го (полного) чанка
	w0 := httptest.NewRecorder()
	req0 := httptest.NewRequest(http.MethodGet, "/load?name=multichunk.bin&chunk=0&pub=true", nil)
	req0.Header.Set(hlk_settings.CHeaderFriendName, "abc")
	loadHandler(w0, req0)
	if w0.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on full chunk 0, got %d", w0.Result().StatusCode)
	}

	// Чтение 1-го (последнего, неполного) чанка
	w1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodGet, "/load?name=multichunk.bin&chunk=1&pub=true", nil)
	req1.Header.Set(hlk_settings.CHeaderFriendName, "abc")
	loadHandler(w1, req1)
	if w1.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on last chunk 1, got %d", w1.Result().StatusCode)
	}

	// 2. Ошибки доступа к файлам и директориям (500 Internal Server Error) в load.go, info.go и list.go
	if runtime.GOOS != "windows" && os.Geteuid() != 0 { //nolint:nestif
		noPermFile := filepath.Join(publicDir, "noperm.txt")
		if err := os.WriteFile(noPermFile, []byte("secret"), 0000); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.Chmod(noPermFile, 0600) }()

		// incoming/load.go -> open_file (500)
		wLoadErr := httptest.NewRecorder()
		reqLoadErr := httptest.NewRequest(http.MethodGet, "/load?name=noperm.txt&chunk=0&pub=true", nil)
		reqLoadErr.Header.Set(hlk_settings.CHeaderFriendName, "abc")
		loadHandler(wLoadErr, reqLoadErr)
		if wLoadErr.Result().StatusCode != http.StatusInternalServerError {
			t.Fatalf("expected 500 on unreadable file in load, got %d", wLoadErr.Result().StatusCode)
		}

		// incoming/info.go -> get_file_info (500)
		infoHandler := HandleIncomingInfoHTTP(ctx, httpLogger, tmpDir, newTsHLSClient(true))
		wInfoErr := httptest.NewRecorder()
		reqInfoErr := httptest.NewRequest(http.MethodGet, "/info?name=noperm.txt&pub=true", nil)
		reqInfoErr.Header.Set(hlk_settings.CHeaderFriendName, "abc")
		infoHandler(wInfoErr, reqInfoErr)
		if wInfoErr.Result().StatusCode != http.StatusInternalServerError {
			t.Fatalf("expected 500 on unreadable file in info, got %d", wInfoErr.Result().StatusCode)
		}

		// incoming/list.go -> open storage (500)
		noPermDirBase := t.TempDir()
		noPermPublicDir := filepath.Join(noPermDirBase, "hls-filesharer.stg", "sharing", "public")
		if err := os.MkdirAll(noPermPublicDir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(noPermPublicDir, 0000); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.Chmod(noPermPublicDir, 0700) }() //nolint:gosec

		listHandler := HandleIncomingListHTTP(
			ctx,
			httpLogger,
			&config.SConfig{FSettings: &config.SConfigSettings{FPageOffset: 10}},
			noPermDirBase,
			newTsHLSClient(true),
		)
		wListErr := httptest.NewRecorder()
		reqListErr := httptest.NewRequest(http.MethodGet, "/list?page=0&pub=true", nil)
		reqListErr.Header.Set(hlk_settings.CHeaderFriendName, "abc")
		listHandler(wListErr, reqListErr)
		if wListErr.Result().StatusCode != http.StatusInternalServerError {
			t.Fatalf("expected 500 on unreadable dir in list, got %d", wListErr.Result().StatusCode)
		}
	}
}
