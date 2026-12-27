package meshtastic

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/go-peer/pkg/storage/cache"
	pb "github.com/number571/hidden-lake/internal/adapters/meshtastic/pkg/pb/meshtastic"
	"github.com/number571/hidden-lake/pkg/network/adapters"
	"google.golang.org/protobuf/proto"
)

func TestPanicMeshtasticAdapter(t *testing.T) {
	t.Parallel()

	for i := 0; i < 2; i++ {
		testPanicMeshtasticAdapter(t, i)
	}
}

func testPanicMeshtasticAdapter(t *testing.T, n int) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("nothing panics")
		}
	}()
	switch n {
	case 0:
		_ = NewMeshtasticAdapter(
			NewSettings(&SSettings{
				FAdapterSettings: adapters.NewSettings(&adapters.SSettings{
					FMessageSizeBytes: 4096,
				}),
			}),
			cache.NewLRUCache(16),
		)
	case 1:
		_ = NewMeshtasticAdapter(
			NewSettings(&SSettings{
				FAdapterSettings: adapters.NewSettings(&adapters.SSettings{
					FMessageSizeBytes: CLimitMessageSizeBytes,
					FWorkSizeBits:     1,
				}),
			}),
			cache.NewLRUCache(16),
		)
	}
}

func TestError(t *testing.T) {
	t.Parallel()

	str := "value"
	err := &SError{str}
	if err.Error() != errPrefix+str {
		t.Fatal("incorrect err.Error()")
	}
}

func TestMeshtasticAdapterConfiguration(t *testing.T) {
	t.Parallel()

	_ = NewSettings(nil)

	adapterSettings := adapters.NewSettings(&adapters.SSettings{
		FMessageSizeBytes: CLimitMessageSizeBytes,
		FWorkSizeBits:     0,
		FNetworkKey:       "",
	})

	settings := NewSettings(&SSettings{
		FAdapterSettings: adapterSettings,
		FServeSettings: &SServeSettings{
			FConnection:   "/dev/ttyUSB0",
			FMaxDelayTime: 100 * time.Millisecond,
		},
	})

	meshtasticAdapter := NewMeshtasticAdapter(
		settings,
		cache.NewLRUCache(16),
	)

	if settings.GetConnection() != "/dev/ttyUSB0" {
		t.Fatal("got invalid devpath")
	}
	if settings.GetMaxDelayTime() != 100*time.Millisecond {
		t.Fatal("got invalid max_delay_time")
	}

	ctx := context.Background()
	msg := layer1.NewMessage(
		layer1.NewConstructSettings(&layer1.SConstructSettings{
			ISettings: adapterSettings,
		}),
		random.NewRandom().GetBytes(CLimitMessageSizeBytes),
	)
	if err := meshtasticAdapter.Produce(ctx, msg); err == nil {
		t.Fatal("success produce message to undefined service (1)")
	}

	msg2 := layer1.NewMessage(
		layer1.NewConstructSettings(&layer1.SConstructSettings{
			ISettings: adapterSettings,
		}),
		[]byte{1},
	)
	if err := meshtasticAdapter.Produce(ctx, msg2); err == nil {
		t.Fatal("success produce message with invalid size")
	}

	ctx1, cancel1 := context.WithCancel(ctx)
	cancel1()

	if _, err := meshtasticAdapter.Consume(ctx1); err == nil {
		t.Fatal("success consume message with closed context")
	}

	_meshtasticAdapter := meshtasticAdapter.(*sMeshtasticAdapter)

	for range netMessageChanSize {
		if ok := _meshtasticAdapter.pushMessageToChan(msg); !ok {
			t.Fatal("failed push message to chan")
		}
	}

	if ok := _meshtasticAdapter.pushMessageToChan(msg); ok {
		t.Fatal("success push message to overflow chan")
	}
	if _, err := meshtasticAdapter.Consume(ctx); err != nil {
		t.Fatal(err)
	}

	if err := _meshtasticAdapter.runSerialListener(ctx1); err == nil {
		t.Fatal("success run subscriber with canceled context")
	}

	canceled2 := make(chan struct{})
	ctx2, cancel2 := context.WithCancel(ctx)
	go func() {
		_ = _meshtasticAdapter.runSerialListener(ctx2)
		canceled2 <- struct{}{}
	}()

	time.Sleep(time.Second)
	cancel2()
	<-canceled2
}

func TestMeshtasticAdapterFullCoverage(t *testing.T) {
	t.Parallel()

	adapterSettings := adapters.NewSettings(&adapters.SSettings{
		FMessageSizeBytes: CLimitMessageSizeBytes,
		FWorkSizeBits:     0,
		FNetworkKey:       "mesh-cov",
	})

	noopLogger := logger.NewLogger(
		logger.NewSettings(&logger.SSettings{}),
		func(_ logger.ILogArg) string { return "" },
	)

	// 1. Тест Run() и WithLogger()
	adapter := NewMeshtasticAdapter(
		NewSettings(&SSettings{
			FAdapterSettings: adapterSettings,
			FServeSettings: &SServeSettings{
				FConnection:   "/dev/nonexistent-meshtastic-device@2",
				FMaxDelayTime: 20 * time.Millisecond,
			},
		}),
		cache.NewLRUCache(32),
	).WithLogger("MESH", noopLogger)

	impl := adapter.(*sMeshtasticAdapter)
	if impl.fChannel != 2 {
		t.Fatalf("expected channel 2, got %d", impl.fChannel)
	}

	runCtx, runCancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() {
		runDone <- adapter.Run(runCtx)
	}()
	time.Sleep(50 * time.Millisecond)
	runCancel()
	if err := <-runDone; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled from Run, got %v", err)
	}

	// 2. Успешный Produce с задержкой и отмена контекста во время задержки
	prodAdapter := NewMeshtasticAdapter(
		NewSettings(&SSettings{
			FAdapterSettings: adapterSettings,
			FServeSettings: &SServeSettings{
				FConnection:   "/dev/ttyUSB0@2",
				FMaxDelayTime: 20 * time.Millisecond,
			},
		}),
		cache.NewLRUCache(32),
	).WithLogger("MESH", noopLogger).(*sMeshtasticAdapter)

	prodAdapter.fSerialRadio.mu.Lock()
	prodAdapter.fSerialRadio.port = &blockingPipeRWC{buf: new(bytes.Buffer)}
	prodAdapter.fSerialRadio.mu.Unlock()

	msg := layer1.NewMessage(
		layer1.NewConstructSettings(&layer1.SConstructSettings{
			ISettings: adapterSettings,
		}),
		random.NewRandom().GetBytes(CLimitMessageSizeBytes-layer1.CMessageHeadSize),
	)

	if err := prodAdapter.Produce(context.Background(), msg); err != nil {
		t.Fatalf("expected nil on valid Produce, got %v", err)
	}

	// Отмена контекста во время ожидания MaxDelayTime
	delayAdapter := NewMeshtasticAdapter(
		NewSettings(&SSettings{
			FAdapterSettings: adapterSettings,
			FServeSettings: &SServeSettings{
				FConnection:   "/dev/ttyUSB0@0",
				FMaxDelayTime: 5 * time.Second,
			},
		}),
		cache.NewLRUCache(8),
	)
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := delayAdapter.Produce(cancelCtx, msg); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled during Produce delay, got %v", err)
	}

	// 3. Тест runSerialListener: неверный размер пакета, дубликат в кэше, переполнение канала
	pipe := newSyncPipeRWC()
	listenerAdapter := NewMeshtasticAdapter(
		NewSettings(&SSettings{
			FAdapterSettings: adapterSettings,
			FServeSettings: &SServeSettings{
				FConnection:   "/dev/ttyUSB0@0",
				FMaxDelayTime: time.Millisecond,
			},
		}),
		cache.NewLRUCache(32),
	).WithLogger("MESH", noopLogger).(*sMeshtasticAdapter)
	listenerAdapter.fSerialRadio.port = pipe

	lCtx, lCancel := context.WithCancel(context.Background())
	defer lCancel()

	lDone := make(chan error, 1)
	go func() {
		lDone <- listenerAdapter.runSerialListener(lCtx)
	}()

	writeFromRadio := func(fr *pb.FromRadio) {
		if err := tSendProto(pipe, fr); err != nil {
			t.Fatal(err)
		}
	}

	// 3a. Мусорные байты, неверная длина (0 и > cMaxPacketSize), битый protobuf, не тот вариант FromRadio, не тот Portnum
	_, _ = pipe.Write([]byte{0x00, cStartByte2, 0x00})                                // сбой на втором стартовом байте
	_, _ = pipe.Write([]byte{cStartByte2, cStartByte1, 0x00, 0x00})                   // length == 0
	_, _ = pipe.Write([]byte{cStartByte2, cStartByte1, 0x03, 0x00})                   // length == 768 > 512
	_, _ = pipe.Write([]byte{cStartByte2, cStartByte1, 0x00, 0x03, 0xFF, 0xFF, 0xFF}) // invalid proto

	// FromRadio с вариантом MyInfo (не Packet)
	writeFromRadio(&pb.FromRadio{
		PayloadVariant: &pb.FromRadio_MyInfo{
			MyInfo: &pb.MyNodeInfo{MyNodeNum: 1},
		},
	})

	// FromRadio с неверным Portnum (TEXT_MESSAGE_APP вместо PRIVATE_APP)
	writeFromRadio(&pb.FromRadio{
		PayloadVariant: &pb.FromRadio_Packet{
			Packet: &pb.MeshPacket{
				Channel: 0,
				PayloadVariant: &pb.MeshPacket_Decoded{
					Decoded: &pb.Data{
						Portnum: pb.PortNum_TEXT_MESSAGE_APP,
						Payload: make([]byte, CLimitMessageSizeBytes),
					},
				},
			},
		},
	})

	// 3b. Пакет с некорректной длиной полезной нагрузки (!= msgSize) -> игнорируется
	writeFromRadio(&pb.FromRadio{
		PayloadVariant: &pb.FromRadio_Packet{
			Packet: &pb.MeshPacket{
				Channel: 0,
				PayloadVariant: &pb.MeshPacket_Decoded{
					Decoded: &pb.Data{
						Portnum: pb.PortNum_PRIVATE_APP,
						Payload: []byte("short-payload"),
					},
				},
			},
		},
	})

	// 3c. Валидный пакет -> должен попасть в Consume
	validPayload := random.NewRandom().GetBytes(CLimitMessageSizeBytes)
	validPacket := &pb.FromRadio{
		PayloadVariant: &pb.FromRadio_Packet{
			Packet: &pb.MeshPacket{
				Channel: 0,
				PayloadVariant: &pb.MeshPacket_Decoded{
					Decoded: &pb.Data{
						Portnum: pb.PortNum_PRIVATE_APP,
						Payload: validPayload,
					},
				},
			},
		},
	}
	writeFromRadio(validPacket)

	gotMsg, err := listenerAdapter.Consume(lCtx)
	if err != nil {
		t.Fatalf("Consume failed: %v", err)
	}
	if !bytes.Equal(gotMsg.GetBody(), validPayload) {
		t.Fatal("consumed payload mismatch")
	}

	// 3d. Дубликат того же пакета -> отбрасывается через fCache (CLogInfoExist)
	writeFromRadio(validPacket)
	time.Sleep(50 * time.Millisecond)

	// 3e. Переполнение канала fNetMsgChan при приёме нового уникального пакета
	for range netMessageChanSize {
		m := layer1.NewMessage(
			layer1.NewConstructSettings(&layer1.SConstructSettings{ISettings: adapterSettings}),
			random.NewRandom().GetBytes(CLimitMessageSizeBytes),
		)
		listenerAdapter.pushMessageToChan(m)
	}
	overflowPayload := random.NewRandom().GetBytes(CLimitMessageSizeBytes)
	writeFromRadio(&pb.FromRadio{
		PayloadVariant: &pb.FromRadio_Packet{
			Packet: &pb.MeshPacket{
				Channel: 0,
				PayloadVariant: &pb.MeshPacket_Decoded{
					Decoded: &pb.Data{
						Portnum: pb.PortNum_PRIVATE_APP,
						Payload: overflowPayload,
					},
				},
			},
		},
	})
	time.Sleep(50 * time.Millisecond)

	lCancel()
	_ = pipe.Close()
	<-lDone
}

func TestSerialRadioEdgeCases(t *testing.T) {
	t.Parallel()

	// 1. openSerialRadio с отменённым контекстом
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := openSerialRadio(canceledCtx, "/dev/nonexistent"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	// 2. openSerialRadio с таймаутом (проход по циклу неудачного открытия порта и SleepWithContext)
	shortCtx, shortCancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer shortCancel()
	if _, err := openSerialRadio(shortCtx, "/dev/nonexistent-port-12345"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}

	// 3. Ошибки записи в sendProto (на заголовке и на теле)
	pack := &pb.ToRadio{
		PayloadVariant: &pb.ToRadio_WantConfigId{WantConfigId: 1},
	}
	if err := sendProto(&failAfterNWritesRWC{failOnWrite: 1}, pack); err == nil {
		t.Fatal("expected error when writing header fails")
	}
	if err := sendProto(&failAfterNWritesRWC{failOnWrite: 2}, pack); err == nil {
		t.Fatal("expected error when writing payload fails")
	}

	// 4. Ошибки io.ReadFull на каждом этапе чтения фрейма в read()
	sr := &serialRadio{}
	// EOF на 2-м стартовом байте
	sr.port = &blockingPipeRWC{buf: bytes.NewBuffer([]byte{cStartByte2})}
	if _, err := sr.read(0); err == nil {
		t.Fatal("expected EOF on second start byte")
	}
	// EOF на чтении длины
	sr.port = &blockingPipeRWC{buf: bytes.NewBuffer([]byte{cStartByte2, cStartByte1, 0x00})}
	if _, err := sr.read(0); err == nil {
		t.Fatal("expected EOF on length bytes")
	}
	// EOF на чтении payload
	hdr := []byte{cStartByte2, cStartByte1, 0x00, 0x10}
	sr.port = &blockingPipeRWC{buf: bytes.NewBuffer(append(hdr, 0x01, 0x02))}
	if _, err := sr.read(0); err == nil {
		t.Fatal("expected EOF on payload bytes")
	}
}

// blockingPipeRWC — неблокирующий буфер для одиночных операций Read/Write
type blockingPipeRWC struct {
	mu     sync.Mutex
	buf    *bytes.Buffer
	closed bool
}

func (p *blockingPipeRWC) Read(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return 0, io.ErrClosedPipe
	}
	return p.buf.Read(b)
}

func (p *blockingPipeRWC) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return 0, io.ErrClosedPipe
	}
	return p.buf.Write(b)
}

func (p *blockingPipeRWC) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
	return nil
}

// syncPipeRWC — потокобезопасный канал-пайп, который блокирует Read до появления данных или Close()
type syncPipeRWC struct {
	r *io.PipeReader
	w *io.PipeWriter
}

func newSyncPipeRWC() *syncPipeRWC {
	r, w := io.Pipe()
	return &syncPipeRWC{r: r, w: w}
}

func (p *syncPipeRWC) Read(b []byte) (int, error)  { return p.r.Read(b) }
func (p *syncPipeRWC) Write(b []byte) (int, error) { return p.w.Write(b) }
func (p *syncPipeRWC) Close() error {
	_ = p.w.Close()
	return p.r.Close()
}

type failAfterNWritesRWC struct {
	writes      int
	failOnWrite int
}

func (f *failAfterNWritesRWC) Read(_ []byte) (int, error) { return 0, io.EOF }
func (f *failAfterNWritesRWC) Write(b []byte) (int, error) {
	f.writes++
	if f.writes >= f.failOnWrite {
		return 0, errors.New("forced write error") //nolint:err113
	}
	return len(b), nil
}
func (f *failAfterNWritesRWC) Close() error { return nil }

var _ = binary.BigEndian
var _ = proto.Marshal
