package https

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	anon_logger "github.com/number571/go-peer/pkg/anonymity/qb/logger"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/go-peer/pkg/storage/cache"
	"github.com/number571/hidden-lake/build"
	hla_http_settings "github.com/number571/hidden-lake/internal/adapters/http/pkg/settings"
	hla_settings "github.com/number571/hidden-lake/internal/adapters/https/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/api"
	"github.com/number571/hidden-lake/internal/utils/broker"
	"github.com/number571/hidden-lake/internal/utils/limiter"
	internal_anon_logger "github.com/number571/hidden-lake/internal/utils/logger/anon"
)

const (
	cHandleAdapterProduceTemplate = "https://" + "%s" + hla_http_settings.CHandleAdapterProducePath + "?sid=%s"
	cHandleAdapterConsumeTemplate = "https://" + "%s" + hla_http_settings.CHandleAdapterConsumePath + "?sid=%s"
)

var (
	_ IHTTPSAdapter = &sHTTPSAdapter{}
)

type sHTTPSAdapter struct {
	fSettings   ISettings
	fNetMsgChan chan layer1.IMessage

	fHTTPClient   *http.Client
	fCertPool     *x509.CertPool
	fCertificate  *tls.Certificate
	fConnsGetter  func() []string
	fOnlines      *sOnlines
	fLimitManager limiter.ILimitManager
	fCache        cache.ICache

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

func NewHTTPSAdapter(
	pSettings ISettings,
	pCache cache.ICache,
	pConnsGetter func() []string,
	pCertificate *tls.Certificate,
	pCertPool *x509.CertPool,
) IHTTPSAdapter {
	dataBrokerParam := pSettings.GetDataBrokerParam()
	rateLimitParams := pSettings.GetRateLimitParams()
	return &sHTTPSAdapter{
		fSettings:     pSettings,
		fCache:        pCache,
		fLimitManager: limiter.NewLimitManager(rateLimitParams[0], rateLimitParams[1]),
		fDataBroker:   broker.NewDataBroker(dataBrokerParam, uint64(len(pSettings.GetAuthMapper()))),
		fNetMsgChan:   make(chan layer1.IMessage, dataBrokerParam),
		fHTTPClient: &http.Client{
			Timeout: build.GetSettings().GetHttpCallbackTimeout(),
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					MinVersion: tls.VersionTLS13,
					RootCAs:    pCertPool,
				},
				DisableKeepAlives: true,
			},
		},
		fCertPool:    pCertPool,
		fCertificate: pCertificate,
		fConnsGetter: pConnsGetter,
		fOnlines:     newOnlines(pConnsGetter()),
		fLogger: logger.NewLogger(
			logger.NewSettings(&logger.SSettings{}),
			func(_ logger.ILogArg) string { return "" },
		),
	}
}

func (p *sHTTPSAdapter) WithLogger(pName string, pLogger logger.ILogger) IHTTPSAdapter {
	p.fShortName = pName
	p.fLogger = pLogger
	return p
}

func (p *sHTTPSAdapter) Run(pCtx context.Context) error {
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

	mux.HandleFunc(hla_http_settings.CHandleAdapterProducePath, p.adapterProduceHandler(pCtx))
	mux.HandleFunc(hla_http_settings.CHandleAdapterConsumePath, p.adapterConsumeHandler(pCtx))

	readTimeout := (p.fSettings.GetReadTimeout() << 1)
	handleTimeout := (p.fSettings.GetHandleTimeout() << 1)

	httpServer := &http.Server{
		Addr:         address,
		Handler:      http.TimeoutHandler(mux, handleTimeout, "handle timeout"),
		ReadTimeout:  readTimeout,
		WriteTimeout: handleTimeout,
		TLSConfig: &tls.Config{
			MinVersion:   tls.VersionTLS13,
			Certificates: []tls.Certificate{*p.fCertificate},
		},
	}
	go func() {
		<-pCtx.Done()
		_ = httpServer.Close()
	}()

	if err := httpServer.ListenAndServeTLS("", ""); !errors.Is(err, http.ErrServerClosed) {
		return errors.Join(ErrRunning, err)
	}
	return context.Canceled
}

func (p *sHTTPSAdapter) Produce(pCtx context.Context, pNetMsg layer1.IMessage) error {
	msgLen := p.fSettings.GetAdapterSettings().GetMessageSizeBytes()
	msgGotLen := len(pNetMsg.ToBytes())

	logBuilder := anon_logger.NewLogBuilder(p.fShortName)
	logBuilder.
		WithType(internal_anon_logger.CLogBaseSendNetworkMessage).
		WithHash(pNetMsg.GetHash()).
		WithProof(pNetMsg.GetProof()).
		WithSize(len(pNetMsg.ToBytes())).
		WithConn(hla_settings.CAppAdapterName)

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

func (p *sHTTPSAdapter) Consume(pCtx context.Context) (layer1.IMessage, error) {
	for {
		select {
		case <-pCtx.Done():
			return nil, pCtx.Err()
		case msg := <-p.fNetMsgChan:
			return msg, nil
		}
	}
}

func (p *sHTTPSAdapter) runSubscriber(pCtx context.Context) error {
	connListener := func(pConn string, pClosed chan struct{}) {
		conn, err := parseURL(pConn)
		if err != nil {
			return
		}

		logBuilder := anon_logger.NewLogBuilder(p.fShortName)
		logBuilder.WithConn(conn[0])

		for {
			select {
			case <-pCtx.Done():
				return
			case <-pClosed:
				return
			default:
				msg, err := p.consumeMessage(pCtx, conn)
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

func (p *sHTTPSAdapter) produceMessage(pCtx context.Context, pConn string, pMsg layer1.IMessage) error {
	conn, err := parseURL(pConn)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(pCtx, p.fSettings.GetHandleTimeout())
	defer cancel()

	_, _, err = api.Request(
		ctx,
		p.fHTTPClient,
		http.MethodPost,
		fmt.Sprintf(cHandleAdapterProduceTemplate, conn[0], url.QueryEscape(conn[1])),
		http.Header{hla_settings.CAuthTokenHeader: []string{conn[2]}},
		pMsg.ToBytes(),
	)
	return err
}

func (p *sHTTPSAdapter) consumeMessage(pCtx context.Context, pConn [3]string) (layer1.IMessage, error) {
	for {
		_, msgBytes, err := api.Request(
			pCtx,
			p.fHTTPClient,
			http.MethodGet,
			fmt.Sprintf(cHandleAdapterConsumeTemplate, pConn[0], url.QueryEscape(pConn[1])),
			http.Header{hla_settings.CAuthTokenHeader: []string{pConn[2]}},
			nil,
		)
		if err != nil {
			return nil, errors.Join(ErrBadRequest, err)
		}
		if len(msgBytes) == 0 {
			continue
		}
		msg, err := layer1.LoadMessage(p.fSettings.GetAdapterSettings(), msgBytes)
		if err != nil {
			return nil, errors.Join(ErrDecodeResponse, err)
		}
		return msg, nil
	}
}

func (p *sHTTPSAdapter) GetOnlines() []string {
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

func (p *sHTTPSAdapter) adapterProduceHandler(_ context.Context) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		adapterSettings := p.fSettings.GetAdapterSettings()

		logBuilder := anon_logger.NewLogBuilder(p.fShortName)
		logBuilder.WithConn(r.RemoteAddr)

		if r.Method != http.MethodPost {
			p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnInvalidRequestMethod))
			_ = api.Response(w, http.StatusMethodNotAllowed, "")
			return
		}

		sid := r.URL.Query().Get("sid")

		at, ok := p.fSettings.GetAuthMapper()[sid]
		if !ok || subtle.ConstantTimeCompare([]byte(at), []byte(r.Header.Get(hla_settings.CAuthTokenHeader))) != 1 {
			p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnAuthSubscriber))
			_ = api.Response(w, http.StatusForbidden, "")
			return
		}

		msgLen := adapterSettings.GetMessageSizeBytes()
		msgBytes := make([]byte, msgLen)
		n, err := io.ReadFull(r.Body, msgBytes)
		if err != nil || uint64(n) != msgLen { //nolint:gosec
			p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnFailedReadFullBytes))
			_ = api.Response(w, http.StatusTeapot, "")
			return
		}

		msg, err := layer1.LoadMessage(adapterSettings, msgBytes)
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

		if ok := p.fLimitManager.Get(sid).Allow(); !ok {
			p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnTooManyRequests))
			_ = api.Response(w, http.StatusTooManyRequests, "")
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

func (p *sHTTPSAdapter) adapterConsumeHandler(pCtx context.Context) func(w http.ResponseWriter, r *http.Request) {
	buildSettings := build.GetSettings()

	consumersMtx := &sync.Mutex{}
	consumers := make(map[string]*sync.Mutex, len(p.fSettings.GetAuthMapper()))

	return func(w http.ResponseWriter, r *http.Request) {
		logBuilder := anon_logger.NewLogBuilder(p.fShortName)
		logBuilder.WithConn(r.RemoteAddr)

		if r.Method != http.MethodGet {
			p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnInvalidRequestMethod))
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		sid := r.URL.Query().Get("sid")

		at, ok := p.fSettings.GetAuthMapper()[sid]
		if !ok || subtle.ConstantTimeCompare([]byte(at), []byte(r.Header.Get(hla_settings.CAuthTokenHeader))) != 1 {
			p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnAuthSubscriber))
			w.WriteHeader(http.StatusForbidden)
			return
		}

		consumersMtx.Lock()
		mtx, ok := consumers[sid]
		if !ok {
			mtx = &sync.Mutex{}
			consumers[sid] = mtx
		}
		consumersMtx.Unlock()

		if ok := mtx.TryLock(); !ok {
			p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnConsumeLocked))
			w.WriteHeader(http.StatusLocked)
			return
		}
		defer mtx.Unlock()

		if err := p.fDataBroker.Register(sid); err != nil {
			p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnLimitOfSubscribers))
			w.WriteHeader(http.StatusNotAcceptable)
			return
		}

		ctx, cancel := context.WithTimeout(pCtx, buildSettings.GetHttpReadTimeout())
		defer cancel()

		v, err := p.fDataBroker.Consume(ctx, sid)
		if err != nil {
			p.fLogger.PushInfo(logBuilder.WithType(internal_anon_logger.CLogInfoNoContent))
			_ = api.Response(w, http.StatusNoContent, []byte{})
			return
		}

		msg, ok := v.(layer1.IMessage)
		if !ok {
			p.fLogger.PushErro(logBuilder.WithType(internal_anon_logger.CLogErroInvalidMessageType))
			_ = api.Response(w, http.StatusInternalServerError, []byte{})
			return
		}

		logBuilder.
			WithHash(msg.GetHash()).
			WithProof(msg.GetProof()).
			WithSize(len(msg.ToBytes()))

		p.fLogger.PushInfo(logBuilder.WithType(internal_anon_logger.CLogBaseSendNetworkMessage))
		_ = api.Response(w, http.StatusOK, msg.ToBytes())
	}
}

func (p *sHTTPSAdapter) pushMessageToChan(pMsg layer1.IMessage) bool {
	p.fDataBroker.Produce(pMsg)
	select {
	case p.fNetMsgChan <- pMsg:
		return true
	default:
		return false
	}
}

func parseURL(conn string) ([3]string, error) {
	u, err := url.Parse("x://" + conn)
	if err != nil {
		return [3]string{}, err
	}
	username := u.User.Username()
	password, ok := u.User.Password()
	if !ok {
		return [3]string{}, ErrNoPassword
	}
	return [3]string{
		u.Host,
		username,
		password,
	}, err
}

func newOnlines(initConns []string) *sOnlines {
	m := make(map[string]sOnlineState, len(initConns))
	for _, c := range initConns {
		m[c] = sOnlineState{online: true, seq: 0}
	}
	return &sOnlines{fMap: m}
}
