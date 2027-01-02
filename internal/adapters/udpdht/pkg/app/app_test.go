package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	"github.com/number571/go-peer/pkg/logger"
	testutils_gopeer "github.com/number571/go-peer/test/utils"
	"github.com/number571/hidden-lake/internal/adapters/udpdht/pkg/app/config"
	"github.com/number571/hidden-lake/internal/adapters/udpdht/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/flag"
	"github.com/number571/hidden-lake/pkg/api/adapters/http/client"
	"github.com/number571/hidden-lake/pkg/network/adapters"
	hla_udpdht "github.com/number571/hidden-lake/pkg/network/adapters/udpdht"
	testutils "github.com/number571/hidden-lake/test/utils"
)

var (
	tgFlags = flag.NewFlagsBuilder(
		flag.NewFlagBuilder("-v", "--version").
			WithDescription("print version of application"),
		flag.NewFlagBuilder("-h", "--help").
			WithDescription("print information about application"),
		flag.NewFlagBuilder("-p", "--path").
			WithDescription("set path to config, database files").
			WithDefinedValue("."),
		flag.NewFlagBuilder("-n", "--network").
			WithDescription("set network key of connections from build").
			WithDefinedValue(""),
	).Build()
)

func TestError(t *testing.T) {
	t.Parallel()

	str := "value"
	err := &SError{str}
	if err.Error() != errPrefix+str {
		t.Fatal("incorrect err.Error()")
	}
}

func TestInitApp(t *testing.T) {
	t.Parallel()

	// 1. Успешная инициализация в новой директории
	dirSuccess := t.TempDir()
	if _, err := InitApp([]string{"--path", dirSuccess}, tgFlags); err != nil {
		t.Fatalf("InitApp failed: %v", err)
	}

	// 2. Ошибка при создании директории
	blockingFile := filepath.Join(t.TempDir(), "blocking_file")
	if err := os.WriteFile(blockingFile, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := InitApp([]string{"--path", filepath.Join(blockingFile, "sub")}, tgFlags); !errors.Is(err, ErrMkdirPath) {
		t.Fatalf("expected ErrMkdirPath, got: %v", err)
	}

	// 3. Ошибка SetBuildByPath (невалидный hl-settings.yml)
	dirBadBuild := t.TempDir()
	if err := os.WriteFile(filepath.Join(dirBadBuild, "hl-settings.yml"), []byte(":::invalid_yaml"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := InitApp([]string{"--path", dirBadBuild}, tgFlags); !errors.Is(err, ErrSetBuild) {
		t.Fatalf("expected ErrSetBuild, got: %v", err)
	}

	// 4. Ошибка InitConfig (невалидный hla-udpdht.yml)
	dirBadCfg := t.TempDir()
	if err := os.WriteFile(filepath.Join(dirBadCfg, settings.CPathYML), []byte(":::invalid_yaml"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := InitApp([]string{"--path", dirBadCfg}, tgFlags); !errors.Is(err, ErrInitConfig) {
		t.Fatalf("expected ErrInitConfig, got: %v", err)
	}
}

func TestApp(t *testing.T) {
	t.Parallel()

	const msgSize = 435
	workDir := t.TempDir()
	cfgPath := filepath.Join(workDir, settings.CPathYML)

	cfg, err := config.BuildConfig(cfgPath, &config.SConfig{
		FSettings: &config.SConfigSettings{
			FMessageSizeBytes:      msgSize,
			FWorkSizeBits:          10,
			FNetworkKey:            "_",
			FDatabaseEnabled:       true,
			FBootstrapAddrsEnabled: true,
		},
		FAddress: &config.SAddress{
			FExternal: "127.0.0.1:0",
			FInternal: testutils.TgAddrs[33],
		},
		FBootstrapAddrs: nil,
	})
	if err != nil {
		t.Fatal(err)
	}

	runner := NewApp(cfg, workDir)
	appImpl := runner.(*sApp)

	// Подменяем внешний UDPDHT-адаптер на локальный in-memory мок
	mockExt := newMockUDPDHTAdapter()
	appImpl.fExtAdapter = mockExt

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runErr := make(chan error, 1)
	go func() {
		runErr <- appImpl.Run(ctx)
	}()

	time.Sleep(100 * time.Millisecond)
	if err := appImpl.Run(ctx); !errors.Is(err, ErrRunning) {
		t.Fatalf("expected ErrRunning on double Run, got: %v", err)
	}

	intClient := client.NewClient(
		fmt.Sprintf("localhost:%d", testutils.TgAddrs[33]),
		"",
		&http.Client{Timeout: 10 * time.Second},
		adapters.NewSettings(&adapters.SSettings{
			FMessageSizeBytes: msgSize,
			FWorkSizeBits:     10,
			FNetworkKey:       "_",
		}),
	)

	err = testutils_gopeer.TryN(
		50,
		20*time.Millisecond,
		func() error {
			return intClient.GetIndex(context.Background(), settings.CAppAdapterName)
		},
	)
	if err != nil {
		t.Fatalf("internal API not ready: %v", err)
	}

	// Проверяем внутренние API-эндпоинты
	if _, err := intClient.GetSettings(ctx); err != nil {
		t.Fatalf("GetSettings failed: %v", err)
	}
	if err := intClient.AddConnection(ctx, "udpdht://room_alpha"); err != nil {
		t.Fatalf("AddConnection failed: %v", err)
	}
	conns, err := intClient.GetConnections(ctx)
	if err != nil || len(conns) != 1 || conns[0] != "udpdht://room_alpha" {
		t.Fatalf("unexpected GetConnections: %v, err=%v", conns, err)
	}
	onlines, err := intClient.GetOnlines(ctx)
	if err != nil || len(onlines) != 1 || onlines[0] != "udpdht://127.0.0.1:9999" {
		t.Fatalf("unexpected GetOnlines: %v, err=%v", onlines, err)
	}
	if err := intClient.DelOnline(ctx, "udpdht://127.0.0.1:9999"); err != nil {
		t.Fatalf("DelOnline failed: %v", err)
	}

	layer1Settings := layer1.NewSettings(&layer1.SSettings{
		FWorkSizeBits: 10,
		FNetworkKey:   "_",
	})

	// 1. Проверяем runIntRelayer: Internal HTTP -> setIntoDB -> ExtAdapter.Produce
	msg1Bytes := []byte("hello, internal -> udpdht!")
	msg1Bytes = append(msg1Bytes, random.NewRandom().GetBytes(uint64(msgSize-layer1.CMessageHeadSize-len(msg1Bytes)))...) //nolint:gosec
	netMsg1 := layer1.NewMessage(
		layer1.NewConstructSettings(&layer1.SConstructSettings{
			ISettings: layer1Settings,
		}),
		msg1Bytes,
	)

	if err := intClient.ProduceMessage(ctx, netMsg1); err != nil {
		t.Fatalf("ProduceMessage failed: %v", err)
	}

	select {
	case got := <-mockExt.producedCh:
		if !bytes.Equal(got.GetHash(), netMsg1.GetHash()) {
			t.Fatal("produced message hash mismatch")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for message in ExtAdapter.Produce")
	}

	// Повторная отправка отфильтровывается через setIntoDB (ErrExist)
	if err := intClient.ProduceMessage(ctx, netMsg1); err != nil {
		t.Fatalf("duplicate ProduceMessage failed: %v", err)
	}
	select {
	case <-mockExt.producedCh:
		t.Fatal("duplicate message should not be produced twice")
	case <-time.After(100 * time.Millisecond):
	}

	// 2. Проверяем runExtRelayer: ExtAdapter.Consume -> setIntoDB -> IntAdapter.Produce & ExtAdapter.Produce
	msg2Bytes := []byte("hello, udpdht -> internal!")
	msg2Bytes = append(msg2Bytes, random.NewRandom().GetBytes(uint64(msgSize-layer1.CMessageHeadSize-len(msg2Bytes)))...) //nolint:gosec
	netMsg2 := layer1.NewMessage(
		layer1.NewConstructSettings(&layer1.SConstructSettings{
			ISettings: layer1Settings,
		}),
		msg2Bytes,
	)

	consumeResCh := make(chan layer1.IMessage, 1)
	consumeErrCh := make(chan error, 1)
	go func() {
		msg, err := intClient.ConsumeMessage(ctx, "test-sub")
		if err != nil {
			consumeErrCh <- err
			return
		}
		consumeResCh <- msg
	}()

	time.Sleep(100 * time.Millisecond)
	mockExt.consumeCh <- netMsg2

	select {
	case got := <-mockExt.producedCh:
		if !bytes.Equal(got.GetHash(), netMsg2.GetHash()) {
			t.Fatal("relayed message hash mismatch")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for relayed message in ExtAdapter.Produce")
	}

	select {
	case err := <-consumeErrCh:
		t.Fatalf("ConsumeMessage failed: %v", err)
	case consumedInt := <-consumeResCh:
		if !bytes.Equal(consumedInt.GetHash(), netMsg2.GetHash()) {
			t.Fatal("internal consumed message hash mismatch")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for ConsumeMessage")
	}

	cancel()
	if err := <-runErr; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled on shutdown, got: %v", err)
	}
}

func TestAppDatabaseDisabledAndServiceError(t *testing.T) {
	t.Parallel()

	workDir := t.TempDir()
	cfgPath := filepath.Join(workDir, settings.CPathYML)

	cfg, err := config.BuildConfig(cfgPath, &config.SConfig{
		FSettings: &config.SConfigSettings{
			FMessageSizeBytes: 435,
			FWorkSizeBits:     10,
			FNetworkKey:       "_",
			FDatabaseEnabled:  false,
		},
		FAddress: &config.SAddress{
			FInternal: 0,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	runner := NewApp(cfg, workDir)
	appImpl := runner.(*sApp)

	mockExt := newMockUDPDHTAdapter()
	mockExt.runErr = errors.New("mock udpdht run failure") //nolint:err113
	appImpl.fExtAdapter = mockExt

	if err := appImpl.Run(context.Background()); !errors.Is(err, ErrService) {
		t.Fatalf("expected ErrService when ExtAdapter.Run fails, got: %v", err)
	}
}

var (
	_ hla_udpdht.IUDPDHTAdapter = &mockUDPDHTAdapter{}
)

type mockUDPDHTAdapter struct {
	mu         sync.Mutex
	producedCh chan layer1.IMessage
	consumeCh  chan layer1.IMessage
	runErr     error
}

func newMockUDPDHTAdapter() *mockUDPDHTAdapter {
	return &mockUDPDHTAdapter{
		producedCh: make(chan layer1.IMessage, 16),
		consumeCh:  make(chan layer1.IMessage, 16),
	}
}

func (m *mockUDPDHTAdapter) WithLogger(string, logger.ILogger) hla_udpdht.IUDPDHTAdapter {
	return m
}

func (m *mockUDPDHTAdapter) GetOnlines() []string {
	return []string{"127.0.0.1:9999"}
}

func (m *mockUDPDHTAdapter) DelOnline(string) bool {
	return true
}

func (m *mockUDPDHTAdapter) Run(ctx context.Context) error {
	if m.runErr != nil {
		return m.runErr
	}
	<-ctx.Done()
	return ctx.Err()
}

func (m *mockUDPDHTAdapter) Produce(ctx context.Context, msg layer1.IMessage) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case m.producedCh <- msg:
		return nil
	}
}

func (m *mockUDPDHTAdapter) Consume(ctx context.Context) (layer1.IMessage, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case msg := <-m.consumeCh:
		return msg, nil
	}
}
