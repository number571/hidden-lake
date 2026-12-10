package udpbt

import (
	"context"
	"crypto/sha1" //nolint:gosec
	"errors"
	"net"
	"sync"
	"time"

	"github.com/anacrolix/dht/v2"
	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/go-peer/pkg/state"
	"github.com/number571/go-peer/pkg/storage/cache"

	anon_logger "github.com/number571/go-peer/pkg/anonymity/qb/logger"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	"github.com/number571/hidden-lake/internal/adapters/udpbt/pkg/settings"
	internal_anon_logger "github.com/number571/hidden-lake/internal/utils/logger/anon"
	internal_types "github.com/number571/hidden-lake/internal/utils/types"
)

const (
	netMessageChanSize = 32
)

var (
	_ IUDPBTAdapter = &sUDPBTAdapter{}
)

type sUDPBTAdapter struct {
	fState      state.IState
	fSettings   ISettings
	fNetMsgChan chan layer1.IMessage

	fConnsGetter func() []string
	fCache       cache.ICache

	fKnownPeers    map[string]*sKnownPeer
	fMutex         sync.RWMutex
	fMuxPacketConn *muxPacketConn
	fDHTServer     *dht.Server

	fShortName string
	fLogger    logger.ILogger
}

type sKnownPeer struct {
	fAddr *net.UDPAddr
	fTime time.Time
}

func NewUDPBTAdapter(
	pSettings ISettings,
	pCache cache.ICache,
	pConnsGetter func() []string,
) IUDPBTAdapter {
	adapterSettings := pSettings.GetAdapterSettings()
	if adapterSettings.GetMessageSizeBytes() > CLimitMessageSizeBytes {
		panic("message_size_bytes > (max_udp - layer1.head.size - 1)")
	}
	return &sUDPBTAdapter{
		fState:       state.NewBoolState(),
		fSettings:    pSettings,
		fCache:       pCache,
		fKnownPeers:  make(map[string]*sKnownPeer, 256),
		fNetMsgChan:  make(chan layer1.IMessage, netMessageChanSize),
		fConnsGetter: pConnsGetter,
		fLogger: logger.NewLogger(
			logger.NewSettings(&logger.SSettings{}),
			func(_ logger.ILogArg) string { return "" },
		),
	}
}

func (p *sUDPBTAdapter) WithLogger(pName string, pLogger logger.ILogger) IUDPBTAdapter {
	p.fShortName = pName
	p.fLogger = pLogger
	return p
}

func (p *sUDPBTAdapter) Run(pCtx context.Context) error {
	services := []internal_types.IServiceF{
		p.runPacketListener,
		p.runPeerRegister,
		p.runPeersFinder,
		p.runMessageReceiver,
		p.runOldPeersCleaner,
	}

	ctx, cancel := context.WithCancel(pCtx)
	defer cancel()

	wg := &sync.WaitGroup{}
	wg.Add(len(services))

	if err := p.fState.Enable(p.enable(ctx)); err != nil {
		return errors.Join(ErrRunning, err)
	}
	defer func() { _ = p.fState.Disable(p.disable(cancel, wg)) }()

	chErr := make(chan error, len(services))
	for _, f := range services {
		go f(ctx, wg, chErr)
	}

	select {
	case <-pCtx.Done():
		return pCtx.Err()
	case err := <-chErr:
		return errors.Join(ErrRunning, err)
	}
}

func (p *sUDPBTAdapter) Produce(_ context.Context, pNetMsg layer1.IMessage) error {
	msgBytes := pNetMsg.ToBytes()

	msgLen := p.fSettings.GetAdapterSettings().GetMessageSizeBytes() + layer1.CMessageHeadSize
	msgGotLen := len(msgBytes)

	logBuilder := anon_logger.NewLogBuilder(p.fShortName)
	logBuilder.
		WithType(internal_anon_logger.CLogBaseSendNetworkMessage).
		WithHash(pNetMsg.GetHash()).
		WithProof(pNetMsg.GetProof()).
		WithSize(msgGotLen).
		WithConn(settings.CAppAdapterName)

	if uint64(msgGotLen) != msgLen {
		p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnInvalidMessageSize))
		return ErrInvalidMessageSize
	}

	p.fMutex.RLock()
	defer p.fMutex.RUnlock()

	if p.fMuxPacketConn == nil {
		p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnNotInitialized))
		return ErrListenerNotInitialized
	}

	if len(p.fKnownPeers) == 0 {
		p.fLogger.PushInfo(logBuilder.WithType(internal_anon_logger.CLogInfoNoConnections))
		return ErrNoConnections
	}

	pushLog := p.fLogger.PushInfo
	for _, kp := range p.fKnownPeers {
		packet := append([]byte{p2pMagicByte}, msgBytes...)
		if _, err := p.fMuxPacketConn.WriteTo(packet, kp.fAddr); err != nil {
			pushLog = p.fLogger.PushWarn
		}
	}

	pushLog(logBuilder)
	return nil
}

func (p *sUDPBTAdapter) Consume(pCtx context.Context) (layer1.IMessage, error) {
	select {
	case <-pCtx.Done():
		return nil, pCtx.Err()
	case msg := <-p.fNetMsgChan:
		return msg, nil
	}
}

func (p *sUDPBTAdapter) GetOnlines() []string {
	p.fMutex.RLock()
	defer p.fMutex.RUnlock()

	onlines := make([]string, 0, len(p.fKnownPeers))
	for addr := range p.fKnownPeers {
		onlines = append(onlines, addr)
	}

	return onlines
}

func (p *sUDPBTAdapter) DelOnline(pConn string) bool {
	p.fMutex.Lock()
	defer p.fMutex.Unlock()

	if _, ok := p.fKnownPeers[pConn]; !ok {
		return false
	}

	delete(p.fKnownPeers, pConn)
	return true
}

func (p *sUDPBTAdapter) runPacketListener(pCtx context.Context, pWg *sync.WaitGroup, pChErr chan<- error) {
	defer pWg.Done()

	// `run` closed by conn.Close() in the disable function
	if err := p.fMuxPacketConn.run(); err != nil {
		pChErr <- err
		return
	}
}

func (p *sUDPBTAdapter) runMessageReceiver(pCtx context.Context, pWg *sync.WaitGroup, pChErr chan<- error) {
	defer pWg.Done()

	msgLen := p.fSettings.GetAdapterSettings().GetMessageSizeBytes() + layer1.CMessageHeadSize

	for pkt := range p.fMuxPacketConn.p2pIncoming {
		logBuilder := anon_logger.NewLogBuilder(p.fShortName)
		logBuilder.WithConn(pkt.addr.String())

		if uint64(len(pkt.data)) != msgLen {
			p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnInvalidMessageSize))
			continue
		}

		msg, err := layer1.LoadMessage(p.fSettings.GetAdapterSettings(), pkt.data)
		if err != nil {
			p.fLogger.PushWarn(logBuilder.WithType(anon_logger.CLogWarnIncorrectLayer1))
			continue
		}

		p.fMutex.Lock()
		p.fKnownPeers[pkt.addr.String()] = &sKnownPeer{fAddr: pkt.addr.(*net.UDPAddr), fTime: time.Now()}
		p.fMutex.Unlock()

		logBuilder.
			WithHash(msg.GetHash()).
			WithProof(msg.GetProof()).
			WithSize(len(msg.ToBytes()))

		p.fLogger.PushInfo(logBuilder.WithType(internal_anon_logger.CLogBaseRecvNetworkMessage))

		hash := encoding.HexEncode(msg.GetHash())
		if ok := p.fCache.Set(hash, []byte{}); !ok {
			continue
		}

		if ok := p.pushMessageToChan(msg); !ok {
			p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnMessageChanOverflow))
			continue
		}
	}
}

func (p *sUDPBTAdapter) runPeerRegister(pCtx context.Context, pWg *sync.WaitGroup, pChErr chan<- error) {
	defer pWg.Done()

	ticker := time.NewTicker(p.fSettings.GetRegisterPeriod())
	defer ticker.Stop()

	for {
		if err := pCtx.Err(); err != nil {
			return
		}

		conns := p.fConnsGetter()
		for _, conn := range conns {
			opt := dht.AnnouncePeer(dht.AnnouncePeerOpts{ImpliedPort: true, Port: 0})
			_ = p.announceTraversal(conn, opt)
		}

		select {
		case <-pCtx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (p *sUDPBTAdapter) runPeersFinder(pCtx context.Context, pWg *sync.WaitGroup, pChErr chan<- error) {
	defer pWg.Done()

	ticker := time.NewTicker(p.fSettings.GetFinderPeriod())
	defer ticker.Stop()

	for {
		if err := pCtx.Err(); err != nil {
			return
		}

		conns := p.fConnsGetter()
		for _, conn := range conns {
			_ = p.announceTraversal(conn)
		}

		select {
		case <-pCtx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (p *sUDPBTAdapter) runOldPeersCleaner(pCtx context.Context, pWg *sync.WaitGroup, pChErr chan<- error) {
	defer pWg.Done()

	ticker := time.NewTicker(p.fSettings.GetCleanerPeriod())
	defer ticker.Stop()

	for {
		select {
		case <-pCtx.Done():
			return
		case <-ticker.C:
		}

		p.fMutex.Lock()
		for k, v := range p.fKnownPeers {
			if time.Since(v.fTime) > (p.fSettings.GetRegisterPeriod() << 1) {
				delete(p.fKnownPeers, k)
			}
		}
		p.fMutex.Unlock()
	}
}

func (p *sUDPBTAdapter) announceTraversal(conn string, opts ...dht.AnnounceOpt) error {
	announce, err := p.fDHTServer.AnnounceTraversal(
		sha1.Sum([]byte(settings.CAppFullName+":"+conn)), //nolint:gosec
		opts...,
	)
	if err != nil {
		return err
	}
	defer func() {
		time.Sleep(time.Second)
		announce.Close()
	}()

	for peersValues := range announce.Peers {
		for _, peer := range peersValues.Peers {
			p.fMutex.Lock()
			udpAddr := &net.UDPAddr{IP: peer.IP, Port: peer.Port}
			p.fKnownPeers[udpAddr.String()] = &sKnownPeer{fAddr: udpAddr, fTime: time.Now()}
			p.fMutex.Unlock()
		}
	}

	return nil
}

func (p *sUDPBTAdapter) pushMessageToChan(pMsg layer1.IMessage) bool {
	select {
	case p.fNetMsgChan <- pMsg:
		return true
	default:
		return false
	}
}

func (p *sUDPBTAdapter) enable(_ context.Context) state.IStateF {
	globalBoostrapAddrs := func() ([]dht.Addr, error) { return dht.GlobalBootstrapAddrs("udp4") }
	customBoostrapAddrs := func() ([]dht.Addr, error) { return dht.ResolveHostPorts(p.fSettings.GetBootstrapAddrs()) }

	return func() error {
		rawConn, err := net.ListenPacket("udp4", p.fSettings.GetAddress())
		if err != nil {
			return errors.Join(ErrRunning, err)
		}

		p.fMutex.Lock()
		p.fMuxPacketConn = &muxPacketConn{
			PacketConn:  rawConn,
			p2pIncoming: make(chan incomingPacket, 64),
			dhtIncoming: make(chan incomingPacket, 256),
		}
		p.fMutex.Unlock()

		cfg := dht.NewDefaultServerConfig()
		cfg.Conn = &dhtSubConn{mux: p.fMuxPacketConn}
		cfg.NoSecurity = p.fSettings.GetNoSecurityEnabled()

		cfg.StartingNodes = globalBoostrapAddrs
		if p.fSettings.GetBootstrapAddrsEnabled() {
			cfg.StartingNodes = customBoostrapAddrs
		}

		p.fDHTServer, err = dht.NewServer(cfg)
		if err != nil {
			_ = p.fMuxPacketConn.Close()
			return errors.Join(ErrRunning, err)
		}

		return nil
	}
}

func (p *sUDPBTAdapter) disable(pCancel context.CancelFunc, pWg *sync.WaitGroup) state.IStateF {
	return func() error {
		pCancel()

		p.fDHTServer.Close()
		_ = p.fMuxPacketConn.Close()

		pWg.Wait() // wait canceled context

		return nil
	}
}
