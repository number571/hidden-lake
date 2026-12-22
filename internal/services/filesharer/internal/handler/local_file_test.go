package handler

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/number571/go-peer/pkg/logger"
	std_logger "github.com/number571/hidden-lake/internal/utils/logger/std"
)

func TestHandleLocalFileAPI(t *testing.T) {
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

	handlerX := HandleLocalFileAPI(ctx, httpLogger, newTsHLKClient(0, true), "./testdata")
	if err := localFileRequestGetOK(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := localFileRequestPostOK(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := localFileRequestDeleteOK(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := localFileRequestDeleteOK(handlerX); err == nil {
		t.Fatal("success double delete file")
	}
	if err := localFileRequestInvalidMethod(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := localFileRequestFileNotFound(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := localFileRequestInvalidFileName(handlerX); err != nil {
		t.Fatal(err)
	}
}

func TestHandleLocalFileAPIExtended(t *testing.T) {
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

	tmpDir := t.TempDir()
	handler := HandleLocalFileAPI(ctx, httpLogger, newTsHLKClient(0, true), tmpDir)

	// 1. Загрузка (POST), чтение (GET), повторная загрузка (409 Conflict) и удаление (DELETE) в публичном хранилище (friend="")
	wPost := httptest.NewRecorder()
	reqPost := httptest.NewRequest(http.MethodPost, "/?name=public.txt", bytes.NewBufferString("public-data"))
	handler(wPost, reqPost)
	if wPost.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on public upload, got %d", wPost.Result().StatusCode)
	}

	wDup := httptest.NewRecorder()
	reqDup := httptest.NewRequest(http.MethodPost, "/?name=public.txt", bytes.NewBufferString("public-data"))
	handler(wDup, reqDup)
	if wDup.Result().StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 Conflict on duplicate upload, got %d", wDup.Result().StatusCode)
	}

	wGet := httptest.NewRecorder()
	reqGet := httptest.NewRequest(http.MethodGet, "/?name=public.txt", nil)
	handler(wGet, reqGet)
	if wGet.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on public get, got %d", wGet.Result().StatusCode)
	}
	gotBody, _ := io.ReadAll(wGet.Result().Body)
	if string(gotBody) != "public-data" {
		t.Fatalf("unexpected body: %q", string(gotBody))
	}

	// 2. Ошибка записи ответа в ResponseWriter (stream_reader)
	reqStreamErr := httptest.NewRequest(http.MethodGet, "/?name=public.txt", nil)
	handler(&errResponseWriter{}, reqStreamErr)

	wDel := httptest.NewRecorder()
	reqDel := httptest.NewRequest(http.MethodDelete, "/?name=public.txt", nil)
	handler(wDel, reqDel)
	if wDel.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on public delete, got %d", wDel.Result().StatusCode)
	}

	// 3. Ошибка чтения тела запроса при загрузке (copy_file)
	wReadErr := httptest.NewRecorder()
	reqReadErr := httptest.NewRequest(http.MethodPost, "/?name=broken.txt", &errReader{})
	handler(wReadErr, reqReadErr)
	if wReadErr.Result().StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 on body read error, got %d", wReadErr.Result().StatusCode)
	}

	// 4. Ошибка удаления непустой директории (delete_file)
	subDir := filepath.Join(tmpDir, "hls-filesharer.stg", "sharing", "public", "non_empty_dir")
	if err := os.MkdirAll(filepath.Join(subDir, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	wDelDir := httptest.NewRecorder()
	reqDelDir := httptest.NewRequest(http.MethodDelete, "/?name=non_empty_dir", nil)
	handler(wDelDir, reqDelDir)
	if wDelDir.Result().StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 when deleting non-empty dir, got %d", wDelDir.Result().StatusCode)
	}

	// 5. Ошибка os.MkdirAll, когда путь заблокирован обычным файлом (mkdir_all)
	blockingFile := filepath.Join(t.TempDir(), "not_a_dir")
	if err := os.WriteFile(blockingFile, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	handlerBlocked := HandleLocalFileAPI(ctx, httpLogger, newTsHLKClient(0, true), blockingFile)
	wMkdirErr := httptest.NewRecorder()
	reqMkdirErr := httptest.NewRequest(http.MethodPost, "/?name=file.txt", bytes.NewBufferString("data"))
	handlerBlocked(wMkdirErr, reqMkdirErr)
	if wMkdirErr.Result().StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 on mkdir_all error, got %d", wMkdirErr.Result().StatusCode)
	}

	// 6. Ошибка os.CreateTemp в read-only директории (create_temp_file)
	if runtime.GOOS != "windows" {
		roBase := t.TempDir()
		roPublicDir := filepath.Join(roBase, "hls-filesharer.stg", "sharing", "public")
		if err := os.MkdirAll(roPublicDir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(roPublicDir, 0500); err != nil { //nolint:gosec
			t.Fatal(err)
		}
		defer func() { _ = os.Chmod(roPublicDir, 0700) }() //nolint:gosec

		handlerRO := HandleLocalFileAPI(ctx, httpLogger, newTsHLKClient(0, true), roBase)
		wTempErr := httptest.NewRecorder()
		reqTempErr := httptest.NewRequest(http.MethodPost, "/?name=file.txt", bytes.NewBufferString("data"))
		handlerRO(wTempErr, reqTempErr)
		if wTempErr.Result().StatusCode != http.StatusInternalServerError {
			t.Fatalf("expected 500 on create_temp_file error in read-only dir, got %d", wTempErr.Result().StatusCode)
		}
	}

}

type errReader struct{}

func (e *errReader) Read(_ []byte) (int, error) {
	return 0, errors.New("forced read error") //nolint:err113
}

type errResponseWriter struct {
	header http.Header
}

func (w *errResponseWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}
	return w.header
}

func (w *errResponseWriter) Write(_ []byte) (int, error) {
	return 0, errors.New("forced write error") //nolint:err113
}

func (w *errResponseWriter) WriteHeader(_ int) {}

func localFileRequestGetOK(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&name=something.txt&pub", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") //nolint: err113
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if !bytes.Equal(body, []byte(`something111
222
333
`)) {
		return errors.New("error") //nolint: err113
	}

	return nil
}

func localFileRequestInvalidFileName(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?name=", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") //nolint: err113
	}

	return nil
}

func localFileRequestPostOK(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/?friend=abc&name=something111.txt", bytes.NewBuffer([]byte("571_175")))

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") //nolint: err113
	}

	return nil
}

func localFileRequestDeleteOK(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/?friend=abc&name=something111.txt", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") //nolint: err113
	}

	return nil
}

func localFileRequestFileNotFound(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&name=something111.txt", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusNotFound {
		return errors.New("bad status code") //nolint: err113
	}

	return nil
}

func localFileRequestInvalidMethod(handler http.HandlerFunc) error {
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
