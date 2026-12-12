package udpdht

import (
	"io"
	"net"
	"time"
)

const (
	cWriteMagicByte = 0xFF // Custom byte
	cAliveMagicByte = 0xFE // Custom byte
	cBtDHTMagicByte = 0x64 // BitTorrent DHT bencode byte
)

type incomingPacket struct {
	data []byte
	addr net.Addr
}

type muxPacketConn struct {
	net.PacketConn
	p2pIncoming chan incomingPacket
	dhtIncoming chan incomingPacket
}

type dhtSubConn struct {
	mux *muxPacketConn
}

func newMuxPacketConn(rawConn net.PacketConn) *muxPacketConn {
	return &muxPacketConn{
		PacketConn:  rawConn,
		p2pIncoming: make(chan incomingPacket, 128),
		dhtIncoming: make(chan incomingPacket, 256),
	}
}

func (m *muxPacketConn) run() error {
	defer func() {
		close(m.p2pIncoming)
		close(m.dhtIncoming)
	}()

	buf := make([]byte, 4096)
	for {
		n, addr, err := m.ReadFrom(buf)
		if err != nil {
			return err
		}
		if n == 0 {
			continue
		}

		data := make([]byte, n)
		copy(data, buf[:n])

		switch data[0] {
		case cWriteMagicByte:
			select {
			case m.p2pIncoming <- incomingPacket{data: data[1:], addr: addr}:
			default:
			}
		case cBtDHTMagicByte:
			select {
			case m.dhtIncoming <- incomingPacket{data: data, addr: addr}:
			default:
			}
		case cAliveMagicByte: // ignore
		default: // ignore
		}
	}
}

func (d *dhtSubConn) ReadFrom(p []byte) (int, net.Addr, error) {
	pkt, ok := <-d.mux.dhtIncoming
	if !ok {
		return 0, nil, io.EOF
	}
	n := copy(p, pkt.data)
	return n, pkt.addr, nil
}

func (d *dhtSubConn) WriteTo(p []byte, addr net.Addr) (int, error) {
	return d.mux.WriteTo(p, addr)
}

func (d *dhtSubConn) Close() error                       { return nil }
func (d *dhtSubConn) LocalAddr() net.Addr                { return d.mux.LocalAddr() }
func (d *dhtSubConn) SetDeadline(t time.Time) error      { return d.mux.SetDeadline(t) }
func (d *dhtSubConn) SetReadDeadline(t time.Time) error  { return d.mux.SetReadDeadline(t) }
func (d *dhtSubConn) SetWriteDeadline(t time.Time) error { return d.mux.SetWriteDeadline(t) }
