package handler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/hidden-lake/pkg/api/adapters/http/client"

	"github.com/number571/hidden-lake/pkg/network/adapters"
	testutils "github.com/number571/hidden-lake/test/utils"
)

// const (
// 	tcPathConfigTemplate = "config_test_%d.yml"
// )

func TestErrorsAPI(t *testing.T) {
	t.Parallel()

	client := client.NewClient(
		fmt.Sprintf("localhost:%d", testutils.TcUnknownHost),
		"",
		&http.Client{Timeout: time.Second},
		adapters.NewSettings(&adapters.SSettings{}),
	)

	if err := client.AddConnection(context.Background(), ""); err == nil {
		t.Fatal("success add connection with unknown host")
	}

	if err := client.DelConnection(context.Background(), ""); err == nil {
		t.Fatal("success del connection with unknown host")
	}

	if err := client.GetIndex(context.Background(), ""); err == nil {
		t.Fatal("success get index with unknown host")
	}

	if _, err := client.GetSettings(context.Background()); err == nil {
		t.Fatal("success get index with unknown host")
	}

	if _, err := client.GetConnections(context.Background()); err == nil {
		t.Fatal("success get connections with unknown host")
	}

	if _, err := client.GetOnlines(context.Background()); err == nil {
		t.Fatal("success get onlines with unknown host")
	}

	if err := client.DelOnline(context.Background(), "test"); err == nil {
		t.Fatal("success del online key with unknown host")
	}
}

func TestHandleIndexAPI2(t *testing.T) {
	t.Parallel()

	log := logger.NewLogger(
		logger.NewSettings(&logger.SSettings{}),
		func(_ logger.ILogArg) string { return "" },
	)

	handler := HandleIndexAPI(log)
	if err := indexAPIRequestOK(handler); err != nil {
		t.Fatal(err)
	}
}

func indexAPIRequestOK(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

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
