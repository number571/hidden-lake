package udpdht

import (
	"bytes"
	"context"
	"crypto/rand"
	"io"
	"net"
	"testing"
	"time"

	"github.com/anacrolix/dht/v2"
	"github.com/anacrolix/dht/v2/krpc"
	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/go-peer/pkg/storage/cache"
	"github.com/number571/hidden-lake/pkg/network/adapters"
)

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
	if sett.GetAddress() != "0.0.0.0:0" {
		t.Fatal("invalid default address")
	}
	if sett.GetBootstrapAddrs() != nil {
		t.Fatal("invalid default bootstrap addrs")
	}
	if sett.GetBootstrapAddrsEnabled() {
		t.Fatal("invalid default bootstrap addrs enabled")
	}
	if sett.GetCleanerPeriod() != CDefaultCleanerPeriod {
		t.Fatal("invalid default cleaner period")
	}
	if sett.GetFinderPeriod() != CDefaultFinderPeriod {
		t.Fatal("invalid default finder period")
	}
	if sett.GetRegisterPeriod() != CDefaultRegisterPeriod {
		t.Fatal("invalid default register period")
	}
	if sett.GetKeepAlivePeriod() != CDefaultKeepAlivePeriod {
		t.Fatal("invalid default keep-alive period")
	}

	custom := NewSettings(&SSettings{
		FServeSettings: &SServeSettings{
			FAddress:               "127.0.0.1:12345",
			FBootstrapAddrsEnabled: true,
			FBootstrapAddrs:        []string{"127.0.0.1:54321"},
			FRegisterPeriod:        2 * time.Second,
			FFinderPeriod:          3 * time.Second,
			FCleanerPeriod:         4 * time.Second,
			FKeepAlivePeriod:       5 * time.Second,
		},
	})
	if custom.GetAddress() != "127.0.0.1:12345" ||
		!custom.GetBootstrapAddrsEnabled() ||
		len(custom.GetBootstrapAddrs()) != 1 ||
		custom.GetRegisterPeriod() != 2*time.Second ||
		custom.GetFinderPeriod() != 3*time.Second ||
		custom.GetCleanerPeriod() != 4*time.Second ||
		custom.GetKeepAlivePeriod() != 5*time.Second {
		t.Fatal("custom settings mismatch")
	}
}

func TestPanicInvalidMessageSize(t *testing.T) {
	t.Parallel()

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic when message_size_bytes > CLimitMessageSizeBytes")
		}
	}()

	_ = NewUDPDHTAdapter(
		NewSettings(&SSettings{
			FAdapterSettings: adapters.NewSettings(&adapters.SSettings{
				FMessageSizeBytes: CLimitMessageSizeBytes + 1,
			}),
		}),
		cache.NewLRUCache(16),
		func() []string { return nil },
	)
}

func TestTTLPeerStore(t *testing.T) {
	t.Parallel()

	store := newTTLPeerStore(80*time.Millisecond, 20*time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() { _ = store.Run(ctx) }()

	var ih [20]byte
	copy(ih[:], []byte("01234567890123456789"))

	if peers := store.GetPeers(ih); len(peers) != 0 {
		t.Fatal("expected empty peers initially")
	}

	peer := krpc.NodeAddr{IP: net.ParseIP("127.0.0.1"), Port: 9001}
	store.AddPeer(ih, peer)

	peers := store.GetPeers(ih)
	if len(peers) != 1 || peers[0].String() != "127.0.0.1:9001" {
		t.Fatalf("unexpected peers: %v", peers)
	}

	time.Sleep(150 * time.Millisecond)

	if peers := store.GetPeers(ih); len(peers) != 0 {
		t.Fatalf("expected peer to be evicted, got: %v", peers)
	}
}

func TestMuxPacketConn(t *testing.T) {
	t.Parallel()

	rawSrv, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	mux := newMuxPacketConn(rawSrv)

	done := make(chan struct{})
	go func() {
		_ = mux.run()
		close(done)
	}()

	client, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()

	srvAddr := rawSrv.LocalAddr()

	// 1. P2P-пакет (cWriteMagicByte = 0xFF) должен попадать в p2pIncoming без префикса
	p2pPayload := []byte("hello-p2p")
	if _, err := client.WriteTo(append([]byte{cWriteMagicByte}, p2pPayload...), srvAddr); err != nil {
		t.Fatal(err)
	}
	select {
	case pkt := <-mux.p2pIncoming:
		if !bytes.Equal(pkt.data, p2pPayload) {
			t.Fatalf("unexpected p2p payload: %q", pkt.data)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for p2p packet")
	}

	// 2. DHT bencode-пакет (cBtDHTMagicByte = 'd') должен попадать в dhtIncoming целиком
	dhtSub := &dhtSubConn{mux: mux}
	dhtPayload := []byte("d1:ad2:id20:abcdefghij0123456789e1:q4:ping1:t2:aa1:y1:qe")
	if _, err := client.WriteTo(dhtPayload, srvAddr); err != nil {
		t.Fatal(err)
	}

	buf := make([]byte, 256)
	n, _, err := dhtSub.ReadFrom(buf)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf[:n], dhtPayload) {
		t.Fatalf("unexpected dht payload: %q", buf[:n])
	}

	// 3. Keep-alive (0xFE) и неизвестные префиксы должны молча игнорироваться
	_, _ = client.WriteTo([]byte{cAliveMagicByte, 1}, srvAddr)
	_, _ = client.WriteTo([]byte{0x01, 2, 3}, srvAddr)

	select {
	case pkt := <-mux.p2pIncoming:
		t.Fatalf("unexpected p2p packet: %v", pkt.data)
	case <-time.After(50 * time.Millisecond):
	}

	_ = mux.Close()
	<-done

	// После закрытия dhtSubConn.ReadFrom должен возвращать io.EOF
	if _, _, err := dhtSub.ReadFrom(buf); err == nil {
		t.Fatal("expected error reading from closed dhtSubConn")
	}
}

func TestUDPDHTAdapterUnit(t *testing.T) {
	t.Parallel()

	adapterSettings := adapters.NewSettings(&adapters.SSettings{
		FMessageSizeBytes: 128,
		FWorkSizeBits:     0,
		FNetworkKey:       "test-unit",
	})

	adapter := NewUDPDHTAdapter(
		NewSettings(&SSettings{
			FAdapterSettings: adapterSettings,
			FServeSettings: &SServeSettings{
				FAddress:               "127.0.0.1:0",
				FBootstrapAddrsEnabled: true,
				FBootstrapAddrs:        nil,
				FRegisterPeriod:        time.Hour,
				FFinderPeriod:          time.Hour,
				FCleanerPeriod:         time.Hour,
				FKeepAlivePeriod:       time.Hour,
			},
		}),
		cache.NewLRUCache(32),
		func() []string { return nil },
	).WithLogger("TST", logger.NewLogger(
		logger.NewSettings(&logger.SSettings{}),
		func(_ logger.ILogArg) string { return "" },
	))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// До запуска Run Produce должен возвращать ErrNotInitialized
	validMsg := newTestLayer1Message(adapterSettings, 128-layer1.CMessageHeadSize)
	if err := adapter.Produce(ctx, validMsg); err != ErrNotInitialized { //nolint:err113,errorlint
		t.Fatalf("expected ErrNotInitialized, got: %v", err)
	}

	// Некорректный размер сообщения отклоняется сразу
	invalidMsg := newTestLayer1Message(adapterSettings, 10)
	if err := adapter.Produce(ctx, invalidMsg); err != ErrInvalidMessageSize { //nolint:err113,errorlint
		t.Fatalf("expected ErrInvalidMessageSize, got: %v", err)
	}

	runErr := make(chan error, 1)
	go func() { runErr <- adapter.Run(ctx) }()
	time.Sleep(100 * time.Millisecond)

	// Повторный запуск уже работающего адаптера должен вернуть ошибку
	if err := adapter.Run(ctx); err == nil {
		t.Fatal("expected error on double Run")
	}

	// Без известных пиров Produce должен возвращать ErrNoConnections
	if err := adapter.Produce(ctx, validMsg); err != ErrNoConnections { //nolint:err113,errorlint
		t.Fatalf("expected ErrNoConnections, got: %v", err)
	}

	// Проверка GetOnlines / DelOnline
	impl := adapter.(*sUDPDHTAdapter)
	impl.fMutex.Lock()
	impl.fKnownPeers["127.0.0.1:44444"] = &sKnownPeer{
		fAddr: &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 44444},
		fTime: time.Now(),
	}
	impl.fMutex.Unlock()

	onlines := adapter.GetOnlines()
	if len(onlines) != 1 || onlines[0] != "127.0.0.1:44444" {
		t.Fatalf("unexpected onlines: %v", onlines)
	}
	if adapter.DelOnline("127.0.0.1:99999") {
		t.Fatal("expected false when deleting unknown peer")
	}
	if !adapter.DelOnline("127.0.0.1:44444") {
		t.Fatal("expected true when deleting known peer")
	}
	if len(adapter.GetOnlines()) != 0 {
		t.Fatal("expected empty onlines after deletion")
	}

	cancel()
	<-runErr
}

// newLocalBootstrapNode создаёт локальный DHT-узел на 127.0.0.1:0 с валидным
// BEP-42 NodeID (требуется, так как адаптер запускает dht с NoSecurity = false).
func newLocalBootstrapNode(t *testing.T, peers []string) (*dht.Server, string) { //nolint:unparam
	t.Helper()

	conn, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	var nodeID krpc.ID
	if _, err := io.ReadFull(rand.Reader, nodeID[:]); err != nil {
		t.Fatal(err)
	}
	dht.SecureNodeId(&nodeID, net.ParseIP("127.0.0.1"))

	cfg := dht.NewDefaultServerConfig()
	cfg.Conn = conn
	cfg.NodeId = nodeID
	cfg.NoSecurity = false
	cfg.PeerStore = newTTLPeerStore(5*time.Minute, time.Minute)
	cfg.StartingNodes = func() ([]dht.Addr, error) {
		if len(peers) == 0 {
			return nil, nil
		}
		return dht.ResolveHostPorts(peers)
	}

	srv, err := dht.NewServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Close)

	return srv, conn.LocalAddr().String()
}

func TestUDPDHTAdapterLocalExchange(t *testing.T) {
	t.Parallel()

	// Поднимаем два связанных локальных bootstrap-узла на 127.0.0.1
	_, bootAddr1 := newLocalBootstrapNode(t, nil)
	_, bootAddr2 := newLocalBootstrapNode(t, []string{bootAddr1})
	bootstrapAddrs := []string{bootAddr1, bootAddr2}

	const msgSize = 128
	adapterSettings := adapters.NewSettings(&adapters.SSettings{
		FMessageSizeBytes: msgSize,
		FWorkSizeBits:     0,
		FNetworkKey:       "local-dht-net",
	})

	conns := []string{"shared-room-key"}
	newLocalAdapter := func() IUDPDHTAdapter {
		return NewUDPDHTAdapter(
			NewSettings(&SSettings{
				FAdapterSettings: adapterSettings,
				FServeSettings: &SServeSettings{
					FAddress:               "127.0.0.1:0",
					FBootstrapAddrsEnabled: true,
					FBootstrapAddrs:        bootstrapAddrs,
					FRegisterPeriod:        300 * time.Millisecond,
					FFinderPeriod:          300 * time.Millisecond,
					FCleanerPeriod:         time.Minute,
					FKeepAlivePeriod:       200 * time.Millisecond,
				},
			}),
			cache.NewLRUCache(64),
			func() []string { return conns },
		)
	}

	nodeA := newLocalAdapter()
	nodeB := newLocalAdapter()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	go func() { _ = nodeA.Run(ctx) }()
	go func() { _ = nodeB.Run(ctx) }()
	// Ожидаем, пока nodeA и nodeB найдут друг друга через локальный DHT
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if len(nodeA.GetOnlines()) > 0 && len(nodeB.GetOnlines()) > 0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if len(nodeA.GetOnlines()) == 0 || len(nodeB.GetOnlines()) == 0 {
		t.Fatalf("peers did not discover each other via local DHT (A=%v, B=%v)", nodeA.GetOnlines(), nodeB.GetOnlines())
	}
	// Отправляем сообщение от nodeA к nodeB
	msgFromA := newTestLayer1Message(adapterSettings, msgSize-layer1.CMessageHeadSize)
	if err := nodeA.Produce(ctx, msgFromA); err != nil {
		t.Fatalf("nodeA Produce failed: %v", err)
	}
	recvOnB, err := nodeB.Consume(ctx)
	if err != nil {
		t.Fatalf("nodeB Consume failed: %v", err)
	}
	if !bytes.Equal(recvOnB.GetHash(), msgFromA.GetHash()) {
		t.Fatal("message hash mismatch on nodeB")
	}
	// Отправляем ответное сообщение от nodeB к nodeA
	msgFromB := newTestLayer1Message(adapterSettings, msgSize-layer1.CMessageHeadSize)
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
}
func newTestLayer1Message(adapterSettings adapters.ISettings, payloadSize uint64) layer1.IMessage {
	return layer1.NewMessage(
		layer1.NewConstructSettings(&layer1.SConstructSettings{
			ISettings: adapterSettings,
		}),
		random.NewRandom().GetBytes(payloadSize),
	)
}
