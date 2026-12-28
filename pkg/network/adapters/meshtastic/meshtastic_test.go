package meshtastic

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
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

func TestError(t *testing.T) {
	t.Parallel()

	str := "value"
	err := &SError{str}
	if err.Error() != errPrefix+str {
		t.Fatalf("incorrect err.Error(): got %q, want %q", err.Error(), errPrefix+str)
	}
}

func TestSettingsAndPanic(t *testing.T) {
	t.Parallel()

	// Проверка значений по умолчанию
	defSett := NewSettings(nil)
	if defSett.GetAdapterSettings().GetMessageSizeBytes() != CLimitMessageSizeBytes {
		t.Fatalf("unexpected default message size: %d", defSett.GetAdapterSettings().GetMessageSizeBytes())
	}
	if defSett.GetMaxDelayTime() != CDefaultMaxDelayTime {
		t.Fatalf("unexpected default max delay time: %v", defSett.GetMaxDelayTime())
	}
	if defSett.GetConnection() != "" {
		t.Fatalf("unexpected default connection: %q", defSett.GetConnection())
	}

	// Проверка паники при превышении максимального размера пакета Meshtastic
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic when message_size_bytes > CLimitMessageSizeBytes")
		}
	}()

	_ = NewMeshtasticAdapter(
		NewSettings(&SSettings{
			FAdapterSettings: adapters.NewSettings(&adapters.SSettings{
				FMessageSizeBytes: CLimitMessageSizeBytes + 1,
			}),
		}),
		cache.NewLRUCache(16),
	)
}

func TestMeshtasticAdapterProduceAndConsume(t *testing.T) {
	t.Parallel()

	adapterSettings := adapters.NewSettings(&adapters.SSettings{
		FMessageSizeBytes: CLimitMessageSizeBytes,
		FWorkSizeBits:     0,
		FNetworkKey:       "mesh-test-key",
	})

	noopLogger := logger.NewLogger(
		logger.NewSettings(&logger.SSettings{}),
		func(_ logger.ILogArg) string { return "" },
	)

	adapter := NewMeshtasticAdapter(
		NewSettings(&SSettings{
			FAdapterSettings: adapterSettings,
			FServeSettings: &SServeSettings{
				FConnection:   "/dev/ttyUSB0@3",
				FMaxDelayTime: 10 * time.Millisecond,
			},
		}),
		cache.NewLRUCache(32),
	).WithLogger("MESH", noopLogger)

	impl := adapter.(*sMeshtasticAdapter)
	if impl.fChannel != 3 {
		t.Fatalf("expected channel 3, got %d", impl.fChannel)
	}
	if impl.fSerialRadio.devPath != "/dev/ttyUSB0" {
		t.Fatalf("expected devPath /dev/ttyUSB0, got %q", impl.fSerialRadio.devPath)
	}

	ctx := context.Background()
	validMsg := newTestLayer1Message(adapterSettings, CLimitMessageSizeBytes-layer1.CMessageHeadSize)

	// 1. Produce при неинициализированном последовательном порте -> ErrBroadcastMessage
	if err := adapter.Produce(ctx, validMsg); !errors.Is(err, ErrBroadcastMessage) {
		t.Fatalf("expected ErrBroadcastMessage when port is nil, got: %v", err)
	}

	// 2. Produce с некорректным размером сообщения -> ErrInvalidMessageSize
	invalidSizeMsg := layer1.NewMessage(
		layer1.NewConstructSettings(&layer1.SConstructSettings{
			ISettings: adapterSettings,
		}),
		[]byte("too-short"),
	)
	if err := adapter.Produce(ctx, invalidSizeMsg); !errors.Is(err, ErrInvalidMessageSize) {
		t.Fatalf("expected ErrInvalidMessageSize, got: %v", err)
	}

	// 3. Отмена контекста во время ожидания MaxDelayTime
	delayAdapter := NewMeshtasticAdapter(
		NewSettings(&SSettings{
			FAdapterSettings: adapterSettings,
			FServeSettings: &SServeSettings{
				FConnection:   "/dev/ttyUSB0@0",
				FMaxDelayTime: 10 * time.Second,
			},
		}),
		cache.NewLRUCache(8),
	)
	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	if err := delayAdapter.Produce(canceledCtx, validMsg); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled during Produce delay, got: %v", err)
	}

	// 4. Успешный Produce с проверкой записанного protobuf-фрейма
	outBuf := &blockingPipeRWC{buf: new(bytes.Buffer)}
	impl.fSerialRadio.mu.Lock()
	impl.fSerialRadio.port = outBuf
	impl.fSerialRadio.mu.Unlock()

	if err := adapter.Produce(ctx, validMsg); err != nil {
		t.Fatalf("unexpected error on valid Produce: %v", err)
	}
	if outBuf.buf.Len() == 0 {
		t.Fatal("expected serialized protobuf frame written to serial port")
	}

	// 5. Consume при отменённом контексте -> context.Canceled
	if _, err := adapter.Consume(canceledCtx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled on Consume, got: %v", err)
	}

	// 6. Переполнение внутреннего канала сообщений fNetMsgChan
	for i := range netMessageChanSize {
		if !impl.pushMessageToChan(validMsg) {
			t.Fatalf("failed to push message %d into channel", i)
		}
	}
	if impl.pushMessageToChan(validMsg) {
		t.Fatal("expected false when channel is full")
	}

	gotMsg, err := adapter.Consume(ctx)
	if err != nil {
		t.Fatalf("unexpected Consume error: %v", err)
	}
	if !bytes.Equal(gotMsg.GetHash(), validMsg.GetHash()) {
		t.Fatal("consumed message hash mismatch")
	}
}

func TestMeshtasticAdapterSerialListenerAndRun(t *testing.T) {
	t.Parallel()

	adapterSettings := adapters.NewSettings(&adapters.SSettings{
		FMessageSizeBytes: CLimitMessageSizeBytes,
		FWorkSizeBits:     0,
		FNetworkKey:       "mesh-listener-net",
	})

	noopLogger := logger.NewLogger(
		logger.NewSettings(&logger.SSettings{}),
		func(_ logger.ILogArg) string { return "" },
	)

	// 1. Тест Run() с несуществующим устройством и отменой контекста
	runAdapter := NewMeshtasticAdapter(
		NewSettings(&SSettings{
			FAdapterSettings: adapterSettings,
			FServeSettings: &SServeSettings{
				FConnection:   "/dev/nonexistent-meshtastic-port@1",
				FMaxDelayTime: time.Millisecond,
			},
		}),
		cache.NewLRUCache(16),
	).WithLogger("MESH", noopLogger)

	runCtx, runCancel := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() {
		runDone <- runAdapter.Run(runCtx)
	}()
	time.Sleep(30 * time.Millisecond)
	runCancel()

	select {
	case err := <-runDone:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled from Run, got: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for Run to stop")
	}

	// 2. Полноценный поток приёма пакетов через syncPipeRWC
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

	writeFrame := func(fr *pb.FromRadio) {
		t.Helper()
		if err := writeFromRadioProto(pipe, fr); err != nil {
			t.Fatalf("failed to write test frame: %v", err)
		}
	}

	// Мусорные заголовки, некорректные длины и невалидный protobuf
	_, _ = pipe.Write([]byte{0x00, cStartByte2, 0x00})
	_, _ = pipe.Write([]byte{cStartByte2, cStartByte1, 0x00, 0x00})                   // length == 0
	_, _ = pipe.Write([]byte{cStartByte2, cStartByte1, 0x03, 0x00})                   // length == 768 > 512
	_, _ = pipe.Write([]byte{cStartByte2, cStartByte1, 0x00, 0x03, 0xFF, 0xFF, 0xFF}) // битый proto

	// Пакет не того типа (MyInfo)
	writeFrame(&pb.FromRadio{
		PayloadVariant: &pb.FromRadio_MyInfo{
			MyInfo: &pb.MyNodeInfo{MyNodeNum: 42},
		},
	})

	// Пакет с другого канала (channel = 5 != 0)
	writeFrame(&pb.FromRadio{
		PayloadVariant: &pb.FromRadio_Packet{
			Packet: &pb.MeshPacket{
				Channel: 5,
				PayloadVariant: &pb.MeshPacket_Decoded{
					Decoded: &pb.Data{
						Portnum: pb.PortNum_PRIVATE_APP,
						Payload: make([]byte, CLimitMessageSizeBytes),
					},
				},
			},
		},
	})

	// Пакет с другим Portnum (TEXT_MESSAGE_APP)
	writeFrame(&pb.FromRadio{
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

	// Пакет с неверной длиной полезной нагрузки (!= msgSize)
	writeFrame(&pb.FromRadio{
		PayloadVariant: &pb.FromRadio_Packet{
			Packet: &pb.MeshPacket{
				Channel: 0,
				PayloadVariant: &pb.MeshPacket_Decoded{
					Decoded: &pb.Data{
						Portnum: pb.PortNum_PRIVATE_APP,
						Payload: []byte("invalid-len"),
					},
				},
			},
		},
	})

	// Пакет с валидной длиной, но невалидной структурой layer1.IMessage
	writeFrame(&pb.FromRadio{
		PayloadVariant: &pb.FromRadio_Packet{
			Packet: &pb.MeshPacket{
				Channel: 0,
				PayloadVariant: &pb.MeshPacket_Decoded{
					Decoded: &pb.Data{
						Portnum: pb.PortNum_PRIVATE_APP,
						Payload: random.NewRandom().GetBytes(CLimitMessageSizeBytes),
					},
				},
			},
		},
	})

	// Валидное сообщение layer1
	msg1 := newTestLayer1Message(adapterSettings, CLimitMessageSizeBytes-layer1.CMessageHeadSize)
	packet1 := &pb.FromRadio{
		PayloadVariant: &pb.FromRadio_Packet{
			Packet: &pb.MeshPacket{
				Channel: 0,
				PayloadVariant: &pb.MeshPacket_Decoded{
					Decoded: &pb.Data{
						Portnum: pb.PortNum_PRIVATE_APP,
						Payload: msg1.ToBytes(),
					},
				},
			},
		},
	}
	writeFrame(packet1)

	gotMsg1, err := listenerAdapter.Consume(lCtx)
	if err != nil {
		t.Fatalf("Consume failed: %v", err)
	}
	if !bytes.Equal(gotMsg1.GetHash(), msg1.GetHash()) {
		t.Fatal("consumed message hash mismatch")
	}

	// Повторная отправка packet1 (дубликат в fCache) + отправка уникального msg2
	// Поскольку packet1 отфильтруется кэшем, следующим из Consume выйдет именно msg2
	writeFrame(packet1)

	msg2 := newTestLayer1Message(adapterSettings, CLimitMessageSizeBytes-layer1.CMessageHeadSize)
	writeFrame(&pb.FromRadio{
		PayloadVariant: &pb.FromRadio_Packet{
			Packet: &pb.MeshPacket{
				Channel: 0,
				PayloadVariant: &pb.MeshPacket_Decoded{
					Decoded: &pb.Data{
						Portnum: pb.PortNum_PRIVATE_APP,
						Payload: msg2.ToBytes(),
					},
				},
			},
		},
	})
	gotMsg2, err := listenerAdapter.Consume(lCtx)
	if err != nil {
		t.Fatalf("Consume second message failed: %v", err)
	}
	if !bytes.Equal(gotMsg2.GetHash(), msg2.GetHash()) {
		t.Fatal("expected second unique message after duplicate was filtered")
	}
	// Переполнение очереди fNetMsgChan при приёме нового пакета
	for range netMessageChanSize {
		listenerAdapter.pushMessageToChan(newTestLayer1Message(adapterSettings, CLimitMessageSizeBytes-layer1.CMessageHeadSize))
	}
	msgOverflow := newTestLayer1Message(adapterSettings, CLimitMessageSizeBytes-layer1.CMessageHeadSize)
	writeFrame(&pb.FromRadio{
		PayloadVariant: &pb.FromRadio_Packet{
			Packet: &pb.MeshPacket{
				Channel: 0,
				PayloadVariant: &pb.MeshPacket_Decoded{
					Decoded: &pb.Data{
						Portnum: pb.PortNum_PRIVATE_APP,
						Payload: msgOverflow.ToBytes(),
					},
				},
			},
		},
	})
	time.Sleep(30 * time.Millisecond)
	lCancel()
	_ = pipe.Close()
	select {
	case err := <-lDone:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled from runSerialListener, got: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for runSerialListener to exit")
	}
}
func TestSerialRadioEdgeCases(t *testing.T) {
	t.Parallel()
	sr := &serialRadio{}
	// 1. Операции на неинициализированном serialRadio
	if _, err := sr.read(0); !errors.Is(err, ErrSerialNotInitialized) {
		t.Fatalf("expected ErrSerialNotInitialized on read, got: %v", err)
	}
	if err := sr.send(0, []byte("hello")); !errors.Is(err, ErrSerialNotInitialized) {
		t.Fatalf("expected ErrSerialNotInitialized on send, got: %v", err)
	}
	if err := sr.close(); err != nil {
		t.Fatalf("unexpected error closing nil port: %v", err)
	}
	// 2. Превышение максимального размера пакета при отправке (> 512 байт)
	sr.port = &blockingPipeRWC{buf: new(bytes.Buffer)}
	if err := sr.send(0, make([]byte, cMaxPacketSize+1)); err == nil {
		t.Fatal("expected error when payload exceeds cMaxPacketSize")
	}
	// 3. Ошибки записи в sendProto (на заголовке и на теле пакета)
	pack := &pb.ToRadio{
		PayloadVariant: &pb.ToRadio_WantConfigId{WantConfigId: 1},
	}
	if err := sendProto(&failAfterNWritesRWC{failOnWrite: 1}, pack); err == nil {
		t.Fatal("expected error when writing header fails")
	}
	if err := sendProto(&failAfterNWritesRWC{failOnWrite: 2}, pack); err == nil {
		t.Fatal("expected error when writing payload fails")
	}
	// 4. Ошибки io.ReadFull на каждом этапе разбора фрейма в read()
	sr.port = &blockingPipeRWC{buf: bytes.NewBuffer([]byte{cStartByte2})}
	if _, err := sr.read(0); err == nil {
		t.Fatal("expected EOF on second start byte")
	}
	sr.port = &blockingPipeRWC{buf: bytes.NewBuffer([]byte{cStartByte2, cStartByte1, 0x00})}
	if _, err := sr.read(0); err == nil {
		t.Fatal("expected EOF on length bytes")
	}
	hdr := []byte{cStartByte2, cStartByte1, 0x00, 0x10}
	sr.port = &blockingPipeRWC{buf: bytes.NewBuffer(append(hdr, 0x01, 0x02))}
	if _, err := sr.read(0); err == nil {
		t.Fatal("expected EOF on payload bytes")
	}
	// 5. openSerialRadio: отмена контекста и таймаут открытия порта
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := openSerialRadio(canceledCtx, "/dev/nonexistent"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got: %v", err)
	}
	shortCtx, shortCancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer shortCancel()
	if _, err := openSerialRadio(shortCtx, "/dev/nonexistent-port-12345"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got: %v", err)
	}
}
func newTestLayer1Message(adapterSettings adapters.ISettings, payloadSize uint64) layer1.IMessage { //nolint:unparam
	return layer1.NewMessage(
		layer1.NewConstructSettings(&layer1.SConstructSettings{
			ISettings: adapterSettings,
		}),
		random.NewRandom().GetBytes(payloadSize),
	)
}
func writeFromRadioProto(port io.Writer, msg *pb.FromRadio) error {
	payload, err := proto.Marshal(msg)
	if err != nil {
		return fmt.Errorf("serialize: %w", err)
	}
	if len(payload) > cMaxPacketSize {
		return fmt.Errorf("pack size (%d) > %d byte", len(payload), cMaxPacketSize) //nolint:err113
	}
	header := make([]byte, 4)
	header[0] = cStartByte2
	header[1] = cStartByte1
	binary.BigEndian.PutUint16(header[2:4], uint16(len(payload))) //nolint:gosec
	if _, err := port.Write(header); err != nil {
		return err
	}
	_, err = port.Write(payload)
	return err
}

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
