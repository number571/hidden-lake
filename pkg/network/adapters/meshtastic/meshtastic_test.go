package meshtastic

import (
	"context"
	"testing"
	"time"

	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	"github.com/number571/go-peer/pkg/storage/cache"
	"github.com/number571/hidden-lake/pkg/network/adapters"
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

// func TestMeshtasticRunSerialListener(t *testing.T) {
// 	t.Parallel()

// 	_ = NewSettings(nil)

// 	adapterSettings := adapters.NewSettings(&adapters.SSettings{
// 		FMessageSizeBytes: CLimitMessageSizeBytes,
// 		FWorkSizeBits:     0,
// 		FNetworkKey:       "",
// 	})

// 	settings := NewSettings(&SSettings{
// 		FAdapterSettings: adapterSettings,
// 		FServeSettings: &SServeSettings{
// 			FAddress:      "/dev/ttyUSB0",
// 			FMaxDelayTime: 100 * time.Millisecond,
// 		},
// 	})

// 	meshtasticAdapter := NewMeshtasticAdapter(
// 		settings,
// 		cache.NewLRUCache(16),
// 	)

// 	_meshtasticAdapter := meshtasticAdapter.(*sMeshtasticAdapter)
// 	_meshtasticAdapter.fSerialRadio.port = &tsReadWriteCloser{}

// 	ctx, cancel := context.WithCancel(context.Background())
// 	defer cancel()

// 	go func() {
// 		_ = _meshtasticAdapter.runSerialListener(ctx)
// 	}()

// 	msg := []byte("hello, world!")
// 	_meshtasticAdapter.fSerialRadio.send(0, msg)
// }

// var (
// 	_ io.ReadWriteCloser = &tsReadWriteCloser{}
// )

// type tsReadWriteCloser struct {
// 	b []byte
// }

// func (p *tsReadWriteCloser) Read(b []byte) (n int, err error) {
// 	n = copy(b, p.b)
// 	p.b = p.b[n:]
// 	return n, nil
// }

// func (p *tsReadWriteCloser) Write(b []byte) (n int, err error) {
// 	p.b = append(p.b, b...)
// 	return len(b), nil
// }

// func (p *tsReadWriteCloser) Close() error {
// 	return nil
// }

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
			FAddress:      "/dev/ttyUSB0",
			FMaxDelayTime: 100 * time.Millisecond,
		},
	})

	meshtasticAdapter := NewMeshtasticAdapter(
		settings,
		cache.NewLRUCache(16),
	)

	if settings.GetAddress() != "/dev/ttyUSB0" {
		t.Fatal("got invalid devpath")
	}
	if settings.GetMaxDelayTime() != 100*time.Millisecond {
		t.Fatal("got invalid max_delay_time")
	}

	ctx := context.Background()
	msg := layer1.NewMessage(
		layer1.NewConstructSettings(&layer1.SConstructSettings{
			FSettings: adapterSettings,
		}),
		random.NewRandom().GetBytes(CLimitMessageSizeBytes),
	)
	if err := meshtasticAdapter.Produce(ctx, msg); err == nil {
		t.Fatal("success produce message to undefined service (1)")
	}

	msg2 := layer1.NewMessage(
		layer1.NewConstructSettings(&layer1.SConstructSettings{
			FSettings: adapterSettings,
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
