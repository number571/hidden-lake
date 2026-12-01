package meshtastic

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/number571/go-peer/pkg/crypto/random"
	pb "github.com/number571/hidden-lake/internal/adapters/meshtastic/pkg/pb/meshtastic"
	"github.com/number571/hidden-lake/internal/utils/funcs"
	serial_utils "github.com/number571/hidden-lake/internal/utils/serial"
	"go.bug.st/serial"
	"google.golang.org/protobuf/proto"
)

const (
	startByte     = 0x94
	maxPacketSize = 512
	broadcastAddr = 0xFFFFFFFF
)

type serialRadio struct {
	mu      sync.Mutex
	port    serial.Port
	devPath string
}

func openSerialRadio(ctx context.Context, devPath string) (*serialRadio, error) {
	// Standart params for all Meshtastic boards (ESP32, nRF52, RP2040)
	mode := &serial.Mode{
		BaudRate: 115200,
		DataBits: 8,
		Parity:   serial.NoParity,
		StopBits: serial.OneStopBit,
	}
	rand := random.NewRandom()
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		port, err := serial_utils.OpenSerialPort(ctx, devPath, mode)
		if err != nil {
			_ = funcs.SleepWithContext(ctx, time.Second)
			continue
		}
		startPack := &pb.ToRadio{
			PayloadVariant: &pb.ToRadio_WantConfigId{
				WantConfigId: uint32(rand.GetUint64()), //nolint:gosec
			},
		}
		radio := &serialRadio{port: port, devPath: devPath}
		if err := radio.sendProto(startPack); err != nil {
			_ = radio.close()
			_ = funcs.SleepWithContext(ctx, time.Second)
			continue
		}
		return radio, nil
	}
}

func (r *serialRadio) reopen(ctx context.Context) error {
	defer func() { _ = funcs.SleepWithContext(ctx, time.Second) }()

	r.mu.Lock()
	defer r.mu.Unlock()

	_ = r.close()

	serialRadio, err := openSerialRadio(ctx, r.devPath)
	if err != nil {
		return err
	}
	r.port = serialRadio.port

	return nil
}

func (r *serialRadio) close() error {
	if r.port == nil {
		return nil
	}
	return r.port.Close()
}

func (r *serialRadio) send(channel uint8, body []byte) error {
	pack := &pb.ToRadio{
		PayloadVariant: &pb.ToRadio_Packet{
			Packet: &pb.MeshPacket{
				To:      broadcastAddr,
				Channel: uint32(channel),
				Id:      uint32(random.NewRandom().GetUint64()), //nolint:gosec
				WantAck: true,
				PayloadVariant: &pb.MeshPacket_Decoded{
					Decoded: &pb.Data{
						Portnum: pb.PortNum_PRIVATE_APP,
						Payload: body,
					},
				},
			},
		},
	}
	return r.sendProto(pack)
}

func (r *serialRadio) read(ctx context.Context, channel uint8) ([]byte, error) {
	if r.port == nil {
		return nil, ErrSerialNotInitialized
	}

	buf := make([]byte, 1)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if _, err := io.ReadFull(r.port, buf); err != nil {
			return nil, err
		}
		if buf[0] != startByte {
			continue
		}

		if _, err := io.ReadFull(r.port, buf); err != nil {
			return nil, err
		}
		if buf[0] != serial_utils.CStartByte {
			continue
		}

		lenBuf := make([]byte, 2)
		if _, err := io.ReadFull(r.port, lenBuf); err != nil {
			return nil, err
		}
		length := binary.BigEndian.Uint16(lenBuf)
		if length == 0 || length > maxPacketSize {
			continue
		}

		payload := make([]byte, length)
		if _, err := io.ReadFull(r.port, payload); err != nil {
			return nil, err
		}

		var fromRadio pb.FromRadio
		if err := proto.Unmarshal(payload, &fromRadio); err != nil {
			continue
		}

		b, ok := r.handlePacket(&fromRadio, channel)
		if ok {
			return b, nil
		}
	}
}

func (r *serialRadio) sendProto(msg *pb.ToRadio) error {
	if r.port == nil {
		return ErrSerialNotInitialized
	}

	payload, err := proto.Marshal(msg)
	if err != nil {
		return fmt.Errorf("serialize: %w", err)
	}
	if len(payload) > maxPacketSize {
		return fmt.Errorf("pack size (%d) > 512 byte", len(payload)) //nolint:err113
	}

	header := make([]byte, 4)
	header[0] = startByte
	header[1] = serial_utils.CStartByte
	binary.BigEndian.PutUint16(header[2:4], uint16(len(payload))) //nolint:gosec

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, err := r.port.Write(header); err != nil {
		return err
	}
	_, err = r.port.Write(payload)
	return err
}

func (r *serialRadio) handlePacket(msg *pb.FromRadio, channel uint8) ([]byte, bool) {
	switch v := msg.PayloadVariant.(type) { //nolint:gocritic
	// case *pb.FromRadio_MyInfo:
	// case *pb.FromRadio_ConfigCompleteId:
	case *pb.FromRadio_Packet:
		if v.Packet.Channel != uint32(channel) {
			return nil, false
		}
		if decoded, ok := v.Packet.PayloadVariant.(*pb.MeshPacket_Decoded); ok {
			if decoded.Decoded.Portnum == pb.PortNum_PRIVATE_APP {
				return decoded.Decoded.Payload, true
			}
		}
	}
	return nil, false
}
