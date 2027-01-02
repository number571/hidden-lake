package http

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	anon_logger "github.com/number571/go-peer/pkg/anonymity/qb/logger"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/go-peer/pkg/storage/cache"
	"github.com/number571/hidden-lake/build"
	"github.com/number571/hidden-lake/internal/utils/api"
	"github.com/number571/hidden-lake/internal/utils/broker"
	internal_anon_logger "github.com/number571/hidden-lake/internal/utils/logger/anon"

	"github.com/number571/hidden-lake/internal/adapters/http/pkg/settings"
	"github.com/number571/hidden-lake/pkg/api/adapters/http/client"
)

var (
	_ IHTTPAdapter = &sHTTPAdapter{}
)

type sHTTPAdapter struct {
	fSettings   ISettings
	fNetMsgChan chan layer1.IMessage

	fConnsGetter func() []string
	fOnlines     *sOnlines
	fCache       cache.ICache
	fHTTPClient  *http.Client

	fShortName   string
	fLogger      logger.ILogger
	fDataBroker  broker.IDataBroker
	fHandlers    map[string]http.HandlerFunc
	fMiddlewares []func(http.Handler) http.Handler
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

func NewHTTPAdapter(
	pSettings ISettings,
	pCache cache.ICache,
	pConnsGetter func() []string,
) IHTTPAdapter {
	dataBrokerParams := pSettings.GetDataBrokerParams()
	return &sHTTPAdapter{
		fSettings:    pSettings,
		fCache:       pCache,
		fHTTPClient:  api.NewHTTPClient(build.GetSettings().GetHttpCallbackTimeout()),
		fDataBroker:  broker.NewDataBroker(dataBrokerParams[0], dataBrokerParams[1]),
		fNetMsgChan:  make(chan layer1.IMessage, dataBrokerParams[0]),
		fConnsGetter: pConnsGetter,
		fOnlines:     newOnlines(pConnsGetter()),
		fLogger: logger.NewLogger(
			logger.NewSettings(&logger.SSettings{}),
			func(_ logger.ILogArg) string { return "" },
		),
	}
}

func (p *sHTTPAdapter) WithMiddlewares(pMiddlewares ...func(http.Handler) http.Handler) IHTTPAdapter {
	p.fMiddlewares = pMiddlewares
	return p
}

func (p *sHTTPAdapter) WithHandlers(pHandlers map[string]http.HandlerFunc) IHTTPAdapter {
	p.fHandlers = pHandlers
	return p
}

func (p *sHTTPAdapter) WithLogger(pName string, pLogger logger.ILogger) IHTTPAdapter {
	p.fShortName = pName
	p.fLogger = pLogger
	return p
}

func (p *sHTTPAdapter) Run(pCtx context.Context) error {
	go func() {
		_ = p.runSubscriber(pCtx)
		// internal logger
	}()

	address := p.fSettings.GetAddress()
	if address == "" {
		<-pCtx.Done()
		return pCtx.Err()
	}

	mux := http.NewServeMux()

	mux.HandleFunc(settings.CHandleAdapterProducePath, p.adapterProduceHandler(pCtx))
	mux.HandleFunc(settings.CHandleAdapterConsumePath, p.adapterConsumeHandler(pCtx))

	for k, v := range p.fHandlers {
		mux.HandleFunc(k, v)
	}

	readTimeout := (p.fSettings.GetReadTimeout() << 1)
	handleTimeout := (p.fSettings.GetHandleTimeout() << 1)

	handler := http.TimeoutHandler(mux, handleTimeout, "handle timeout")
	for _, middleware := range p.fMiddlewares {
		handler = middleware(handler)
	}

	httpServer := &http.Server{
		Addr:         address,
		Handler:      handler,
		ReadTimeout:  readTimeout,
		WriteTimeout: handleTimeout,
	}
	go func() {
		<-pCtx.Done()
		_ = httpServer.Close()
	}()

	if err := httpServer.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return errors.Join(ErrRunning, err)
	}
	return context.Canceled
}

func (p *sHTTPAdapter) Produce(pCtx context.Context, pNetMsg layer1.IMessage) error {
	msgLen := p.fSettings.GetAdapterSettings().GetMessageSizeBytes()
	msgGotLen := len(pNetMsg.ToBytes())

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

	// adapter can redirect received message
	hash := encoding.HexEncode(pNetMsg.GetHash())
	_ = p.fCache.Set(hash, []byte{})
	p.fDataBroker.Produce(pNetMsg)

	connects := p.fConnsGetter()
	if len(connects) == 0 {
		if p.fDataBroker.CountSubscribers() > 0 {
			// produces messages with `adapterConsumeHandler` function
			p.fLogger.PushInfo(logBuilder.WithType(internal_anon_logger.CLogInfoHasOnlySubscribers))
			return nil
		}
		p.fLogger.PushInfo(logBuilder.WithType(internal_anon_logger.CLogInfoNoConnections))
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
			errs[i] = p.produceMessage(pCtx, conn, pNetMsg)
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
		p.fLogger.PushWarn(logBuilder)
		return joinedErr
	}

	p.fLogger.PushInfo(logBuilder)
	return nil
}

func (p *sHTTPAdapter) Consume(pCtx context.Context) (layer1.IMessage, error) {
	for {
		select {
		case <-pCtx.Done():
			return nil, pCtx.Err()
		case msg := <-p.fNetMsgChan:
			return msg, nil
		}
	}
}

func (p *sHTTPAdapter) runSubscriber(pCtx context.Context) error {
	connListener := func(addr string, closed chan struct{}) {
		logBuilder := anon_logger.NewLogBuilder(p.fShortName)
		logBuilder.WithConn(addr)

		for {
			select {
			case <-pCtx.Done():
				return
			case <-closed:
				return
			default:
				msg, err := p.consumeMessage(pCtx, addr)
				if err != nil {
					p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogBaseRecvNetworkMessage))
					select {
					case <-pCtx.Done():
					case <-time.After(time.Second):
					}
					continue
				}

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
	}

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	mapConns := make(map[string]chan struct{})
	for {
		select {
		case <-pCtx.Done():
			return pCtx.Err()
		case <-ticker.C:
			conns := p.fConnsGetter()
			mapCheck := make(map[string]struct{}, len(conns))

			// enrich map
			for _, c := range conns {
				mapCheck[c] = struct{}{}
				if _, ok := mapConns[c]; ok {
					continue
				}
				ch := make(chan struct{}, 1)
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

func (p *sHTTPAdapter) produceMessage(pCtx context.Context, pHost string, pMsg layer1.IMessage) error {
	ctx, cancel := context.WithTimeout(pCtx, p.fSettings.GetHandleTimeout())
	defer cancel()

	hlaClient := client.NewClient(
		pHost,
		p.fSettings.GetAuthToken(),
		p.fHTTPClient,
		p.fSettings.GetAdapterSettings(),
	)
	return hlaClient.ProduceMessage(ctx, pMsg)
}

func (p *sHTTPAdapter) consumeMessage(pCtx context.Context, pHost string) (layer1.IMessage, error) {
	ctx, cancel := context.WithTimeout(pCtx, build.GetSettings().GetHttpCallbackTimeout())
	defer cancel()

	hlaClient := client.NewClient(
		pHost,
		p.fSettings.GetAuthToken(),
		p.fHTTPClient,
		p.fSettings.GetAdapterSettings(),
	)
	return hlaClient.ConsumeMessage(ctx, p.fSettings.GetSubscribeID())
}

func (p *sHTTPAdapter) GetOnlines() []string {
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

func (p *sHTTPAdapter) adapterProduceHandler(_ context.Context) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		adapterSettings := p.fSettings.GetAdapterSettings()

		logBuilder := anon_logger.NewLogBuilder(p.fShortName)
		logBuilder.WithConn(r.RemoteAddr)

		if r.Method != http.MethodPost {
			p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnInvalidRequestMethod))
			_ = api.Response(w, http.StatusMethodNotAllowed, "")
			return
		}

		msgLen := adapterSettings.GetMessageSizeBytes()
		msgLen <<= 1 // message hex_encoded
		msgStr := make([]byte, msgLen)
		n, err := io.ReadFull(r.Body, msgStr)
		if err != nil || uint64(n) != msgLen { //nolint:gosec
			p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnFailedReadFullBytes))
			_ = api.Response(w, http.StatusTeapot, "")
			return
		}

		msg, err := layer1.LoadMessage(adapterSettings, string(msgStr))
		if err != nil {
			p.fLogger.PushWarn(logBuilder.WithType(anon_logger.CLogWarnMessageNull))
			_ = api.Response(w, http.StatusBadRequest, "")
			return
		}

		logBuilder.
			WithHash(msg.GetHash()).
			WithProof(msg.GetProof()).
			WithSize(len(msg.ToBytes()))

		p.fLogger.PushInfo(logBuilder.WithType(internal_anon_logger.CLogBaseRecvNetworkMessage))

		hash := encoding.HexEncode(msg.GetHash())
		if ok := p.fCache.Set(hash, []byte{}); !ok {
			_ = api.Response(w, http.StatusAccepted, "")
			return
		}

		if ok := p.pushMessageToChan(msg); !ok {
			p.fLogger.PushErro(logBuilder.WithType(internal_anon_logger.CLogWarnMessageChanOverflow))
			_ = api.Response(w, http.StatusInternalServerError, "")
			return
		}

		_ = api.Response(w, http.StatusOK, "")
	}
}

func (p *sHTTPAdapter) adapterConsumeHandler(pCtx context.Context) func(w http.ResponseWriter, r *http.Request) {
	buildSettings := build.GetSettings()

	return func(w http.ResponseWriter, r *http.Request) {
		logBuilder := anon_logger.NewLogBuilder(p.fShortName)
		logBuilder.WithConn(r.RemoteAddr)

		if r.Method != http.MethodGet {
			p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnInvalidRequestMethod))
			_ = api.Response(w, http.StatusMethodNotAllowed, "")
			return
		}

		sid := r.URL.Query().Get("sid")

		if err := p.fDataBroker.Register(sid); err != nil {
			p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnLimitOfSubscribers))
			_ = api.Response(w, http.StatusNotAcceptable, "")
			return
		}

		ctx, cancel := context.WithTimeout(pCtx, buildSettings.GetHttpReadTimeout())
		defer cancel()

		v, err := p.fDataBroker.Consume(ctx, sid)
		if err != nil {
			p.fLogger.PushInfo(logBuilder.WithType(internal_anon_logger.CLogInfoNoContent))
			_ = api.Response(w, http.StatusNoContent, "")
			return
		}

		msg, ok := v.(layer1.IMessage)
		if !ok {
			p.fLogger.PushErro(logBuilder.WithType(internal_anon_logger.CLogErroInvalidMessageType))
			_ = api.Response(w, http.StatusInternalServerError, "")
			return
		}

		logBuilder.
			WithHash(msg.GetHash()).
			WithProof(msg.GetProof()).
			WithSize(len(msg.ToBytes()))

		p.fLogger.PushInfo(logBuilder.WithType(internal_anon_logger.CLogBaseSendNetworkMessage))
		_ = api.Response(w, http.StatusOK, msg.ToString())
	}
}

func (p *sHTTPAdapter) pushMessageToChan(pMsg layer1.IMessage) bool {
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
