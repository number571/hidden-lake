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

	"github.com/number571/go-peer/pkg/storage/cache"
	pb "github.com/number571/hidden-lake/internal/adapters/meshtastic/pkg/pb/meshtastic"
	"github.com/number571/hidden-lake/pkg/network/adapters"
	"google.golang.org/protobuf/proto"
)

func TestSerialRadio(t *testing.T) {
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

	_meshtasticAdapter := meshtasticAdapter.(*sMeshtasticAdapter)

	msg := []byte("hello, world!")
	if _, err := _meshtasticAdapter.fSerialRadio.read(0); err == nil {
		t.Fatal("success read with not initialized port")
	}
	if err := _meshtasticAdapter.fSerialRadio.send(0, msg); err == nil {
		t.Fatal("success send with not initialized port")
	}
	_ = _meshtasticAdapter.fSerialRadio.close()

	_meshtasticAdapter.fSerialRadio.port = &tsReadWriteCloser{b: make([]byte, 0, 256)}

	if err := _meshtasticAdapter.fSerialRadio.send(0, msg); err != nil {
		t.Fatal(err)
	}
	if err := _meshtasticAdapter.fSerialRadio.send(0, make([]byte, cMaxPacketSize+1)); err == nil {
		t.Fatal("packet size > max")
	}

	fromRadioPack := &pb.FromRadio{
		PayloadVariant: &pb.FromRadio_Packet{
			Packet: &pb.MeshPacket{
				Channel: 0,
				PayloadVariant: &pb.MeshPacket_Decoded{
					Decoded: &pb.Data{
						Portnum: pb.PortNum_PRIVATE_APP,
						Payload: msg,
					},
				},
			},
		},
	}
	gotMsg, ok := _meshtasticAdapter.fSerialRadio.handlePacket(fromRadioPack, 0)
	if !ok {
		t.Fatal("failed handle packet")
	}
	if !bytes.Equal(msg, gotMsg) {
		t.Fatal("handle invalid message")
	}
	if _, ok := _meshtasticAdapter.fSerialRadio.handlePacket(fromRadioPack, 1); ok {
		t.Fatal("handle packet from another channel")
	}

	if err := tSendProto(_meshtasticAdapter.fSerialRadio.port, fromRadioPack); err != nil {
		t.Fatal(err)
	}
	gotMsg, err := _meshtasticAdapter.fSerialRadio.read(0)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(msg, gotMsg) {
		t.Fatal("read invalid message")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() { _ = _meshtasticAdapter.runSerialListener(ctx) }()

	msg1 := make([]byte, CLimitMessageSizeBytes)
	fromRadioPack1 := &pb.FromRadio{
		PayloadVariant: &pb.FromRadio_Packet{
			Packet: &pb.MeshPacket{
				Channel: 0,
				PayloadVariant: &pb.MeshPacket_Decoded{
					Decoded: &pb.Data{
						Portnum: pb.PortNum_PRIVATE_APP,
						Payload: msg1,
					},
				},
			},
		},
	}
	if err := tSendProto(_meshtasticAdapter.fSerialRadio.port, fromRadioPack1); err != nil {
		t.Fatal(err)
	}

	time.Sleep(time.Second / 2)
	cancel()

	ch := make(chan struct{})
	go func() {
		time.Sleep(time.Second)
		_ = _meshtasticAdapter.fSerialRadio.close()
		ch <- struct{}{}
	}()
	if _, err := _meshtasticAdapter.fSerialRadio.read(0); err != nil && !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	<-ch
}

func tSendProto(port io.ReadWriteCloser, msg *pb.FromRadio) error {
	payload, err := proto.Marshal(msg)
	if err != nil {
		return fmt.Errorf("serialize: %w", err)
	}
	if len(payload) > cMaxPacketSize {
		return fmt.Errorf("pack size (%d) > 512 byte", len(payload)) //nolint:err113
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

var (
	_ io.ReadWriteCloser = &tsReadWriteCloser{}
)

type tsReadWriteCloser struct {
	m sync.Mutex
	b []byte
	c bool
}

func (p *tsReadWriteCloser) Read(b []byte) (n int, err error) {
	p.m.Lock()
	defer p.m.Unlock()

	if p.c {
		return 0, io.ErrClosedPipe
	}

	n = copy(b, p.b)
	p.b = p.b[n:]

	return n, nil
}

func (p *tsReadWriteCloser) Write(b []byte) (n int, err error) {
	p.m.Lock()
	defer p.m.Unlock()

	if p.c {
		return 0, io.ErrClosedPipe
	}

	p.b = append(p.b, b...)
	return len(b), nil
}

func (p *tsReadWriteCloser) Close() error {
	p.c = true
	return nil
}
