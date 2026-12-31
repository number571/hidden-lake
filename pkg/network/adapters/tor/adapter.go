package tor

import (
	"context"
	"crypto"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/cretz/bine/tor"
	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/go-peer/pkg/state"
	"github.com/number571/go-peer/pkg/storage/cache"

	anon_logger "github.com/number571/go-peer/pkg/anonymity/qb/logger"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	"github.com/number571/hidden-lake/build"
	hla_http_settings "github.com/number571/hidden-lake/internal/adapters/http/pkg/settings"
	hla_tor_settings "github.com/number571/hidden-lake/internal/adapters/tor/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/api"
	"github.com/number571/hidden-lake/internal/utils/broker"
	internal_anon_logger "github.com/number571/hidden-lake/internal/utils/logger/anon"
	internal_types "github.com/number571/hidden-lake/internal/utils/types"
	"github.com/number571/hidden-lake/pkg/api/adapters/http/client"
)

const (
	netMessageChanSize = 256
	onionDomain        = ".onion"
)

var (
	_ ITorAdapter = &sTorAdapter{}
)

type sTorAdapter struct {
	fState      state.IState
	fSettings   ISettings
	fNetMsgChan chan layer1.IMessage

	fMutex        sync.RWMutex
	fCache        cache.ICache
	fConnsGetter  func() []string
	fOnlines      *sOnlines
	fPrivateKey   crypto.PrivateKey
	fTor          *tor.Tor
	fTorDialer    *tor.Dialer
	fOnionService *tor.OnionService

	fLogMtx     sync.RWMutex
	fShortName  string
	fLogger     logger.ILogger
	fDataBroker broker.IDataBroker
}

type sOnlines struct {
	fMutex sync.RWMutex
	fMap   map[string]sOnlineState
	fSeq   atomic.Uint64
}

type sOnlineState struct {
	online bool
	seq    uint64
}

func NewTorAdapter(
	pSettings ISettings,
	pCache cache.ICache,
	pConnsGetter func() []string,
	pPrivateKey crypto.PrivateKey,
) ITorAdapter {
	dataBrokerParams := pSettings.GetDataBrokerParams()
	p := &sTorAdapter{
		fState:       state.NewBoolState(),
		fSettings:    pSettings,
		fDataBroker:  broker.NewDataBroker(dataBrokerParams[0], dataBrokerParams[1]),
		fNetMsgChan:  make(chan layer1.IMessage, netMessageChanSize),
		fCache:       pCache,
		fPrivateKey:  pPrivateKey,
		fConnsGetter: pConnsGetter,
		fOnlines:     newOnlines(pConnsGetter()),
		fLogger: logger.NewLogger(
			logger.NewSettings(&logger.SSettings{}),
			func(_ logger.ILogArg) string { return "" },
		),
	}
	return p
}

func (p *sTorAdapter) WithLogger(pName string, pLogger logger.ILogger) ITorAdapter {
	p.fLogMtx.Lock()
	defer p.fLogMtx.Unlock()

	p.fShortName = pName
	p.fLogger = pLogger
	return p
}

func (p *sTorAdapter) getLogger() (string, logger.ILogger) {
	p.fLogMtx.RLock()
	defer p.fLogMtx.RUnlock()

	return p.fShortName, p.fLogger
}

func (p *sTorAdapter) getDialer() (*tor.Dialer, error) {
	p.fMutex.RLock()
	defer p.fMutex.RUnlock()

	if p.fTorDialer == nil {
		return nil, ErrNotInitialized
	}
	return p.fTorDialer, nil
}

func (p *sTorAdapter) Run(pCtx context.Context) error {
	services := []internal_types.IServiceF{
		p.runOnionService,
		p.runSubscriber,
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

func (p *sTorAdapter) enable(pCtx context.Context) state.IStateF {
	return func() error {
		dataDir := p.fSettings.GetDataDir()
		if err := os.MkdirAll(dataDir, 0700); err != nil {
			return err
		}

		absDataDir, err := filepath.Abs(dataDir)
		if err != nil {
			return err
		}

		absExePath := p.fSettings.GetTorExePath()
		if absExePath != "" {
			absExePath, err = filepath.Abs(absExePath)
			if err != nil {
				return err
			}
		}

		absTorrcPath := p.fSettings.GetTorrcPath()
		if absTorrcPath != "" {
			absTorrcPath, err = filepath.Abs(absTorrcPath)
			if err != nil {
				return err
			}
		}

		var debugWriter io.Writer
		if p.fSettings.GetDebugEnabled() {
			debugWriter = os.Stdout
		}

		torInstance, err := tor.Start(
			pCtx,
			&tor.StartConf{
				RetainTempDataDir: true,
				DataDir:           absDataDir,
				ExePath:           absExePath,
				TorrcFile:         absTorrcPath,
				DebugWriter:       debugWriter,
			},
		)
		if err != nil {
			return err
		}

		onionSvc, err := torInstance.Listen(
			pCtx,
			&tor.ListenConf{
				Version3:    true,
				RemotePorts: []int{80},
				Key:         p.fPrivateKey,
			},
		)
		if err != nil {
			_ = torInstance.Close()
			return err
		}

		torDialer, err := torInstance.Dialer(pCtx, nil)
		if err != nil {
			_ = onionSvc.Close()
			_ = torInstance.Close()
			return err
		}

		p.fMutex.Lock()
		p.fTor = torInstance
		p.fOnionService = onionSvc
		p.fTorDialer = torDialer
		p.fMutex.Unlock()

		return nil
	}
}

func (p *sTorAdapter) disable(pCancel context.CancelFunc, pWg *sync.WaitGroup) state.IStateF {
	return func() error {
		pCancel()

		p.fMutex.Lock()
		onionSvc := p.fOnionService
		torInstance := p.fTor
		p.fOnionService = nil
		p.fTor = nil
		p.fTorDialer = nil
		p.fMutex.Unlock()

		if onionSvc != nil {
			_ = onionSvc.Close()
		}
		if torInstance != nil {
			_ = torInstance.Close()
		}

		pWg.Wait() // wait canceled context

		return nil
	}
}

func (p *sTorAdapter) Produce(pCtx context.Context, pNetMsg layer1.IMessage) error {
	shortName, log := p.getLogger()

	msgLen := p.fSettings.GetAdapterSettings().GetMessageSizeBytes()
	msgGotLen := len(pNetMsg.ToBytes())

	logBuilder := anon_logger.NewLogBuilder(shortName)
	logBuilder.
		WithType(internal_anon_logger.CLogBaseSendNetworkMessage).
		WithHash(pNetMsg.GetHash()).
		WithProof(pNetMsg.GetProof()).
		WithSize(msgGotLen).
		WithConn(hla_tor_settings.CAppAdapterName)

	if uint64(msgGotLen) != msgLen {
		log.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnInvalidMessageSize))
		return ErrInvalidMessageSize
	}

	dialer, err := p.readyToProduce(logBuilder, log)
	if err != nil {
		return err
	}

	// adapter can redirect received message
	hash := encoding.HexEncode(pNetMsg.GetHash())
	_ = p.fCache.Set(hash, []byte{})

	connects := p.fConnsGetter()
	if len(connects) == 0 {
		if p.fDataBroker.CountSubscribers() > 0 {
			// produces messages with `adapterConsumeHandler` function
			log.PushInfo(logBuilder.WithType(internal_anon_logger.CLogInfoHasOnlySubscribers))
			return nil
		}
		log.PushInfo(logBuilder.WithType(internal_anon_logger.CLogInfoNoConnections))
		return ErrNoConnections
	}

	N := len(connects)
	errs := make([]error, N)
	seq := p.fOnlines.fSeq.Add(1)

	wg := &sync.WaitGroup{}
	wg.Add(N)
	for i, conn := range connects {
		go func(i int, conn string) {
			defer wg.Done()
			errs[i] = p.produceMessage(pCtx, dialer, conn, pNetMsg)
		}(i, conn)
	}
	wg.Wait()

	p.fOnlines.fMutex.Lock()
	activeSet := make(map[string]struct{}, N)
	for _, c := range connects {
		activeSet[c] = struct{}{}
	}
	for k := range p.fOnlines.fMap {
		if _, ok := activeSet[k]; !ok {
			delete(p.fOnlines.fMap, k)
		}
	}
	for i, conn := range connects {
		if prev, exists := p.fOnlines.fMap[conn]; !exists || seq >= prev.seq {
			p.fOnlines.fMap[conn] = sOnlineState{
				online: errs[i] == nil,
				seq:    seq,
			}
		}
	}
	p.fOnlines.fMutex.Unlock()

	if joinedErr := errors.Join(errs...); joinedErr != nil {
		log.PushWarn(logBuilder)
		return joinedErr
	}

	log.PushInfo(logBuilder)

	return nil
}

func (p *sTorAdapter) readyToProduce(pLogBuilder anon_logger.ILogBuilder, pLog logger.ILogger) (*tor.Dialer, error) {
	if ok := p.fMutex.TryRLock(); !ok {
		pLog.PushWarn(pLogBuilder.WithType(internal_anon_logger.CLogWarnNotInitialized))
		return nil, ErrNotInitialized
	}
	defer p.fMutex.RUnlock()

	if p.fTorDialer == nil {
		pLog.PushWarn(pLogBuilder.WithType(internal_anon_logger.CLogWarnNotInitialized))
		return nil, ErrNotInitialized
	}

	return p.fTorDialer, nil
}

func (p *sTorAdapter) Consume(pCtx context.Context) (layer1.IMessage, error) {
	select {
	case <-pCtx.Done():
		return nil, pCtx.Err()
	case msg := <-p.fNetMsgChan:
		return msg, nil
	}
}

func (p *sTorAdapter) runOnionService(pCtx context.Context, pWg *sync.WaitGroup, pChErr chan<- error) {
	defer pWg.Done()

	p.fMutex.RLock()
	onionSvc := p.fOnionService
	p.fMutex.RUnlock()

	if onionSvc == nil {
		pChErr <- ErrNotInitialized
		return
	}

	mux := http.NewServeMux()

	mux.HandleFunc(hla_http_settings.CHandleAdapterProducePath, p.adapterProduceHandler(pCtx))
	mux.HandleFunc(hla_http_settings.CHandleAdapterConsumePath, p.adapterConsumeHandler(pCtx))

	readTimeout := (p.fSettings.GetReadTimeout() << 1)
	handleTimeout := (p.fSettings.GetHandleTimeout() << 1)

	httpServer := &http.Server{
		Handler:      http.TimeoutHandler(mux, handleTimeout, "handle timeout"),
		ReadTimeout:  readTimeout,
		WriteTimeout: handleTimeout,
	}
	go func() {
		<-pCtx.Done()
		_ = httpServer.Close()
	}()

	if err := httpServer.Serve(onionSvc); !errors.Is(err, http.ErrServerClosed) {
		pChErr <- err
		return
	}
}

func (p *sTorAdapter) runSubscriber(pCtx context.Context, pWg *sync.WaitGroup, _ chan<- error) {
	defer pWg.Done()

	connListener := func(addr string, closed chan struct{}) {
		for {
			select {
			case <-pCtx.Done():
				return
			case <-closed:
				return
			default:
				shortName, log := p.getLogger()
				logBuilder := anon_logger.NewLogBuilder(shortName)
				logBuilder.WithConn(addr)

				dialer, err := p.getDialer()
				if err != nil {
					log.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnNotInitialized))
					select {
					case <-pCtx.Done():
					case <-closed:
					case <-time.After(time.Second):
					}
					continue
				}

				reqCtx, reqCancel := context.WithCancel(pCtx)
				doneWatch := make(chan struct{})
				go func() {
					select {
					case <-closed:
						reqCancel()
					case <-doneWatch:
					}
				}()

				msg, err := p.consumeMessage(reqCtx, dialer, addr)
				close(doneWatch)
				reqCancel()

				if err != nil {
					log.PushWarn(logBuilder.WithType(internal_anon_logger.CLogBaseRecvNetworkMessage))
					select {
					case <-pCtx.Done():
					case <-closed:
					case <-time.After(time.Second):
					}
					continue
				}

				logBuilder.
					WithHash(msg.GetHash()).
					WithProof(msg.GetProof()).
					WithSize(len(msg.ToBytes()))

				log.PushInfo(logBuilder.WithType(internal_anon_logger.CLogBaseRecvNetworkMessage))

				hash := encoding.HexEncode(msg.GetHash())
				if ok := p.fCache.Set(hash, []byte{}); !ok {
					continue
				}

				if ok := p.pushMessageToChan(msg); !ok {
					log.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnMessageChanOverflow))
					continue
				}
			}
		}
	}

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	mapConns := make(map[string]chan struct{})
	defer func() {
		for _, ch := range mapConns {
			close(ch)
		}
	}()

	for {
		select {
		case <-pCtx.Done():
			return
		case <-ticker.C:
			conns := p.fConnsGetter()
			mapCheck := make(map[string]struct{}, len(conns))
			// enrich map
			for _, c := range conns {
				mapCheck[c] = struct{}{}
				if _, ok := mapConns[c]; ok {
					continue
				}
				ch := make(chan struct{})
				mapConns[c] = ch
				go connListener(c, ch)
			}
			// clear map
			for k, v := range mapConns {
				if _, ok := mapCheck[k]; !ok {
					close(v)
					delete(mapConns, k)
				}
			}
		}
	}
}

func (p *sTorAdapter) produceMessage(pCtx context.Context, pDialer *tor.Dialer, pHost string, pMsg layer1.IMessage) error {
	hlaClient := client.NewClient(
		pHost+onionDomain,
		"", // external API (no need auth token)
		newHTTPClient(pDialer, p.fSettings.GetHandleTimeout()),
		p.fSettings.GetAdapterSettings(),
	)
	return hlaClient.ProduceMessage(pCtx, pMsg)
}

func (p *sTorAdapter) consumeMessage(pCtx context.Context, pDialer *tor.Dialer, pHost string) (layer1.IMessage, error) {
	hlaClient := client.NewClient(
		pHost+onionDomain,
		"", // external API (no need auth token)
		newHTTPClient(pDialer, build.GetSettings().GetHttpCallbackTimeout()),
		p.fSettings.GetAdapterSettings(),
	)
	return hlaClient.ConsumeMessage(pCtx, p.fSettings.GetSubscribeID())
}

func (p *sTorAdapter) GetOnlines() []string {
	p.fOnlines.fMutex.RLock()
	defer p.fOnlines.fMutex.RUnlock()

	res := make([]string, 0, len(p.fOnlines.fMap))
	for addr, st := range p.fOnlines.fMap {
		if st.online {
			res = append(res, addr)
		}
	}

	return res
}

func (p *sTorAdapter) adapterProduceHandler(_ context.Context) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		shortName, log := p.getLogger()
		adapterSettings := p.fSettings.GetAdapterSettings()

		logBuilder := anon_logger.NewLogBuilder(shortName)
		logBuilder.WithConn(r.RemoteAddr)

		if r.Method != http.MethodPost {
			log.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnInvalidRequestMethod))
			_ = api.Response(w, http.StatusMethodNotAllowed, "")
			return
		}

		msgLen := adapterSettings.GetMessageSizeBytes()
		msgLen <<= 1 // message hex_encoded
		msgStr := make([]byte, msgLen)
		n, err := io.ReadFull(r.Body, msgStr)
		if err != nil || uint64(n) != msgLen { //nolint:gosec
			log.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnFailedReadFullBytes))
			_ = api.Response(w, http.StatusTeapot, "")
			return
		}

		msg, err := layer1.LoadMessage(adapterSettings, string(msgStr))
		if err != nil {
			log.PushWarn(logBuilder.WithType(anon_logger.CLogWarnMessageNull))
			_ = api.Response(w, http.StatusBadRequest, "")
			return
		}

		logBuilder.
			WithHash(msg.GetHash()).
			WithProof(msg.GetProof()).
			WithSize(len(msg.ToBytes()))

		log.PushInfo(logBuilder.WithType(internal_anon_logger.CLogBaseRecvNetworkMessage))

		hash := encoding.HexEncode(msg.GetHash())
		if ok := p.fCache.Set(hash, []byte{}); !ok {
			_ = api.Response(w, http.StatusAccepted, "")
			return
		}

		if ok := p.pushMessageToChan(msg); !ok {
			log.PushErro(logBuilder.WithType(internal_anon_logger.CLogWarnMessageChanOverflow))
			_ = api.Response(w, http.StatusInternalServerError, "")
			return
		}

		_ = api.Response(w, http.StatusOK, "")
	}
}

func (p *sTorAdapter) adapterConsumeHandler(pCtx context.Context) func(w http.ResponseWriter, r *http.Request) {
	buildSettings := build.GetSettings()
	return func(w http.ResponseWriter, r *http.Request) {
		shortName, log := p.getLogger()

		logBuilder := anon_logger.NewLogBuilder(shortName)
		logBuilder.WithConn(r.RemoteAddr)

		if r.Method != http.MethodGet {
			log.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnInvalidRequestMethod))
			_ = api.Response(w, http.StatusMethodNotAllowed, "")
			return
		}

		sid := r.URL.Query().Get("sid")
		if err := p.fDataBroker.Register(sid); err != nil {
			log.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnLimitOfSubscribers))
			_ = api.Response(w, http.StatusNotAcceptable, "")
			return
		}

		ctx, cancel := context.WithTimeout(pCtx, buildSettings.GetHttpReadTimeout())
		defer cancel()

		v, err := p.fDataBroker.Consume(ctx, sid)
		if err != nil {
			log.PushInfo(logBuilder.WithType(internal_anon_logger.CLogInfoNoContent))
			_ = api.Response(w, http.StatusNoContent, "")
			return
		}

		msg, ok := v.(layer1.IMessage)
		if !ok {
			log.PushErro(logBuilder.WithType(internal_anon_logger.CLogErroInvalidMessageType))
			_ = api.Response(w, http.StatusInternalServerError, "")
			return
		}

		logBuilder.
			WithHash(msg.GetHash()).
			WithProof(msg.GetProof()).
			WithSize(len(msg.ToBytes()))

		log.PushInfo(logBuilder.WithType(internal_anon_logger.CLogBaseSendNetworkMessage))
		_ = api.Response(w, http.StatusOK, msg.ToString())
	}
}

func (p *sTorAdapter) pushMessageToChan(pMsg layer1.IMessage) bool {
	p.fDataBroker.Produce(pMsg)
	select {
	case p.fNetMsgChan <- pMsg:
		return true
	default:
		return false
	}
}

func newOnlines(initConns []string) *sOnlines {
	m := make(map[string]sOnlineState, len(initConns))
	for _, c := range initConns {
		m[c] = sOnlineState{online: true, seq: 0}
	}
	return &sOnlines{fMap: m}
}

func newHTTPClient(pDialer *tor.Dialer, timeout time.Duration) *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			DialContext:       pDialer.DialContext,
			DisableKeepAlives: true,
		},
		Timeout: timeout,
	}
}
