package http

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/go-peer/pkg/storage/cache"
	testutils_gopeer "github.com/number571/go-peer/test/utils"
	"github.com/number571/hidden-lake/pkg/network/adapters"
	testutils "github.com/number571/hidden-lake/test/utils"

	"github.com/number571/hidden-lake/internal/adapters/http/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/api"
	"github.com/number571/hidden-lake/pkg/api/adapters/http/client"
)

func TestError(t *testing.T) {
	t.Parallel()

	str := "value"
	err := &SError{str}
	if err.Error() != errPrefix+str {
		t.Fatal("incorrect err.Error()")
	}
}

func TestHTTPAdapter(t *testing.T) { //nolint: gocyclo, maintidx
	t.Parallel()

	adapterSettings := adapters.NewSettings(&adapters.SSettings{FMessageSizeBytes: 8192})

	adapter1 := NewHTTPAdapter(
		NewSettings(&SSettings{
			FAdapterSettings: adapterSettings,
			FServeSettings: &SServeSettings{
				FAddress: fmt.Sprintf("localhost:%d", testutils.TgAddrs[18]),
			},
		}),
		cache.NewLRUCache(1024),
		func() []string { return nil },
	)

	adapter2Connects := []string{fmt.Sprintf("localhost:%d", testutils.TgAddrs[18])}
	adapter2 := NewHTTPAdapter(
		NewSettings(&SSettings{
			FAdapterSettings: adapterSettings,
			FServeSettings:   &SServeSettings{},
		}),
		cache.NewLRUCache(1024),
		func() []string { return adapter2Connects },
	)

	onlines := adapter2.GetOnlines()
	if len(onlines) != 1 || onlines[0] != adapter2Connects[0] {
		t.Fatal("adapter: get onlines")
	}

	adapter1.WithHandlers(map[string]http.HandlerFunc{
		settings.CHandleIndexPath: func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, "hidden-lake-adapter=http")
		},
		settings.CHandleConfigSettingsPath: func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, `{"message_size_bytes":8192}`)
		},
		settings.CHandleConfigConnectsPath: func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, `["http://abc_1"]`)
		},
		settings.CHandleNetworkOnlinePath: func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, `["http://abc_2"]`)
		},
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() { _ = adapter2.Run(ctx) }()
	go func() { _ = adapter1.Run(ctx) }()

	client := client.NewClient(
		fmt.Sprintf("localhost:%d", testutils.TgAddrs[18]),
		"",
		&http.Client{Timeout: 5 * time.Second},
		adapterSettings,
	)

	err1 := testutils_gopeer.TryN(
		50,
		10*time.Millisecond,
		func() error {
			err := client.GetIndex(ctx, settings.CAppAdapterName)
			if err != nil {
				return err
			}
			return nil
		},
	)
	if err1 != nil {
		t.Fatal(err1)
	}

	if _, err := client.GetSettings(ctx); err != nil {
		t.Fatal(err)
	}

	conns, err := client.GetConnections(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(conns) != 1 || conns[0] != "http://abc_1" {
		t.Fatal("invalid connections")
	}

	onlines, err = client.GetOnlines(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(onlines) != 1 || onlines[0] != "http://abc_2" {
		t.Fatal("invalid onlines")
	}

	if err := client.AddConnection(ctx, "http://new"); err != nil {
		t.Fatal(err)
	}
	if err := client.DelConnection(ctx, "http://new"); err != nil {
		t.Fatal(err)
	}
	if err := client.DelOnline(ctx, "http://new"); err != nil {
		t.Fatal(err)
	}

	msgBytes := []byte("hello, world!")
	msgBytes = append(msgBytes, random.NewRandom().GetBytes(uint64(8192-layer1.CMessageHeadSize-len(msgBytes)))...) //nolint:gosec
	netMsg := layer1.NewMessage(
		layer1.NewConstructSettings(&layer1.SConstructSettings{
			ISettings: layer1.NewSettings(&layer1.SSettings{}),
		}),
		msgBytes,
	)

	errCh := make(chan error, 1)
	go func() {
		time.Sleep(time.Second)
		if err := client.ProduceMessage(ctx, netMsg); err != nil {
			errCh <- err
			return
		}
		// retry produce
		if err := client.ProduceMessage(ctx, netMsg); err != nil {
			errCh <- err
			return
		}
		msg1, err := adapter2.Consume(ctx)
		if err != nil {
			errCh <- err
			return
		}
		msg2, err := adapter1.Consume(ctx)
		if err != nil {
			errCh <- err
			return
		}
		if !bytes.Equal(msg1.GetHash(), msg2.GetHash()) {
			errCh <- errors.New("invalid hash (1)") //nolint: err113
			return
		}
		if !bytes.Equal(msg1.GetHash(), netMsg.GetHash()) {
			errCh <- errors.New("invalid hash (2)") //nolint: err113
			return
		}
		errCh <- nil
	}()

	msg, err := client.ConsumeMessage(ctx, "123")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(msg.GetHash(), netMsg.GetHash()) {
		t.Fatal("invalid hash")
	}
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}

	_, _, err = api.Request(
		context.Background(),
		&http.Client{Timeout: time.Second},
		http.MethodPost,
		fmt.Sprintf("http://localhost:%d%s", testutils.TgAddrs[18], settings.CHandleAdapterConsumePath),
		nil,
		nil,
	)
	if err == nil {
		t.Fatal("success request with invalid method")
	}

	sCtx1, cancel1 := context.WithTimeout(ctx, time.Second)
	defer cancel1()

	req1, err := http.NewRequestWithContext(
		sCtx1,
		http.MethodGet,
		fmt.Sprintf("http://localhost:%d%s", testutils.TgAddrs[18], settings.CHandleAdapterProducePath),
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	rsp1, err := http.DefaultClient.Do(req1)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rsp1.Body.Close() }()

	if rsp1.StatusCode != http.StatusMethodNotAllowed {
		t.Fatal("got another status code (1)")
	}

	sCtx2, cancel2 := context.WithTimeout(ctx, time.Second)
	defer cancel2()

	req2, err := http.NewRequestWithContext(
		sCtx2,
		http.MethodPost,
		fmt.Sprintf("http://localhost:%d%s", testutils.TgAddrs[18], settings.CHandleAdapterProducePath),
		bytes.NewBufferString(encoding.HexEncode([]byte{1})),
	)
	if err != nil {
		t.Fatal(err)
	}

	rsp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rsp2.Body.Close() }()

	if rsp2.StatusCode != http.StatusTeapot {
		t.Fatal("got another status code (2)")
	}

	sCtx3, cancel3 := context.WithTimeout(ctx, time.Second)
	defer cancel3()

	size := adapterSettings.GetMessageSizeBytes()
	req3, err := http.NewRequestWithContext(
		sCtx3,
		http.MethodPost,
		fmt.Sprintf("http://localhost:%d%s", testutils.TgAddrs[18], settings.CHandleAdapterProducePath),
		bytes.NewBufferString(encoding.HexEncode(random.NewRandom().GetBytes(size))),
	)
	if err != nil {
		t.Fatal(err)
	}

	rsp3, err := http.DefaultClient.Do(req3)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rsp3.Body.Close() }()

	if rsp3.StatusCode != http.StatusBadRequest {
		t.Fatal("got another status code (3)")
	}

	// duplicate produce is ok (cache checker)
	if err := client.ProduceMessage(ctx, netMsg); err != nil {
		t.Fatal(err)
	}

	netMsg2 := layer1.NewMessage(
		layer1.NewConstructSettings(&layer1.SConstructSettings{
			ISettings: layer1.NewSettings(&layer1.SSettings{}),
		}),
		[]byte{1},
	)
	if err := client.ProduceMessage(ctx, netMsg2); err == nil {
		t.Fatal("success produce invalid size message")
	}

	host := fmt.Sprintf("localhost:%d", testutils.TgAddrs[18])
	if err := testCustomProduceMessage(ctx, http.MethodGet, host, netMsg.ToString()); err == nil {
		t.Fatal("success produce message with invalid method")
	}
	invalidMsg := random.NewRandom().GetString(8192 << 1)
	if err := testCustomProduceMessage(ctx, http.MethodPost, host, invalidMsg); err == nil {
		t.Fatal("success produce message with invalid message")
	}

	if err := adapter1.Produce(ctx, msg); err != nil {
		t.Fatal(err)
	}
	if err := adapter2.Produce(ctx, msg); err != nil {
		t.Fatal(err)
	}

	adapter2Connects = append(adapter2Connects, "http://localhost:60999")
	if err := adapter2.Produce(ctx, msg); err == nil {
		t.Fatal("success produce with incorect request to undefined adapter")
	}

	netMsg3 := layer1.NewMessage(
		layer1.NewConstructSettings(&layer1.SConstructSettings{
			ISettings: layer1.NewSettings(&layer1.SSettings{}),
		}),
		[]byte("hello, world!"),
	)
	if err := adapter2.Produce(ctx, netMsg3); err == nil {
		t.Fatal("success produce with incorect message size")
	}

	cancel()
	time.Sleep(200 * time.Millisecond)
}

func testCustomProduceMessage(ctx context.Context, method, host, msg string) error {
	req, err := http.NewRequestWithContext(ctx, method, "http://"+host, strings.NewReader(msg))
	if err != nil {
		return err
	}
	client := http.Client{Timeout: 5 * time.Second}
	rsp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = rsp.Body.Close() }()
	if rsp.StatusCode != http.StatusOK {
		return errors.New("bad status code") //nolint: err113
	}
	return nil
}

func TestSettings(t *testing.T) {
	t.Parallel()

	sett := NewSettings(nil)
	if sett.GetAdapterSettings() == nil {
		t.Fatal("invalid adapter settings")
	}
}
