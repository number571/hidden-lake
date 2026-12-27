package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/hidden-lake/internal/services/filesharer/internal/handler/process"
	std_logger "github.com/number571/hidden-lake/internal/utils/logger/std"
	"github.com/number571/hidden-lake/pkg/api/services/filesharer/client/dto"
)

func TestHandleRemoteFileAPI(t *testing.T) {
	t.Parallel()

	deleteTestFiles := func() {
		_ = os.Remove("./testdata/hls-filesharer.stg/private/cb00753f45a35e8bb5a03d699ac65007272c32ab0eded1631a8b605a43ff5bed8086072ba1e7cc2358baeca134c825a7/example.txt.pfalse")
		_ = os.Remove("./testdata/hls-filesharer.stg/private/cb00753f45a35e8bb5a03d699ac65007272c32ab0eded1631a8b605a43ff5bed8086072ba1e7cc2358baeca134c825a7/~example.txt.pfalse")
	}

	deleteTestFiles()
	defer deleteTestFiles()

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

	processMap := process.NewDownloadProcessesManager()

	handlerX := HandleRemoteFileAPI(ctx, &tsConfig{}, httpLogger, newTsHLKClient(0, true), processMap, "./testdata")
	if err := remoteFileRequestOK(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := remoteFileRequestFileNameIsInvalid(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := remoteFileRequestFailed(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := remoteFileRequestInvalidMethod(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := remoteFileRequestInvalidFileName(handlerX); err != nil {
		t.Fatal(err)
	}
	if err := remoteFileRequestInvalidPublic(handlerX); err != nil {
		t.Fatal(err)
	}

	handlerY := HandleRemoteFileAPI(ctx, &tsConfig{}, httpLogger, newTsHLKClient(1, true), processMap, "./testdata")
	if err := remoteFileRequestOK(handlerY); err == nil {
		t.Fatal("success request with invalid fetch")
	}

	handlerZ := HandleRemoteFileAPI(ctx, &tsConfig{}, httpLogger, newTsHLKClient(-1, true), processMap, "./testdata")
	if err := remoteFileRequestOK(handlerZ); err == nil {
		t.Fatal("success request with invalid status code")
	}

	handlerA := HandleRemoteFileAPI(ctx, &tsConfig{}, httpLogger, newTsHLKClient(-2, true), processMap, "./testdata")
	if err := remoteFileRequestOK(handlerA); err == nil {
		t.Fatal("success request with invalid response body")
	}

	handlerB := HandleRemoteFileAPI(ctx, &tsConfig{}, httpLogger, newTsHLKClient(-3, true), processMap, "./testdata")
	if err := remoteFileRequestOK(handlerB); err == nil {
		t.Fatal("success request with invalid file name")
	}

	handlerC := HandleRemoteFileAPI(ctx, &tsConfig{}, httpLogger, newTsHLKClient(0, false), processMap, "./testdata")
	if err := remoteFileRequestOK(handlerC); err == nil {
		t.Fatal("success request with build stream error")
	}

	tmpFile := "./testdata/hls-filesharer.stg/private/cb00753f45a35e8bb5a03d699ac65007272c32ab0eded1631a8b605a43ff5bed8086072ba1e7cc2358baeca134c825a7/something.txt.pfalse"
	if err := os.WriteFile(tmpFile, []byte("aaaBBBccc"), 0600); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Remove(tmpFile) }()

	tmpFileInfo := "./testdata/hls-filesharer.stg/private/cb00753f45a35e8bb5a03d699ac65007272c32ab0eded1631a8b605a43ff5bed8086072ba1e7cc2358baeca134c825a7/~something.txt.pfalse"
	if err := os.WriteFile(tmpFileInfo, []byte("_info_"), 0600); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Remove(tmpFileInfo) }()

	if err := remoteFileRequestDeleteOK(handlerA); err != nil {
		t.Fatal(err)
	}
	if err := remoteFileRequestDeleteNotFoundFile(handlerA); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(tmpFile); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("file is exist after remove")
	}
}

func remoteFileRequestOK(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&name=example.txt&pub", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") //nolint: err113
	}

	return nil
}

func remoteFileRequestFileNameIsInvalid(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&name=/abc/ccc/example.txt&pub", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") //nolint: err113
	}

	return nil
}

func remoteFileRequestFailed(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&name=example.txt&pub=false", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusInternalServerError {
		return errors.New("bad status code") //nolint: err113
	}

	return nil
}

func remoteFileRequestDeleteOK(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/?friend=abc&name=something.txt", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") //nolint: err113
	}

	return nil
}

func remoteFileRequestDeleteNotFoundFile(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/?friend=abc&name=111222333_not_exist.txt", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusNotFound {
		return errors.New("bad status code") //nolint: err113
	}

	return nil
}

func remoteFileRequestInvalidPublic(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/?friend=abc&name=example.txt&pub=7492", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusBadRequest {
		return errors.New("bad status code") //nolint: err113
	}

	return nil
}

func remoteFileRequestInvalidMethod(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusMethodNotAllowed {
		return errors.New("bad status code") //nolint: err113
	}

	return nil
}

func remoteFileRequestInvalidFileName(handler http.HandlerFunc) error {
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

func TestHandleRemoteFileAPIExtra(t *testing.T) {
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

	// 1. InProcess (202 Accepted), если скачивание уже заблокировано в processMap
	processMap := process.NewDownloadProcessesManager()
	dpKey := dto.NewDownloadProcessKey("abc", "example.txt", false)
	if !processMap.TryLock(dpKey, func() {}) {
		t.Fatal("failed lock")
	}

	handlerLocked := HandleRemoteFileAPI(ctx, &tsConfig{}, httpLogger, newTsHLKClient(0, true), processMap, t.TempDir())
	wProc := httptest.NewRecorder()
	reqProc := httptest.NewRequest(http.MethodGet, "/?friend=abc&name=example.txt", nil)
	handlerLocked(wProc, reqProc)
	if wProc.Result().StatusCode != http.StatusAccepted {
		t.Fatalf("expected 202 Accepted when in process, got %d", wProc.Result().StatusCode)
	}
	processMap.Unlock(dpKey)

	// 2. Перезапись устаревшего file_info (reset_changed_file_info) и ошибка чтения file_info (read_file_info_file)
	tmpDir := t.TempDir()
	handlerStream := HandleRemoteFileAPI(ctx, &tsConfig{}, httpLogger, newTsHLKClient(3, true), processMap, tmpDir)

	// Сначала создаём неактуальный ~example111.txt.pfalse
	stgPrivate := filepath.Join(tmpDir, "hls-filesharer.stg", "private", "cb00753f45a35e8bb5a03d699ac65007272c32ab0eded1631a8b605a43ff5bed8086072ba1e7cc2358baeca134c825a7")
	if err := os.MkdirAll(stgPrivate, 0700); err != nil {
		t.Fatal(err)
	}
	infoPath := filepath.Join(stgPrivate, "~example111.txt.pfalse")
	if err := os.WriteFile(infoPath, []byte(`{"n":"example111.txt","s":1,"h":"0000000000000000000000000000000000000000"}`), 0600); err != nil {
		t.Fatal(err)
	}

	wReset := httptest.NewRecorder()
	reqReset := httptest.NewRequest(http.MethodGet, "/?friend=abc&name=example111.txt", nil)
	handlerStream(wReset, reqReset)
	if wReset.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK after reset changed file info, got %d", wReset.Result().StatusCode)
	}

	// Заменяем ~changed.txt.pfalse на директорию -> ошибка read_file_info_file (500)
	badInfoPath := filepath.Join(stgPrivate, "~example111.txt.ptrue")
	if err := os.MkdirAll(badInfoPath, 0700); err != nil {
		t.Fatal(err)
	}
	wReadInfoErr := httptest.NewRecorder()
	reqReadInfoErr := httptest.NewRequest(http.MethodGet, "/?friend=abc&name=example111.txt&pub=true", nil)
	handlerStream(wReadInfoErr, reqReadInfoErr)
	if wReadInfoErr.Result().StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 on read_file_info_file error, got %d", wReadInfoErr.Result().StatusCode)
	}

	// 3. Ошибка DELETE для непустой директории (delete_file_info / delete_file)
	nonEmptyInfoDir := filepath.Join(stgPrivate, "~dir_info.txt.pfalse")
	if err := os.MkdirAll(filepath.Join(nonEmptyInfoDir, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	wDelInfoErr := httptest.NewRecorder()
	reqDelInfoErr := httptest.NewRequest(http.MethodDelete, "/?friend=abc&name=dir_info.txt", nil)
	handlerStream(wDelInfoErr, reqDelInfoErr)
	if wDelInfoErr.Result().StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 on delete_file_info error, got %d", wDelInfoErr.Result().StatusCode)
	}

	nonEmptyFileDir := filepath.Join(stgPrivate, "dir_file.txt.pfalse")
	if err := os.MkdirAll(filepath.Join(nonEmptyFileDir, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	wDelFileErr := httptest.NewRecorder()
	reqDelFileErr := httptest.NewRequest(http.MethodDelete, "/?friend=abc&name=dir_file.txt", nil)
	handlerStream(wDelFileErr, reqDelFileErr)
	if wDelFileErr.Result().StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 on delete_file error, got %d", wDelFileErr.Result().StatusCode)
	}

	// 4. Ошибка mkdir_all (путь заблокирован обычным файлом)
	blockingFile := filepath.Join(t.TempDir(), "blocked")
	if err := os.WriteFile(blockingFile, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	handlerBlocked := HandleRemoteFileAPI(ctx, &tsConfig{}, httpLogger, newTsHLKClient(0, true), processMap, blockingFile)
	wMkdir := httptest.NewRecorder()
	reqMkdir := httptest.NewRequest(http.MethodGet, "/?friend=abc&name=example.txt", nil)
	handlerBlocked(wMkdir, reqMkdir)
	if wMkdir.Result().StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 on mkdir_all error, got %d", wMkdir.Result().StatusCode)
	}
}
