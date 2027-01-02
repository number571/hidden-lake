// nolint: err113
package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/number571/go-peer/pkg/encoding"
	testutils "github.com/number571/hidden-lake/test/utils"
)

type tsRequest tsResponse
type tsResponse struct {
	FMessage string `json:"message"`
}

type tsReadCloser struct {
	io.ReadCloser
}

func (p *tsReadCloser) Read(_ []byte) (n int, err error) { return 0, errors.New("some error") }
func (p *tsReadCloser) Close() error                     { return nil }

type tsResponseWriter struct {
	fWriteSuccess bool
}

func (p *tsResponseWriter) Header() http.Header { return make(http.Header) }
func (p *tsResponseWriter) Write(b []byte) (int, error) {
	if p.fWriteSuccess {
		return len(b), nil
	}
	return 0, errors.New("some error")
}
func (p *tsResponseWriter) WriteHeader(_ int) {}

const (
	tcMessage          = "hello, world!"
	tcMethodNotAllowed = "method not allowed"
)

func TestError(t *testing.T) {
	t.Parallel()

	str := "value"
	err := &SError{str}
	if err.Error() != errPrefix+str {
		t.Fatal("incorrect err.Error()")
	}
}

func TestResponseWithReader(t *testing.T) {
	t.Parallel()

	if err := ResponseWithReader(&tsResponseWriter{}, 200, bytes.NewBuffer([]byte{123})); err == nil {
		t.Fatal("success response with invalid response writer")
	}

	if err := ResponseWithReader(&tsResponseWriter{fWriteSuccess: true}, 200, bytes.NewBuffer([]byte{123})); err != nil {
		t.Fatal(err)
	}
}

func TestResponseAPI(t *testing.T) {
	t.Parallel()

	if err := Response(&tsResponseWriter{}, 200, []byte{123}); err == nil {
		t.Fatal("success response with invalid response writer")
	}
}

func TestLoadResponse(t *testing.T) {
	t.Parallel()

	if _, err := loadResponse(0, &tsReadCloser{}); err == nil {
		t.Fatal("success load response with invalid readCloser")
	}
}

func TestErrorsAPI(t *testing.T) {
	t.Parallel()

	addr := fmt.Sprintf("localhost:%d", testutils.TgAddrs[0])
	unknownURL := "http://" + addr + "/unknown"
	undefinedURL := "http://127.0.0.1:9999"

	client := &http.Client{
		Timeout: time.Minute / 4,
	}

	ctx := context.Background()

	srv := testRunServer(addr)
	defer func() { _ = srv.Close() }()

	if _, _, err := Request(context.Background(), client, http.MethodGet, addr, nil, nil); err == nil {
		t.Fatal("success request on incorrect url address")
	}

	if _, _, err := Request(context.Background(), client, http.MethodGet, unknownURL, nil, nil); err == nil {
		t.Fatal("success request on unknown url address")
	}

	if _, _, err := Request(ctx, client, http.MethodGet, "\n\t\a", nil, nil); err == nil {
		t.Fatal("success request on invalid url")
	}

	sbX := &strings.Builder{}
	if _, err := RequestWithWriter(sbX, ctx, client, http.MethodGet, "\n\t\a", nil, nil); err == nil {
		t.Fatal("success request on invalid url")
	}

	if _, _, err := RequestWithReader(ctx, client, http.MethodPost, "\n\t\a", nil, bytes.NewReader([]byte{})); err == nil {
		t.Fatal("success request on invalid url")
	}

	if _, _, err := Request(ctx, client, http.MethodGet, undefinedURL, nil, nil); err == nil {
		t.Fatal("success request on undefined url")
	}

	sbY := &strings.Builder{}
	if _, err := RequestWithWriter(sbY, ctx, client, http.MethodGet, undefinedURL, nil, nil); err == nil {
		t.Fatal("success request on undefined url")
	}

	if _, _, err := RequestWithReader(ctx, client, http.MethodPost, undefinedURL, nil, bytes.NewReader([]byte{})); err == nil {
		t.Fatal("success request on undefined url")
	}
}

type testFailedWriter struct{}

func (b *testFailedWriter) Write(_ []byte) (int, error) {
	return 0, errors.New("write error")
}

func TestRequestResponseAPI(t *testing.T) {
	t.Parallel()

	addr := fmt.Sprintf("localhost:%d", testutils.TgAddrs[1])
	testURL := "http://" + addr + "/test"

	client := &http.Client{
		Timeout: time.Minute / 4,
	}

	srv := testRunServer(addr)
	defer func() { _ = srv.Close() }()

	ctx := context.Background()

	if _, _, err := Request(ctx, client, http.MethodPatch, testURL, nil, nil); err == nil {
		t.Fatal("PATCH: success request on method not allowed")
	}

	if _, _, err := RequestWithReader(ctx, client, http.MethodPatch, testURL, nil, bytes.NewReader([]byte{})); err == nil {
		t.Fatal("PATCH: success request on method not allowed")
	}

	tw := &testFailedWriter{}
	if _, err := RequestWithWriter(tw, ctx, client, http.MethodGet, testURL, nil, nil); err == nil {
		t.Fatal("success request with failed writer")
	}

	_, respGET, err := Request(ctx, client, http.MethodGet, testURL, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	x := new(tsResponse)
	if err := encoding.DeserializeJSON(respGET, x); err != nil {
		t.Fatal(err)
	}

	if x.FMessage != tcMessage {
		t.Fatal("GET: got message is invalid")
	}

	// bytes
	_, respPOST1, err := Request(ctx, client, http.MethodPost, testURL, nil, []byte(tcMessage))
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(respPOST1, bytes.Join([][]byte{[]byte("echo"), []byte(tcMessage)}, []byte{1})) {
		t.Fatal("POST1: got message is invalid")
	}

	// with reader (bytes)
	_, respPOST2, err := RequestWithReader(ctx, client, http.MethodPost, testURL, nil, bytes.NewReader([]byte(tcMessage)))
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(respPOST2, bytes.Join([][]byte{[]byte("echo"), []byte(tcMessage)}, []byte{1})) {
		t.Fatal("POST2: got message is invalid")
	}

	// with writer (bytes)
	sb1 := &strings.Builder{}
	if _, err := RequestWithWriter(sb1, ctx, client, http.MethodPost, testURL, nil, []byte(tcMessage)); err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal([]byte(sb1.String()), bytes.Join([][]byte{[]byte("echo"), []byte(tcMessage)}, []byte{1})) {
		t.Fatal("POST2: got message is invalid")
	}

	// string
	_, respPOST3, err := Request(ctx, client, http.MethodPost, testURL, nil, tcMessage)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(respPOST3, bytes.Join([][]byte{[]byte("echo"), []byte(tcMessage)}, []byte{1})) {
		t.Fatal("POST2: got message is invalid")
	}

	// with writer (bytes)
	sb2 := &strings.Builder{}
	if _, err := RequestWithWriter(sb2, ctx, client, http.MethodPost, testURL, nil, tcMessage); err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal([]byte(sb2.String()), bytes.Join([][]byte{[]byte("echo"), []byte(tcMessage)}, []byte{1})) {
		t.Fatal("POST2: got message is invalid")
	}

	// struct
	_, respPOST4, err := Request(ctx, client, http.MethodPost, testURL, nil, tsRequest{FMessage: tcMessage})
	if err != nil {
		t.Fatal(err)
	}

	msg := fmt.Sprintf(`{"message":"%s"}`, tcMessage)
	if !bytes.Equal(respPOST4, bytes.Join([][]byte{[]byte("echo"), []byte(msg)}, []byte{1})) {
		t.Fatal("POST3: got message is invalid")
	}

	// with writer (struct)
	sb3 := &strings.Builder{}
	if _, err := RequestWithWriter(sb3, ctx, client, http.MethodPost, testURL, nil, tsRequest{FMessage: tcMessage}); err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal([]byte(sb3.String()), bytes.Join([][]byte{[]byte("echo"), []byte(msg)}, []byte{1})) {
		t.Fatal("POST3: got message is invalid")
	}
}

func testRunServer(addr string) *http.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodPost {
			_ = Response(w, http.StatusMethodNotAllowed, tcMethodNotAllowed)
			return
		}

		if r.Method == http.MethodGet {
			_ = Response(w, http.StatusOK, tsResponse{FMessage: tcMessage})
			return
		}

		data, err := io.ReadAll(r.Body)
		if err != nil {
			panic(err)
		}

		_ = Response(w, http.StatusOK, bytes.Join([][]byte{[]byte("echo"), data}, []byte{1}))
	})

	srv := &http.Server{
		Addr:        addr,
		Handler:     http.TimeoutHandler(mux, time.Minute/2, "timeout"),
		ReadTimeout: time.Second,
	}

	go func() { _ = srv.ListenAndServe() }()
	time.Sleep(200 * time.Millisecond)
	return srv
}
