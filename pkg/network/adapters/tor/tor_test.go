package tor

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	hla_http_settings "github.com/number571/hidden-lake/internal/adapters/http/pkg/settings"

	"github.com/cretz/bine/tor"
	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/go-peer/pkg/storage/cache"
	"github.com/number571/hidden-lake/pkg/network/adapters"
)

type socks5ClientDialer struct {
	proxyAddr string
}

func (d *socks5ClientDialer) Dial(network, addr string) (net.Conn, error) {
	if network != "tcp" && network != "tcp4" && network != "tcp6" {
		return nil, fmt.Errorf("unsupported network: %s", network) //nolint:err113
	}

	conn, err := net.DialTimeout("tcp", d.proxyAddr, 5*time.Second)
	if err != nil {
		return nil, err
	}

	// 1. Handshake: VER=5, NMETHODS=1, METHOD=0x00 (No Auth)
	if _, err := conn.Write([]byte{0x05, 0x01, 0x00}); err != nil {
		_ = conn.Close()
		return nil, err
	}
	authResp := make([]byte, 2)
	if _, err := io.ReadFull(conn, authResp); err != nil || authResp[0] != 0x05 || authResp[1] != 0x00 {
		_ = conn.Close()
		return nil, errors.New("socks5 auth negotiation failed") //nolint:err113
	}

	// 2. Connect request
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		_ = conn.Close()
		return nil, fmt.Errorf("invalid port: %s", portStr) //nolint:err113
	}
	if len(host) > 255 {
		_ = conn.Close()
		return nil, errors.New("domain name too long") //nolint:err113
	}

	req := make([]byte, 0, 7+len(host))
	req = append(req, 0x05, 0x01, 0x00, 0x03, byte(len(host)))
	req = append(req, host...)
	req = append(req, byte(port>>8), byte(port))

	if _, err := conn.Write(req); err != nil {
		_ = conn.Close()
		return nil, err
	}

	// 3. Connect response
	hdr := make([]byte, 4)
	if _, err := io.ReadFull(conn, hdr); err != nil {
		_ = conn.Close()
		return nil, err
	}
	if hdr[0] != 0x05 || hdr[1] != 0x00 {
		_ = conn.Close()
		return nil, fmt.Errorf("socks5 connect rejected with code: 0x%02x", hdr[1]) //nolint:err113
	}

	var skipLen int
	switch hdr[3] {
	case 0x01: // IPv4
		skipLen = 4 + 2
	case 0x03: // Domain
		lenBuf := make([]byte, 1)
		if _, err := io.ReadFull(conn, lenBuf); err != nil {
			_ = conn.Close()
			return nil, err
		}
		skipLen = int(lenBuf[0]) + 2
	case 0x04: // IPv6
		skipLen = 16 + 2
	default:
		_ = conn.Close()
		return nil, fmt.Errorf("socks5 unknown address type: 0x%02x", hdr[3]) //nolint:err113
	}

	if _, err := io.ReadFull(conn, make([]byte, skipLen)); err != nil {
		_ = conn.Close()
		return nil, err
	}

	return conn, nil
}

func TestError(t *testing.T) {
	t.Parallel()

	str := "value"
	err := &SError{str}
	if err.Error() != errPrefix+str {
		t.Fatal("incorrect err.Error()")
	}
}

func TestSettings(t *testing.T) {
	t.Parallel()

	sett := NewSettings(nil)
	if sett.GetAdapterSettings() == nil {
		t.Fatal("adapter settings is nil")
	}
	if sett.GetDataDir() != "." {
		t.Fatal("invalid default data_dir")
	}
	if sett.GetTorExePath() != "" {
		t.Fatal("invalid default exe_path")
	}
	if sett.GetSubscribeID() != "" {
		t.Fatal("invalid default subscribe_id")
	}
	if sett.GetDataBrokerParams() != [2]uint64{CDefaultChannelSize, CDefaultConnNumLimit} {
		t.Fatal("invalid default data broker params")
	}
	if sett.GetReadTimeout() != CDefaultReadTimeout {
		t.Fatal("invalid default read timeout")
	}
	if sett.GetHandleTimeout() != CDefaultHandleTimeout {
		t.Fatal("invalid default handle timeout")
	}

	custom := NewSettings(&SSettings{
		FServeSettings: &SServeSettings{
			FTorExePath:       "/usr/bin/tor",
			FDataDir:          "/tmp/tor-data",
			FSubscribeID:      "sub-123",
			FDataBrokerParams: [2]uint64{16, 32},
			FReadTimeout:      3 * time.Second,
			FHandleTimeout:    7 * time.Second,
		},
	})
	if custom.GetTorExePath() != "/usr/bin/tor" ||
		custom.GetDataDir() != "/tmp/tor-data" ||
		custom.GetSubscribeID() != "sub-123" ||
		custom.GetDataBrokerParams() != [2]uint64{16, 32} ||
		custom.GetReadTimeout() != 3*time.Second ||
		custom.GetHandleTimeout() != 7*time.Second {
		t.Fatal("custom settings mismatch")
	}
}

func TestTorAdapterUnitAndEdgeCases(t *testing.T) {
	t.Parallel()

	const msgSize = 256
	adapterSettings := adapters.NewSettings(&adapters.SSettings{
		FMessageSizeBytes: msgSize,
		FWorkSizeBits:     0,
		FNetworkKey:       "tor-unit-net",
	})

	var (
		connsMu sync.RWMutex
		conns   = []string{"peer1abc", "peer2xyz"}
	)
	getConns := func() []string {
		connsMu.RLock()
		defer connsMu.RUnlock()
		return append([]string(nil), conns...)
	}

	adapter := NewTorAdapter(
		NewSettings(&SSettings{
			FAdapterSettings: adapterSettings,
			FServeSettings: &SServeSettings{
				FSubscribeID:   "unit-sub",
				FReadTimeout:   time.Second,
				FHandleTimeout: 200 * time.Millisecond,
			},
		}),
		cache.NewLRUCache(32),
		getConns,
		nil,
	).WithLogger("TOR", logger.NewLogger(
		logger.NewSettings(&logger.SSettings{}),
		func(_ logger.ILogArg) string { return "" },
	))

	onlines := adapter.GetOnlines()
	if len(onlines) != 2 {
		t.Fatalf("expected 2 initial onlines, got: %v", onlines)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 1. Некорректный размер сообщения
	invalidMsg := newTestTorMessage(adapterSettings, 10)
	if err := adapter.Produce(ctx, invalidMsg); !errors.Is(err, ErrInvalidMessageSize) {
		t.Fatalf("expected ErrInvalidMessageSize, got: %v", err)
	}

	// 2. До инициализации fTorDialer -> ErrNotInitialized
	validMsg := newTestTorMessage(adapterSettings, msgSize-layer1.CMessageHeadSize)
	if err := adapter.Produce(ctx, validMsg); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("expected ErrNotInitialized, got: %v", err)
	}

	impl := adapter.(*sTorAdapter)

	// 3. Проверка блокировки fMutex (TryRLock == false) -> ErrNotInitialized
	impl.fMutex.Lock()
	if err := adapter.Produce(ctx, validMsg); !errors.Is(err, ErrNotInitialized) {
		impl.fMutex.Unlock()
		t.Fatalf("expected ErrNotInitialized when mutex locked, got: %v", err)
	}
	impl.fMutex.Unlock()

	// Подключаем локальный SOCKS5 без маршрутов (все соединения будут отклоняться)
	emptySocks, closeSocks := startLocalSocks5Router(t, nil)
	defer closeSocks()

	impl.fTorDialer = &tor.Dialer{Dialer: &socks5ClientDialer{proxyAddr: emptySocks}}

	// 4. Produce при недоступных пирах: возвращает ошибку и помечает пиров offline
	if err := adapter.Produce(ctx, validMsg); err == nil {
		t.Fatal("expected error when producing to unreachable onion hosts")
	}
	if len(adapter.GetOnlines()) != 0 {
		t.Fatalf("expected 0 onlines after failed produce, got: %v", adapter.GetOnlines())
	}

	// 5. Убираем одно соединение из списка -> оно должно удалиться из fOnlines.fMap
	connsMu.Lock()
	conns = []string{"peer1abc"}
	connsMu.Unlock()

	_ = adapter.Produce(ctx, validMsg)
	impl.fOnlines.fMutex.RLock()
	_, stillExists := impl.fOnlines.fMap["peer2xyz"]
	impl.fOnlines.fMutex.RUnlock()
	if stillExists {
		t.Fatal("expected removed connection peer2xyz to be deleted from fOnlines")
	}

	// 6. Пустой список соединений без подписчиков -> ErrNoConnections
	connsMu.Lock()
	conns = nil
	connsMu.Unlock()

	if err := adapter.Produce(ctx, validMsg); !errors.Is(err, ErrNoConnections) {
		t.Fatalf("expected ErrNoConnections, got: %v", err)
	}

	// 7. Пустой список соединений при наличии активного подписчика -> nil
	if err := impl.fDataBroker.Register("local-sub"); err != nil {
		t.Fatal(err)
	}
	if err := adapter.Produce(ctx, validMsg); err != nil {
		t.Fatalf("expected nil when no connections but has subscribers, got: %v", err)
	}

	// 8. Consume при отменённом контексте -> context.Canceled
	canceledCtx, cancel2 := context.WithCancel(ctx)
	cancel2()
	if _, err := adapter.Consume(canceledCtx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got: %v", err)
	}

	// 9. Переполнение внутреннего канала fNetMsgChan
	for range netMessageChanSize {
		if !impl.pushMessageToChan(validMsg) {
			t.Fatal("failed to push message into channel")
		}
	}
	if impl.pushMessageToChan(validMsg) {
		t.Fatal("expected false on channel overflow")
	}
	gotMsg, err := adapter.Consume(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotMsg.GetHash(), validMsg.GetHash()) {
		t.Fatal("consumed message hash mismatch")
	}

	// 10. Повторный Run при уже активном состоянии -> ErrRunning
	if err := impl.fState.Enable(nil); err != nil {
		t.Fatal(err)
	}
	if err := adapter.Run(ctx); !errors.Is(err, ErrRunning) {
		t.Fatalf("expected ErrRunning, got: %v", err)
	}
	_ = impl.fState.Disable(nil)
}

func TestTorAdapterEnableErrors(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 1. Ошибка os.MkdirAll: передаём путь к обычному файлу в качестве DataDir
	tmpDir := t.TempDir()
	blockingFile := filepath.Join(tmpDir, "not-a-dir")
	if err := os.WriteFile(blockingFile, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}

	adapterBadDir := NewTorAdapter(
		NewSettings(&SSettings{
			FServeSettings: &SServeSettings{
				FDataDir: filepath.Join(blockingFile, "sub"),
			},
		}),
		cache.NewLRUCache(8),
		func() []string { return nil },
		nil,
	)
	if err := adapterBadDir.Run(ctx); err == nil {
		t.Fatal("expected error when DataDir cannot be created")
	}

	// 2. Ошибка tor.Start: указываем несуществующий исполняемый файл Tor
	adapterBadExe := NewTorAdapter(
		NewSettings(&SSettings{
			FServeSettings: &SServeSettings{
				FDataDir:    filepath.Join(tmpDir, "tor-data"),
				FTorExePath: filepath.Join(tmpDir, "non-existent-tor-binary"),
			},
		}),
		cache.NewLRUCache(8),
		func() []string { return nil },
		nil,
	)
	if err := adapterBadExe.Run(ctx); err == nil {
		t.Fatal("expected error when tor binary does not exist")
	}
}

func TestTorAdapterHTTPHandlers(t *testing.T) {
	t.Parallel()

	const msgSize = 256
	adapterSettings := adapters.NewSettings(&adapters.SSettings{
		FMessageSizeBytes: msgSize,
		FWorkSizeBits:     0,
		FNetworkKey:       "tor-http-net",
	})
	adapter := NewTorAdapter(
		NewSettings(&SSettings{
			FAdapterSettings: adapterSettings,
			FServeSettings: &SServeSettings{
				FDataBrokerParams: [2]uint64{4, 1}, // макс. 1 подписчик
				FReadTimeout:      250 * time.Millisecond,
				FHandleTimeout:    time.Second,
			},
		}),
		cache.NewLRUCache(32),
		func() []string { return nil },
		nil,
	)
	impl := adapter.(*sTorAdapter)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	mux := http.NewServeMux()
	mux.HandleFunc(hla_http_settings.CHandleAdapterProducePath, impl.adapterProduceHandler(ctx))
	mux.HandleFunc(hla_http_settings.CHandleAdapterConsumePath, impl.adapterConsumeHandler(ctx))
	srv := httptest.NewServer(mux)
	defer func() {
		srv.CloseClientConnections()
		srv.Close()
	}()
	client := srv.Client()
	// 1. Produce: неверный HTTP-метод -> 405
	reqGetProduce, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+hla_http_settings.CHandleAdapterProducePath, nil)
	resp, err := client.Do(reqGetProduce)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", resp.StatusCode)
	}
	// 2. Produce: слишком короткое тело -> 418
	reqShort, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+hla_http_settings.CHandleAdapterProducePath, strings.NewReader("abcd"))
	resp, err = client.Do(reqShort)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusTeapot {
		t.Fatalf("expected 418, got %d", resp.StatusCode)
	}
	// 3. Produce: невалидная структура layer1 -> 400
	fullHexLen := (msgSize + layer1.CMessageHeadSize) << 1
	badHex := encoding.HexEncode(random.NewRandom().GetBytes(uint64(fullHexLen >> 1))) //nolint:gosec
	reqBadLayer1, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+hla_http_settings.CHandleAdapterProducePath, strings.NewReader(badHex))
	resp, err = client.Do(reqBadLayer1)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
	// 4. Предварительно регистрируем подписчика s1, затем отправляем валидное сообщение
	if err := impl.fDataBroker.Register("s1"); err != nil {
		t.Fatal(err)
	}
	validMsg := newTestTorMessage(adapterSettings, msgSize-layer1.CMessageHeadSize)
	reqOK, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+hla_http_settings.CHandleAdapterProducePath, strings.NewReader(validMsg.ToString()))
	resp, err = client.Do(reqOK)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	// Дубликат -> 202 Accepted
	reqDup, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+hla_http_settings.CHandleAdapterProducePath, strings.NewReader(validMsg.ToString()))
	resp, err = client.Do(reqDup)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("expected 202 on duplicate, got %d", resp.StatusCode)
	}
	// 5. Consume handler: получаем сообщение через HTTP GET -> 200 OK
	reqConsumeOK, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+hla_http_settings.CHandleAdapterConsumePath+"?sid=s1", nil)
	resp, err = client.Do(reqConsumeOK)
	if err != nil {
		t.Fatal(err)
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(bodyBytes) != validMsg.ToString() {
		t.Fatalf("expected 200 with message body, got %d (%q)", resp.StatusCode, string(bodyBytes))
	}
	// Вычитываем сообщение из fNetMsgChan
	consumed, err := adapter.Consume(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(consumed.GetHash(), validMsg.GetHash()) {
		t.Fatal("consumed message hash mismatch")
	}
	// 6. Consume handler: неверный метод -> 405
	reqPostConsume, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+hla_http_settings.CHandleAdapterConsumePath, nil)
	resp, err = client.Do(reqPostConsume)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", resp.StatusCode)
	}
	// 7. Consume handler: таймаут ожидания -> 204 NoContent и превышение лимита подписчиков -> 406
	reqSub1, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+hla_http_settings.CHandleAdapterConsumePath+"?sid=s1", nil)
	resp, err = client.Do(reqSub1)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", resp.StatusCode)
	}
	reqSub2, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+hla_http_settings.CHandleAdapterConsumePath+"?sid=s2", nil)
	resp, err = client.Do(reqSub2)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotAcceptable {
		t.Fatalf("expected 406 on subscriber limit, got %d", resp.StatusCode)
	}
	// 8. Consume handler: невалидный тип объекта в fDataBroker -> 500
	impl.fDataBroker.Produce("invalid-not-layer1-message")
	reqBadType, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+hla_http_settings.CHandleAdapterConsumePath+"?sid=s1", nil)
	resp, err = client.Do(reqBadType)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 on invalid message type in broker, got %d", resp.StatusCode)
	}
	// 9. Produce handler: переполнение fNetMsgChan -> 500
	for range netMessageChanSize {
		impl.pushMessageToChan(validMsg)
	}
	overflowMsg := newTestTorMessage(adapterSettings, msgSize-layer1.CMessageHeadSize)
	reqOverflow, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+hla_http_settings.CHandleAdapterProducePath, strings.NewReader(overflowMsg.ToString()))
	resp, err = client.Do(reqOverflow)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 on channel overflow, got %d", resp.StatusCode)
	}
}
func TestTorAdapterLocalExchangeViaLocalSocks5(t *testing.T) {
	t.Parallel()
	const msgSize = 256
	adapterSettings := adapters.NewSettings(&adapters.SSettings{
		FMessageSizeBytes: msgSize,
		FWorkSizeBits:     0,
		FNetworkKey:       "tor-local-e2e",
	})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	onionHostA := "nodeaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	onionHostB := "nodebbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	onionHostDead := "nodedeaddeaddeaddeaddeaddeaddeaddeaddeaddeaddeaddeaddead"
	var (
		connsAMu sync.RWMutex
		connsA   = []string{onionHostB, onionHostDead}
		connsBMu sync.RWMutex
		connsB   = []string{onionHostA}
	)
	nodeA := NewTorAdapter(
		NewSettings(&SSettings{
			FAdapterSettings: adapterSettings,
			FServeSettings: &SServeSettings{
				FSubscribeID:   "sub-node-a",
				FReadTimeout:   400 * time.Millisecond,
				FHandleTimeout: 2 * time.Second,
			},
		}),
		cache.NewLRUCache(64),
		func() []string {
			connsAMu.RLock()
			defer connsAMu.RUnlock()
			return append([]string(nil), connsA...)
		},
		nil,
	).(*sTorAdapter)
	nodeB := NewTorAdapter(
		NewSettings(&SSettings{
			FAdapterSettings: adapterSettings,
			FServeSettings: &SServeSettings{
				FSubscribeID:   "sub-node-b",
				FReadTimeout:   400 * time.Millisecond,
				FHandleTimeout: 2 * time.Second,
			},
		}),
		cache.NewLRUCache(64),
		func() []string {
			connsBMu.RLock()
			defer connsBMu.RUnlock()
			return append([]string(nil), connsB...)
		},
		nil,
	).(*sTorAdapter)
	startLocalOnionHTTP := func(node *sTorAdapter) *httptest.Server {
		mux := http.NewServeMux()
		mux.HandleFunc(hla_http_settings.CHandleAdapterProducePath, node.adapterProduceHandler(ctx))
		mux.HandleFunc(hla_http_settings.CHandleAdapterConsumePath, node.adapterConsumeHandler(ctx))
		return httptest.NewServer(mux)
	}
	srvA := startLocalOnionHTTP(nodeA)
	srvB := startLocalOnionHTTP(nodeB)
	realAddrA := strings.TrimPrefix(srvA.URL, "http://")
	realAddrB := strings.TrimPrefix(srvB.URL, "http://")
	socksAddr, closeSocks := startLocalSocks5Router(t, map[string]string{
		onionHostA + onionDomain + ":80": realAddrA,
		onionHostB + onionDomain + ":80": realAddrB,
	})
	socksDialer := &socks5ClientDialer{proxyAddr: socksAddr}
	nodeA.fTorDialer = &tor.Dialer{Dialer: socksDialer}
	nodeB.fTorDialer = &tor.Dialer{Dialer: socksDialer}
	wg := &sync.WaitGroup{}
	wg.Add(2)
	go nodeA.runSubscriber(ctx, wg, make(chan error, 1))
	go nodeB.runSubscriber(ctx, wg, make(chan error, 1))
	// 1. Produce на nodeA -> доставка на nodeB через локальный SOCKS5 (при этом onionHostDead недоступен)
	msgFromA := newTestTorMessage(adapterSettings, msgSize-layer1.CMessageHeadSize)
	if err := nodeA.Produce(ctx, msgFromA); err == nil {
		t.Fatal("expected partial error due to unreachable onionHostDead")
	}
	recvOnB, err := nodeB.Consume(ctx)
	if err != nil {
		t.Fatalf("nodeB Consume failed: %v", err)
	}
	if !bytes.Equal(recvOnB.GetHash(), msgFromA.GetHash()) {
		t.Fatal("message hash mismatch on nodeB")
	}
	// Проверяем, что в GetOnlines() у nodeA остался только живой onionHostB
	onlinesA := nodeA.GetOnlines()
	if len(onlinesA) != 1 || onlinesA[0] != onionHostB {
		t.Fatalf("unexpected onlines on nodeA: %v", onlinesA)
	}
	// 2. Удаляем onionHostDead из списка подключений nodeA, чтобы покрыть ветку очистки mapConns в runSubscriber
	connsAMu.Lock()
	connsA = []string{onionHostB}
	connsAMu.Unlock()
	time.Sleep(1200 * time.Millisecond)
	// 3. Produce на nodeB -> доставка на nodeA через локальный SOCKS5
	msgFromB := newTestTorMessage(adapterSettings, msgSize-layer1.CMessageHeadSize)
	if err := nodeB.Produce(ctx, msgFromB); err != nil {
		t.Fatalf("nodeB Produce failed: %v", err)
	}
	recvOnA, err := nodeA.Consume(ctx)
	if err != nil {
		t.Fatalf("nodeA Consume failed: %v", err)
	}
	if !bytes.Equal(recvOnA.GetHash(), msgFromB.GetHash()) {
		t.Fatal("message hash mismatch on nodeA")
	}
	// 4. Проверяем переполнение fNetMsgChan в runSubscriber на nodeA:
	// отключаем прямое подключение nodeB -> nodeA, забиваем канал nodeA и публикуем
	// сообщение в брокере nodeB, чтобы подписчик nodeA забрал его через consumeMessage.
	connsBMu.Lock()
	connsB = nil
	connsBMu.Unlock()
	for range netMessageChanSize {
		nodeA.pushMessageToChan(newTestTorMessage(adapterSettings, msgSize-layer1.CMessageHeadSize))
	}
	msgOverflow := newTestTorMessage(adapterSettings, msgSize-layer1.CMessageHeadSize)
	if err := nodeB.Produce(ctx, msgOverflow); err != nil {
		t.Fatalf("nodeB Produce overflow msg failed: %v", err)
	}
	time.Sleep(300 * time.Millisecond)
	cancel()
	closeSocks()
	srvA.CloseClientConnections()
	srvA.Close()
	srvB.CloseClientConnections()
	srvB.Close()
	wg.Wait()
}

// startLocalSocks5Router запускает минималистичный локальный SOCKS5-сервер (RFC 1928)
// на 127.0.0.1:0 для маршрутизации доменных имён *.onion на локальные TCP-адреса.
func startLocalSocks5Router(t *testing.T, routes map[string]string) (string, func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var (
		mu     sync.Mutex
		conns  = make(map[net.Conn]struct{})
		closed bool
	)
	trackConn := func(c net.Conn) bool {
		mu.Lock()
		defer mu.Unlock()
		if closed {
			_ = c.Close()
			return false
		}
		conns[c] = struct{}{}
		return true
	}
	untrackConn := func(c net.Conn) {
		mu.Lock()
		delete(conns, c)
		mu.Unlock()
	}
	var closeOnce sync.Once
	closeFn := func() {
		closeOnce.Do(func() {
			_ = ln.Close()
			mu.Lock()
			closed = true
			for c := range conns {
				_ = c.Close()
			}
			mu.Unlock()
		})
	}
	t.Cleanup(closeFn)
	go func() {
		for {
			clientConn, err := ln.Accept()
			if err != nil {
				return
			}
			if !trackConn(clientConn) {
				return
			}
			go func(c net.Conn) {
				defer untrackConn(c)
				handleSocks5Conn(c, routes, trackConn, untrackConn)
			}(clientConn)
		}
	}()
	return ln.Addr().String(), closeFn
}
func handleSocks5Conn(
	client net.Conn,
	routes map[string]string,
	trackConn func(net.Conn) bool,
	untrackConn func(net.Conn),
) {
	defer func() { _ = client.Close() }()
	hdr := make([]byte, 2)
	if _, err := io.ReadFull(client, hdr); err != nil || hdr[0] != 0x05 {
		return
	}
	methods := make([]byte, hdr[1])
	if _, err := io.ReadFull(client, methods); err != nil {
		return
	}
	if _, err := client.Write([]byte{0x05, 0x00}); err != nil {
		return
	}
	req := make([]byte, 4)
	if _, err := io.ReadFull(client, req); err != nil || req[0] != 0x05 || req[1] != 0x01 {
		return
	}
	var host string
	switch req[3] {
	case 0x01: // IPv4
		ip := make([]byte, 4)
		if _, err := io.ReadFull(client, ip); err != nil {
			return
		}
		host = net.IP(ip).String()
	case 0x03: // DOMAINNAME
		lenBuf := make([]byte, 1)
		if _, err := io.ReadFull(client, lenBuf); err != nil {
			return
		}
		dom := make([]byte, lenBuf[0])
		if _, err := io.ReadFull(client, dom); err != nil {
			return
		}
		host = string(dom)
	default:
		return
	}
	portBuf := make([]byte, 2)
	if _, err := io.ReadFull(client, portBuf); err != nil {
		return
	}
	port := binary.BigEndian.Uint16(portBuf)
	target := net.JoinHostPort(host, strconv.Itoa(int(port)))
	if mapped, ok := routes[target]; ok {
		target = mapped
	} else {
		_, _ = client.Write([]byte{0x05, 0x04, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}
	remote, err := net.DialTimeout("tcp", target, 2*time.Second)
	if err != nil {
		_, _ = client.Write([]byte{0x05, 0x04, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}
	if !trackConn(remote) {
		return
	}
	defer func() {
		untrackConn(remote)
		_ = remote.Close()
	}()
	if _, err := client.Write([]byte{0x05, 0x00, 0x00, 0x01, 127, 0, 0, 1, 0, 0}); err != nil {
		return
	}
	go func() {
		_, _ = io.Copy(remote, client)
		_ = remote.Close()
	}()
	_, _ = io.Copy(client, remote)
}
func newTestTorMessage(adapterSettings adapters.ISettings, payloadSize uint64) layer1.IMessage {
	return layer1.NewMessage(
		layer1.NewConstructSettings(&layer1.SConstructSettings{
			ISettings: adapterSettings,
		}),
		random.NewRandom().GetBytes(payloadSize),
	)
}

type mockDummyListener struct { //nolint:unused
	closed bool
}

func (m *mockDummyListener) Accept() (net.Conn, error) { return nil, net.ErrClosed }   //nolint:unused
func (m *mockDummyListener) Close() error              { m.closed = true; return nil } //nolint:unused
func (m *mockDummyListener) Addr() net.Addr            { return &net.TCPAddr{} }       //nolint:unused

func TestTorAdapterExtraCoverage(t *testing.T) {
	t.Parallel()

	const msgSize = 256
	adapterSettings := adapters.NewSettings(&adapters.SSettings{
		FMessageSizeBytes: msgSize,
		FWorkSizeBits:     0,
		FNetworkKey:       "tor-extra-net",
	})

	noopLogger := logger.NewLogger(
		logger.NewSettings(&logger.SSettings{}),
		func(_ logger.ILogArg) string { return "" },
	)

	// 1. runOnionService когда fOnionService == nil -> ErrNotInitialized
	adapter := NewTorAdapter(
		NewSettings(&SSettings{
			FAdapterSettings: adapterSettings,
			FServeSettings: &SServeSettings{
				FSubscribeID:   "extra-sub",
				FReadTimeout:   150 * time.Millisecond,
				FHandleTimeout: time.Second,
			},
		}),
		cache.NewLRUCache(16),
		func() []string { return []string{"peerinvalid"} },
		nil,
	).WithLogger("TOR", noopLogger)

	impl := adapter.(*sTorAdapter)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	wg := &sync.WaitGroup{}
	wg.Add(1)
	chErr := make(chan error, 1)
	go impl.runOnionService(ctx, wg, chErr)
	wg.Wait()

	select {
	case err := <-chErr:
		if !errors.Is(err, ErrNotInitialized) {
			t.Fatalf("expected ErrNotInitialized from runOnionService, got: %v", err)
		}
	default:
		t.Fatal("expected error in chErr from runOnionService")
	}

	// 2. runSubscriber до инициализации fTorDialer -> проходит ветку ErrNotInitialized
	subCtx, subCancel := context.WithCancel(ctx)
	subWG := &sync.WaitGroup{}
	subWG.Add(1)
	go impl.runSubscriber(subCtx, subWG, make(chan error, 1))
	time.Sleep(1200 * time.Millisecond)
	subCancel()
	subWG.Wait()

	// 3. disable() при fOnionService == nil и fTor == nil
	if err := impl.disable(func() {}, &sync.WaitGroup{})(); err != nil {
		t.Fatalf("unexpected error from disable: %v", err)
	}

	// 4. enable() с относительным FExePath (покрытие filepath.Abs(absExePath))
	adapterRelExe := NewTorAdapter(
		NewSettings(&SSettings{
			FServeSettings: &SServeSettings{
				FDataDir:    t.TempDir(),
				FTorExePath: "./relative-nonexistent-tor-bin",
			},
		}),
		cache.NewLRUCache(8),
		func() []string { return nil },
		nil,
	)
	if err := adapterRelExe.Run(ctx); err == nil {
		t.Fatal("expected error with relative nonexistent ExePath")
	}

	// 5. consumeMessage: сначала пустой ответ (204 NoContent), затем невалидные данные -> ошибка декодирования
	onionPeer := "peerbadresponseaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	var callCount int32
	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if callCount == 1 {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not-a-valid-layer1-message"))
	}))
	defer badSrv.Close()

	socksAddr, closeSocks := startLocalSocks5Router(t, map[string]string{
		onionPeer + onionDomain + ":80": strings.TrimPrefix(badSrv.URL, "http://"),
	})
	defer closeSocks()

	dialer := &tor.Dialer{Dialer: &socks5ClientDialer{proxyAddr: socksAddr}}
	if _, err := impl.consumeMessage(ctx, dialer, onionPeer); err == nil {
		t.Fatal("expected error on invalid message body, got nil")
	}
}
