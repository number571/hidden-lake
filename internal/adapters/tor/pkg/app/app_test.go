package app

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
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
	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/go-peer/pkg/logger"
	testutils_gopeer "github.com/number571/go-peer/test/utils"
	"github.com/number571/hidden-lake/internal/adapters/tor/pkg/app/config"
	"github.com/number571/hidden-lake/internal/adapters/tor/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/flag"
	"github.com/number571/hidden-lake/pkg/api/adapters/http/client"
	"github.com/number571/hidden-lake/pkg/network/adapters"
	hla_tor "github.com/number571/hidden-lake/pkg/network/adapters/tor"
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

	// 1. Успешная инициализация в новой директории (создание конфига и генерация ed25519 ключа)
	dirSuccess := t.TempDir()
	if _, err := InitApp([]string{"--path", dirSuccess}, tgFlags); err != nil {
		t.Fatalf("InitApp failed on clean dir: %v", err)
	}
	// Повторный вызов должен загрузить уже существующие конфиг и ключ
	if _, err := InitApp([]string{"--path", dirSuccess}, tgFlags); err != nil {
		t.Fatalf("InitApp failed on existing dir: %v", err)
	}

	// 2. Ошибка при создании директории (путь проходит через обычный файл)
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

	// 4. Ошибка InitConfig (невалидный hla-tor.yml)
	dirBadCfg := t.TempDir()
	if err := os.WriteFile(filepath.Join(dirBadCfg, settings.CPathYML), []byte(":::invalid_yaml"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := InitApp([]string{"--path", dirBadCfg}, tgFlags); !errors.Is(err, ErrInitConfig) {
		t.Fatalf("expected ErrInitConfig, got: %v", err)
	}

	// 5. Ошибка loadOrGenerateKey: невалидный hex/PKCS8 в файле ключа
	dirBadKey := t.TempDir()
	if err := os.WriteFile(filepath.Join(dirBadKey, settings.CPathKey), []byte("deadbeef"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := InitApp([]string{"--path", dirBadKey}, tgFlags); !errors.Is(err, ErrLoadPrivateKey) {
		t.Fatalf("expected ErrLoadPrivateKey on corrupted key, got: %v", err)
	}

	// 6. Ошибка loadOrGenerateKey: валидный PKCS8, но ECDSA вместо ed25519
	dirWrongKeyType := t.TempDir()
	ecPriv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ecBytes, err := x509.MarshalPKCS8PrivateKey(ecPriv)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dirWrongKeyType, settings.CPathKey), []byte(encoding.HexEncode(ecBytes)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := InitApp([]string{"--path", dirWrongKeyType}, tgFlags); !errors.Is(err, ErrLoadPrivateKey) {
		t.Fatalf("expected ErrLoadPrivateKey on non-ed25519 key, got: %v", err)
	}
}

func TestApp(t *testing.T) {
	t.Parallel()

	workDir := t.TempDir()
	cfgPath := filepath.Join(workDir, settings.CPathYML)

	cfg, err := config.BuildConfig(cfgPath, &config.SConfig{
		FSettings: &config.SConfigSettings{
			FMessageSizeBytes: 8192,
			FWorkSizeBits:     10,
			FNetworkKey:       "_",
			FDatabaseEnabled:  true,
		},
		FAddress: &config.SAddress{
			FInternal: testutils.TgAddrs[34],
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	runner := NewApp(cfg, workDir, nil)
	appImpl := runner.(*sApp)

	// Подменяем внешний Tor-адаптер на локальный in-memory мок,
	// чтобы не запускать реальный бинарник tor и не обращаться к внешней сети.
	mockExt := newMockTorAdapter()
	appImpl.fExtAdapter = mockExt

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runErr := make(chan error, 1)
	go func() {
		runErr <- appImpl.Run(ctx)
	}()

	// Повторный запуск уже запущенного приложения должен вернуть ErrRunning
	time.Sleep(100 * time.Millisecond)
	if err := appImpl.Run(ctx); !errors.Is(err, ErrRunning) {
		t.Fatalf("expected ErrRunning on double Run, got: %v", err)
	}

	intClient := client.NewClient(
		fmt.Sprintf("localhost:%d", testutils.TgAddrs[34]),
		"",
		&http.Client{Timeout: 10 * time.Second},
		adapters.NewSettings(&adapters.SSettings{
			FMessageSizeBytes: 8192,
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
	if err := intClient.AddConnection(ctx, "tor://testpeer1234567890"); err != nil {
		t.Fatalf("AddConnection failed: %v", err)
	}
	conns, err := intClient.GetConnections(ctx)
	if err != nil || len(conns) != 1 || conns[0] != "tor://testpeer1234567890" {
		t.Fatalf("unexpected GetConnections: %v, err=%v", conns, err)
	}
	onlines, err := intClient.GetOnlines(ctx)
	if err != nil || len(onlines) != 1 || onlines[0] != "tor://mockpeer" {
		t.Fatalf("unexpected GetOnlines: %v, err=%v", onlines, err)
	}

	layer1Settings := layer1.NewSettings(&layer1.SSettings{
		FWorkSizeBits: 10,
		FNetworkKey:   "_",
	})

	// 1. Проверяем runIntRelayer: Internal HTTP -> setIntoDB -> ExtAdapter.Produce
	msg1Bytes := []byte("hello, internal -> external!")
	msg1Bytes = append(msg1Bytes, random.NewRandom().GetBytes(uint64(8192-layer1.CMessageHeadSize-len(msg1Bytes)))...) //nolint:gosec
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

	// Повторная отправка того же сообщения должна отфильтровываться через setIntoDB (ErrExist)
	if err := intClient.ProduceMessage(ctx, netMsg1); err != nil {
		t.Fatalf("duplicate ProduceMessage failed: %v", err)
	}
	select {
	case <-mockExt.producedCh:
		t.Fatal("duplicate message should not be produced twice")
	case <-time.After(100 * time.Millisecond):
	}

	// 2. Проверяем runExtRelayer: ExtAdapter.Consume -> setIntoDB -> IntAdapter.Produce & ExtAdapter.Produce
	msg2Bytes := []byte("hello, external -> internal!")
	msg2Bytes = append(msg2Bytes, random.NewRandom().GetBytes(uint64(8192-layer1.CMessageHeadSize-len(msg2Bytes)))...) //nolint:gosec
	netMsg2 := layer1.NewMessage(
		layer1.NewConstructSettings(&layer1.SConstructSettings{
			ISettings: layer1Settings,
		}),
		msg2Bytes,
	)

	// Сначала запускаем ConsumeMessage в горутине, чтобы подписчик "test-sub" зарегистрировался в fDataBroker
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

	// Внешний ретранслятор также пересылает сообщение другим пирам в ExtAdapter.Produce
	select {
	case got := <-mockExt.producedCh:
		if !bytes.Equal(got.GetHash(), netMsg2.GetHash()) {
			t.Fatal("relayed message hash mismatch")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for relayed message in ExtAdapter.Produce")
	}

	// И доставляет во внутренний адаптер (получаем через ConsumeMessage)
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

	// Корректная остановка приложения по отмене контекста
	cancel()
	if err := <-runErr; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled on shutdown, got: %v", err)
	}
}

func TestAppDatabaseDisabledAndServiceError(t *testing.T) {
	t.Parallel()

	workDir := t.TempDir()
	cfgPath := filepath.Join(workDir, settings.CPathYML)

	// FDatabaseEnabled: false -> используется VoidKVDatabase
	cfg, err := config.BuildConfig(cfgPath, &config.SConfig{
		FSettings: &config.SConfigSettings{
			FMessageSizeBytes: 8192,
			FWorkSizeBits:     10,
			FNetworkKey:       "_",
			FDatabaseEnabled:  false,
		},
		FAddress: &config.SAddress{
			FInternal: 0, // отключаем внутренний HTTP-сервер
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	runner := NewApp(cfg, workDir, nil)
	appImpl := runner.(*sApp)
	mockExt := newMockTorAdapter()
	mockExt.runErr = errors.New("mock tor run failure") //nolint:err113
	appImpl.fExtAdapter = mockExt
	if err := appImpl.Run(context.Background()); !errors.Is(err, ErrService) {
		t.Fatalf("expected ErrService when ExtAdapter.Run fails, got: %v", err)
	}
}

var (
	_ hla_tor.ITorAdapter = &mockTorAdapter{}
)

type mockTorAdapter struct {
	mu         sync.Mutex
	producedCh chan layer1.IMessage
	consumeCh  chan layer1.IMessage
	runErr     error
}

func newMockTorAdapter() *mockTorAdapter {
	return &mockTorAdapter{
		producedCh: make(chan layer1.IMessage, 16),
		consumeCh:  make(chan layer1.IMessage, 16),
	}
}
func (m *mockTorAdapter) WithLogger(string, logger.ILogger) hla_tor.ITorAdapter {
	return m
}
func (m *mockTorAdapter) GetOnlines() []string {
	return []string{"mockpeer"}
}
func (m *mockTorAdapter) Run(ctx context.Context) error {
	if m.runErr != nil {
		return m.runErr
	}
	<-ctx.Done()
	return ctx.Err()
}
func (m *mockTorAdapter) Produce(ctx context.Context, msg layer1.IMessage) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case m.producedCh <- msg:
		return nil
	}
}
func (m *mockTorAdapter) Consume(ctx context.Context) (layer1.IMessage, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case msg := <-m.consumeCh:
		return msg, nil
	}
}
