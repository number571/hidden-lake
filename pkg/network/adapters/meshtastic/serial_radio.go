package meshtastic

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/number571/go-peer/pkg/crypto/random"
	pb "github.com/number571/hidden-lake/internal/adapters/meshtastic/pkg/pb/meshtastic"
	"github.com/number571/hidden-lake/internal/utils/funcs"
	"go.bug.st/serial"
	"google.golang.org/protobuf/proto"
)

const (
	cStartByte1    = 0xC3
	cStartByte2    = 0x94
	cMaxPacketSize = 512
	cBroadcastAddr = 0xFFFFFFFF
)

type serialRadio struct {
	mu      sync.RWMutex
	port    io.ReadWriteCloser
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
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		port, err := openSerialPort(ctx, devPath, mode)
		if err != nil {
			_ = funcs.SleepWithContext(ctx, time.Second)
			continue
		}
		return &serialRadio{port: port, devPath: devPath}, nil
	}
}

func openSerialPort(ctx context.Context, devPath string, mode *serial.Mode) (serial.Port, error) {
	port, err := serial.Open(devPath, mode)
	if err != nil {
		return nil, fmt.Errorf("open port %s: %w", devPath, err)
	}

	// On ESP32 boards (Heltec, T-Beam), opening the port may cause the controller to reboot
	// due to the DTR/RTS lines being toggled. Give the board 2 seconds to start.
	// For nRF52 (RAK4631), explicitly enable DTR, otherwise the board will not transmit data to the USB CDC:
	_ = port.SetDTR(true)
	if err := funcs.SleepWithContext(ctx, 2*time.Second); err != nil {
		return nil, errors.Join(err, port.Close())
	}

	// Send a wake-up sequence (32 bytes 0xC3) to switch the serial interface from text log mode to Protobuf frame reception mode.
	wakeUp := make([]byte, 32)
	for i := range wakeUp {
		wakeUp[i] = cStartByte1
	}
	if _, err := port.Write(wakeUp); err != nil {
		return nil, errors.Join(err, port.Close())
	}

	if err := funcs.SleepWithContext(ctx, 100*time.Millisecond); err != nil {
		return nil, errors.Join(err, port.Close())
	}

	startPack := &pb.ToRadio{
		PayloadVariant: &pb.ToRadio_WantConfigId{
			WantConfigId: uint32(random.NewRandom().GetUint64()), //nolint:gosec
		},
	}

	// no need mutex on initialize
	if err := sendProto(port, startPack); err != nil {
		return nil, errors.Join(err, port.Close())
	}

	return port, nil
}

func (r *serialRadio) reopen(pCtx context.Context, pTimeout time.Duration) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.port != nil {
		_ = r.port.Close()
	}

	ctx, cancel := context.WithTimeout(pCtx, pTimeout)
	defer cancel()

	serialRadio, err := openSerialRadio(ctx, r.devPath)
	if err != nil {
		return err
	}

	r.port = serialRadio.port
	return nil
}

func (r *serialRadio) close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.port == nil {
		return nil
	}

	return r.port.Close()
}

func (r *serialRadio) send(channel uint8, body []byte) error {
	if !r.ready() {
		return ErrSerialNotInitialized
	}

	pack := &pb.ToRadio{
		PayloadVariant: &pb.ToRadio_Packet{
			Packet: &pb.MeshPacket{
				To:      cBroadcastAddr,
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

	r.mu.Lock()
	defer r.mu.Unlock()

	return sendProto(r.port, pack)
}

func (r *serialRadio) read(channel uint8) ([]byte, error) {
	if !r.ready() {
		return nil, ErrSerialNotInitialized
	}

	buf := make([]byte, 1)
	for {
		if _, err := io.ReadFull(r.port, buf); err != nil {
			return nil, err
		}
		if buf[0] != cStartByte2 {
			continue
		}

		if _, err := io.ReadFull(r.port, buf); err != nil {
			return nil, err
		}
		if buf[0] != cStartByte1 {
			continue
		}

		lenBuf := make([]byte, 2)
		if _, err := io.ReadFull(r.port, lenBuf); err != nil {
			return nil, err
		}
		length := binary.BigEndian.Uint16(lenBuf)
		if length == 0 || length > cMaxPacketSize {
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

func (r *serialRadio) ready() bool {
	var (
		retries = 5
		hasLock = false
	)
	for ; retries > 0; retries-- {
		if ok := r.mu.TryRLock(); ok {
			defer r.mu.RUnlock()
			hasLock = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !hasLock {
		return false
	}
	return r.port != nil
}

func sendProto(port io.ReadWriteCloser, msg *pb.ToRadio) error {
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
