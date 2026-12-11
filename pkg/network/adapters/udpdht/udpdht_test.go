package udpdht

import (
	"testing"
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
	_ = sett.GetAdapterSettings()

	if sett.GetAddress() != "0.0.0.0:0" {
		t.Fatal("invalid address")
	}
	if sett.GetBootstrapAddrs() != nil {
		t.Fatal("invalid boostrap addrs")
	}
	if sett.GetBootstrapAddrsEnabled() != false {
		t.Fatal("invalid boostrap addrs enabled")
	}
	if sett.GetCleanerPeriod() != CDefaultCleanerPeriod {
		t.Fatal("invalid cleaner period")
	}
	if sett.GetFinderPeriod() != CDefaultFinderPeriod {
		t.Fatal("invalid finder period")
	}
	if sett.GetRegisterPeriod() != CDefaultRegisterPeriod {
		t.Fatal("invalid register period")
	}
}

// func TestMux(t *testing.T) {
// 	t.Parallel()

// 	mux := newMuxPacketConn(nil)
// }

// func TestTCPAdapter(t *testing.T) {
// 	t.Parallel()

// 	const msgSize = 200

// 	adapterSettings := adapters.NewSettings(&adapters.SSettings{
// 		FMessageSizeBytes: msgSize,
// 	})
// 	tcpAdapter := NewTCPAdapter(
// 		NewSettings(&SSettings{
// 			FAdapterSettings: adapterSettings,
// 			FServeSettings:   &SServeSettings{},
// 		}),
// 		cache.NewLRUCache(128),
// 		func() []string { return nil },
// 	)

// 	_tcpAdapter := tcpAdapter.(*sTCPAdapter)
// 	f := _tcpAdapter.handlerFunc()

// 	msg := layer1.NewMessage(
// 		layer1.NewConstructSettings(&layer1.SConstructSettings{
// 			FSettings: layer1.NewSettings(&layer1.SSettings{}),
// 		}),
// 		[]byte("1"),
// 	)

// 	conn := conn.LoadConn(
// 		conn.NewSettings(&conn.SSettings{
// 			FMessageSettings:       adapterSettings,
// 			FLimitMessageSizeBytes: adapterSettings.GetMessageSizeBytes(),
// 			FWaitReadTimeout:       time.Second,
// 			FDialTimeout:           time.Second,
// 			FReadTimeout:           time.Second,
// 			FWriteTimeout:          time.Second,
// 		}),
// 		&tsConn{},
// 	)

// 	ctx := context.Background()
// 	if err := f(ctx, nil, conn, msg); err == nil {
// 		t.Fatal("success handle message with invalid size")
// 	}
// 	if err := tcpAdapter.Produce(ctx, msg); err == nil {
// 		t.Fatal("success produce message with invalid size")
// 	}

// 	msg2 := layer1.NewMessage(
// 		layer1.NewConstructSettings(&layer1.SConstructSettings{
// 			FSettings: layer1.NewSettings(&layer1.SSettings{}),
// 		}),
// 		make([]byte, msgSize),
// 	)

// 	_tcpAdapter.fConnKeeper = &tsConnKeeper{}
// 	if err := _tcpAdapter.Produce(ctx, msg2); err == nil {
// 		t.Fatal("success produce message with error from node.broadcast")
// 	}
// 	if err := _tcpAdapter.Run(ctx); err == nil {
// 		t.Fatal("success run adapter with error from connkeeper")
// 	}
// }

// var (
// 	_ net.Conn = &tsConn{}
// )

// type tsConn struct{}

// func (p *tsConn) Read(b []byte) (n int, err error)   { return 0, nil }
// func (p *tsConn) Write(b []byte) (n int, err error)  { return 0, nil }
// func (p *tsConn) Close() error                       { return nil }
// func (p *tsConn) LocalAddr() net.Addr                { return &net.TCPAddr{} }
// func (p *tsConn) RemoteAddr() net.Addr               { return &net.TCPAddr{} }
// func (p *tsConn) SetDeadline(t time.Time) error      { return nil }
// func (p *tsConn) SetReadDeadline(t time.Time) error  { return nil }
// func (p *tsConn) SetWriteDeadline(t time.Time) error { return nil }

// var (
// 	_ connkeeper.IConnKeeper = &tsConnKeeper{}
// )

// type tsConnKeeper struct{}

// func (p *tsConnKeeper) Run(context.Context) error         { return errors.New("some error") } //nolint:err113
// func (p *tsConnKeeper) GetSettings() connkeeper.ISettings { return nil }
// func (p *tsConnKeeper) GetNetworkNode() network.INode     { return &tsNetworkNode{} }

// var (
// 	_ network.INode = &tsNetworkNode{}
// )

// type tsNetworkNode struct{}

// func (p *tsNetworkNode) Run(context.Context) error                   { return nil }
// func (p *tsNetworkNode) GetSettings() network.ISettings              { return nil }
// func (p *tsNetworkNode) GetCacheSetter() cache.ICacheSetter          { return nil }
// func (p *tsNetworkNode) GetConnections() map[string]conn.IConn       { return nil }
// func (p *tsNetworkNode) AddConnection(context.Context, string) error { return nil }
// func (p *tsNetworkNode) DelConnection(string) error                  { return nil }
// func (p *tsNetworkNode) BroadcastMessage(context.Context, layer1.IMessage) error {
// 	return errors.New("some error") //nolint:err113
// }
