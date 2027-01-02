package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	anonymity "github.com/number571/go-peer/pkg/anonymity/qb"
	"github.com/number571/go-peer/pkg/anonymity/qb/adapters"
	"github.com/number571/go-peer/pkg/anonymity/qb/queue"
	"github.com/number571/go-peer/pkg/crypto/asymmetric"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer2"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer2/hybrid"
	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/go-peer/pkg/network"
	"github.com/number571/go-peer/pkg/network/conn"
	"github.com/number571/go-peer/pkg/network/connkeeper"
	"github.com/number571/go-peer/pkg/storage/cache"
	"github.com/number571/go-peer/pkg/storage/database"
	"github.com/number571/hidden-lake/build"
	"github.com/number571/hidden-lake/internal/kernel/pkg/app/config"
	pkg_settings "github.com/number571/hidden-lake/internal/kernel/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/closer"
	std_logger "github.com/number571/hidden-lake/internal/utils/logger/std"
	hla_http_client "github.com/number571/hidden-lake/pkg/api/adapters/http/client"
	"github.com/number571/hidden-lake/pkg/api/kernel/client/alg"
	"github.com/number571/hidden-lake/pkg/api/kernel/client/scheme"
	hiddenlake_network "github.com/number571/hidden-lake/pkg/network"
	hl_adapters "github.com/number571/hidden-lake/pkg/network/adapters"
	"github.com/number571/hidden-lake/pkg/network/adapters/tcp"
	"github.com/number571/hidden-lake/pkg/network/request"
	"github.com/number571/hidden-lake/pkg/network/response"
	testutils "github.com/number571/hidden-lake/test/utils"
)

const (
	tcMessageSize   = (8 << 10)
	tcWorkSize      = 10
	tcQueuePeriod   = 5_000
	tcFetchTimeout  = 30_000
	tcQueueCapacity = 32
)

var (
	tgPrivKey1 = asymmetric.NewPrivKey()
	tgPrivKey2 = asymmetric.NewPrivKey()
	tgPrivKey3 = asymmetric.NewPrivKey()
)

const (
	tcServiceAddressInHLS = "hidden-echo-service"
	tcPathDBTemplate      = "database_test_%d.db"
	tcPathConfigTemplate  = "config_test_%d.yml"
)

var (
	tcConfig = fmt.Sprintf(`settings:
  crypto_scheme_type: hybrid
  message_size_bytes: 8192
  work_size_bits: 22
  fetch_timeout_ms: 60000
  queue_period_ms: 1000
  network_key: test
address:
  external: 9990
  internal: 9991
friends:
  test_recvr: %s
  test_name1: %s
services:
  test_service1: 1111
  test_service2: 2222
  test_service3: 3333
`,
		tgPrivKey1.GetPubKey().ToString(),
		tgPrivKey2.GetPubKey().ToString(),
	)
)

func TestError(t *testing.T) {
	t.Parallel()

	str := "value"
	err := &SError{str}
	if err.Error() != errPrefix+str {
		t.Fatal("incorrect err.Error()")
	}
}

func testStartServerHTTP(addr uint16) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/echo", testEchoPage)

	srv := &http.Server{
		Addr:        fmt.Sprintf("localhost:%d", addr),
		Handler:     http.TimeoutHandler(mux, time.Minute/2, "timeout"),
		ReadTimeout: time.Second,
	}

	go func() { _ = srv.ListenAndServe() }()

	return srv
}

func testEchoPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req struct {
		FMessage string `json:"message"`
	}

	var resp struct {
		FEcho  string `json:"echo"`
		FError int    `json:"error"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		resp.FError = 1
		_ = json.NewEncoder(w).Encode(resp)
		return
	}

	resp.FEcho = req.FMessage
	_ = json.NewEncoder(w).Encode(resp)
}

func testAllCreate(cfgPath, dbPath string, srvAddr uint16) (config.IWrapper, anonymity.INode, context.Context, context.CancelFunc, *http.Server) {
	wcfg := testNewWrapper(cfgPath)
	node, ctx, cancel := testRunNewNode(dbPath, 0, func(ctx context.Context, i anonymity.INode, ik layer2.IParticipantKey, b []byte) ([]byte, error) {
		return nil, nil
	})
	srvc := testRunService(ctx, wcfg, node, srvAddr)
	time.Sleep(200 * time.Millisecond)
	return wcfg, node, ctx, cancel, srvc
}

func testAllFree(node anonymity.INode, cancel context.CancelFunc, srv *http.Server, pathCfg, pathDB string) {
	defer func() {
		_ = os.RemoveAll(pathDB)
		_ = os.RemoveAll(pathCfg)
	}()
	cancel()
	closer := closer.NewCloser(
		srv,
		node.GetKVDatabase(),
	)
	_ = closer.Close()
}

func testRunService(ctx context.Context, wcfg config.IWrapper, node anonymity.INode, addr uint16) *http.Server {
	mux := http.NewServeMux()

	logger := logger.NewLogger(
		logger.NewSettings(&logger.SSettings{}),
		func(_ logger.ILogArg) string { return "" },
	)

	epClients := []hla_http_client.IClient{
		&tsClient{},
	}

	cfg := wcfg.GetConfig()
	hlNode := &tsHiddenLakeNode{node}

	mux.HandleFunc(pkg_settings.CHandleIndexPath, HandleIndexAPI(logger))
	mux.HandleFunc(pkg_settings.CHandleConfigSettingsPath, HandleConfigSettingsAPI(wcfg, logger, node))
	mux.HandleFunc(pkg_settings.CHandleConfigConnectsPath, HandleConfigConnectsAPI(ctx, logger, epClients))
	mux.HandleFunc(pkg_settings.CHandleConfigFriendsPath, HandleConfigFriendsAPI(wcfg, logger, node))
	mux.HandleFunc(pkg_settings.CHandleNetworkOnlinePath, HandleNetworkOnlineAPI(ctx, logger, epClients))
	mux.HandleFunc(pkg_settings.CHandleNetworkRequestPath, HandleNetworkRequestAPI(ctx, cfg, logger, hlNode))

	srv := &http.Server{
		Addr:        fmt.Sprintf("localhost:%d", addr),
		Handler:     http.TimeoutHandler(mux, time.Minute/2, "timeout"),
		ReadTimeout: time.Second,
	}

	go func() { _ = srv.ListenAndServe() }()
	return srv
}

func testNewWrapper(cfgPath string) config.IWrapper {
	_ = os.WriteFile(cfgPath, []byte(tcConfig), 0600)
	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		panic(err)
	}
	return config.NewWrapper(cfg)
}

func testRunNewNode(dbPath string, addr uint16, handlerF anonymity.IHandlerF) (anonymity.INode, context.Context, context.CancelFunc) {
	_ = os.RemoveAll(dbPath)
	node := testNewNode(dbPath, addr, handlerF)
	ctx, cancel := context.WithCancel(context.Background())
	go func() { _ = node.Run(ctx) }()
	return node, ctx, cancel
}

func testNewNode(dbPath string, addr uint16, handlerF anonymity.IHandlerF) anonymity.INode {
	node := anonymity.NewNode(
		anonymity.NewSettings(&anonymity.SSettings{
			FServiceName:  "TEST",
			FFetchTimeout: time.Minute,
		}),
		handlerF,
		logger.NewLogger(
			logger.NewSettings(&logger.SSettings{}),
			func(_ logger.ILogArg) string { return "" },
		),
		tcp.NewTCPAdapter(
			tcp.NewSettings(&tcp.SSettings{
				FAdapterSettings: hl_adapters.NewSettings(&hl_adapters.SSettings{
					FWorkSizeBits:     tcWorkSize,
					FMessageSizeBytes: tcMessageSize,
				}),
				FServeSettings: &tcp.SServeSettings{
					FAddress: func() string {
						if addr == 0 {
							return ""
						}
						return fmt.Sprintf("localhost:%d", addr)
					}(),
				},
			}),
			cache.NewLRUCache(build.GetSettings().FStorageManager.FCacheHashesCap),
			func() []string { return nil },
		),
		func() database.IKVDatabase {
			db, err := database.NewKVDatabase(dbPath)
			if err != nil {
				panic(err)
			}
			return db
		}(),
		layer2.NewKeysContainer(),
		queue.NewQBProblemProcessor(
			queue.NewSettings(&queue.SSettings{
				FMessageConstructSettings: layer1.NewConstructSettings(&layer1.SConstructSettings{
					ISettings: layer1.NewSettings(&layer1.SSettings{
						FWorkSizeBits: tcWorkSize,
					}),
				}),
				FQueuePeriod:  500 * time.Millisecond,
				FConsumersCap: 1,
				FQueuePoolCap: [2]uint64{tcQueueCapacity, tcQueueCapacity},
			}),
			func() layer2.IScheme {
				scheme, _ := hybrid.NewScheme(tgPrivKey1, tcMessageSize-layer1.CMessageHeadSize)
				return scheme
			}(),
		),
	)
	return node
}

type tsWrapper struct {
	fEditorOK bool
}

func newTsWrapper(pEditorOK bool) *tsWrapper {
	return &tsWrapper{
		fEditorOK: pEditorOK,
	}
}

func (p *tsWrapper) GetConfig() config.IConfig { return &tsConfig{} }
func (p *tsWrapper) GetEditor() config.IEditor { return &tsEditor{p.fEditorOK} }

type tsEditor struct {
	fEditorOK bool
}

func (p *tsEditor) UpdateConnections([]string) error {
	if !p.fEditorOK {
		return errors.New("some error") //nolint: err113
	}
	return nil
}
func (p *tsEditor) UpdateFriends(map[string]scheme.IParticipantKey) error {
	if !p.fEditorOK {
		return errors.New("some error") //nolint: err113
	}
	return nil
}

type tsConfig struct {
	fServiceAddr uint16
}

type tsConfigSettings struct {
}

func (p *tsConfig) GetSettings() config.IConfigSettings {
	return &tsConfigSettings{}
}

func (p *tsConfigSettings) GetWorkSizeBits() uint64                 { return 0 }
func (p *tsConfigSettings) GetNetworkKey() string                   { return "" }
func (p *tsConfigSettings) GetCryptoSchemeType() scheme.ISchemeType { return scheme.CHybridScheme }
func (p *tsConfigSettings) GetAnonymityAlgType() alg.IAlgType       { return alg.CQBPAlg }
func (p *tsConfigSettings) GetMessageSizeBytes() uint64             { return 0 }
func (p *tsConfigSettings) GetFetchTimeout() time.Duration          { return 0 }
func (p *tsConfigSettings) GetQueuePeriod() time.Duration           { return 0 }
func (p *tsConfigSettings) GetPowParallel() uint64                  { return 0 }
func (p *tsConfigSettings) GetQBPConsumers() uint64                 { return 0 }

func (p *tsConfig) GetQueuePoolCap() [2]uint64      { return [2]uint64{} }
func (p *tsConfig) GetLogging() std_logger.ILogging { return nil }
func (p *tsConfig) GetAddress() config.IAddress     { return nil }
func (p *tsConfig) GetFriends() map[string]scheme.IParticipantKey {
	return map[string]scheme.IParticipantKey{
		"abc": scheme.NewParticipantKey(scheme.CHybridScheme, tgPrivKey2.GetPubKey()),
	}
}
func (p *tsConfig) GetEndpoints() []uint16 { return nil }
func (p *tsConfig) GetService(s string) (uint16, bool) {
	if s == "hidden-some-host-ok" {
		return p.fServiceAddr, true
	}
	if s == "hidden-some-host-failed" {
		return testutils.TcUnknownHost, true
	}
	return 0, false
}

var (
	_ hiddenlake_network.IHiddenLakeNode = &tsHLNode{}
)

type tsHLNode struct {
	tsNode *tsNode
}

func newTsHiddenLakeNode(tsNode *tsNode) *tsHLNode {
	return &tsHLNode{tsNode: tsNode}
}

func (p *tsHLNode) Run(context.Context) error      { return nil }
func (p *tsHLNode) GetOriginNode() anonymity.INode { return p.tsNode }

func (p *tsHLNode) SendRequest(ctx context.Context, k layer2.IParticipantKey, r request.IRequest) error {
	return p.tsNode.SendPayload(ctx, k, r.ToBytes())
}

func (p *tsHLNode) FetchRequest(
	ctx context.Context,
	k layer2.IParticipantKey,
	r request.IRequest,
) (response.IResponse, error) {
	b, err := p.tsNode.FetchPayload(ctx, k, r.ToBytes())
	if err != nil {
		return nil, err
	}
	return response.LoadResponse(b)
}

var (
	_ anonymity.INode = &tsNode{}
)

func newTsNode(pFetchOK, pSendOK, pLoadResponseOK bool) *tsNode {
	return &tsNode{
		fFetchOK:        pFetchOK,
		fSendOK:         pSendOK,
		fLoadResponseOK: pLoadResponseOK,
	}
}

var (
	_ tcp.ITCPAdapter        = &tsTCPAdapter{}
	_ connkeeper.IConnKeeper = &tsConnKeeper{}
)

type tsTCPAdapter struct {
	fConnectionsOK bool
}
type tsConnKeeper struct {
	fConnectionsOK bool
}

func (p *tsTCPAdapter) Produce(context.Context, layer1.IMessage) error   { return nil }
func (p *tsTCPAdapter) Consume(context.Context) (layer1.IMessage, error) { return nil, nil }
func (p *tsTCPAdapter) WithLogger(_ string, _ logger.ILogger) tcp.ITCPAdapter {
	return p
}
func (p *tsTCPAdapter) GetConnKeeper() connkeeper.IConnKeeper {
	return &tsConnKeeper{p.fConnectionsOK}
}
func (p *tsTCPAdapter) Run(context.Context) error { return nil }

func (p *tsConnKeeper) GetSettings() connkeeper.ISettings { return nil }
func (p *tsConnKeeper) GetNetworkNode() network.INode {
	return &tsNetworkNode{fConnectionsOK: p.fConnectionsOK}
}
func (p *tsConnKeeper) Run(context.Context) error { return nil }

type tsNode struct {
	fConnectionsOK  bool
	fFetchOK        bool
	fSendOK         bool
	fLoadResponseOK bool
}

func (p *tsNode) Run(context.Context) error                              { return nil }
func (p *tsNode) HandleFunc(uint32, anonymity.IHandlerF) anonymity.INode { return p }
func (p *tsNode) GetAdapter() adapters.IAdapter {
	return &tsTCPAdapter{p.fConnectionsOK}
}

func (p *tsNode) GetLogger() logger.ILogger {
	return logger.NewLogger(
		logger.NewSettings(&logger.SSettings{}),
		func(_ logger.ILogArg) string {
			return ""
		},
	)
}
func (p *tsNode) GetSettings() anonymity.ISettings {
	return anonymity.NewSettings(&anonymity.SSettings{
		FServiceName:  "_",
		FFetchTimeout: time.Second,
	})
}
func (p *tsNode) GetKVDatabase() database.IKVDatabase { return nil }
func (p *tsNode) GetNetworkNode() network.INode       { return &tsNetworkNode{p.fConnectionsOK} }
func (p *tsNode) GetQBProcessor() queue.IQBProblemProcessor {
	return queue.NewQBProblemProcessor(
		queue.NewSettings(&queue.SSettings{
			FMessageConstructSettings: layer1.NewConstructSettings(&layer1.SConstructSettings{
				ISettings: layer1.NewSettings(&layer1.SSettings{}),
			}),
			FQueuePeriod:  5_000,
			FConsumersCap: 1,
			FQueuePoolCap: [2]uint64{16, 16},
		}),
		func() layer2.IScheme {
			scheme, _ := hybrid.NewScheme(asymmetric.NewPrivKey(), 8192)
			return scheme
		}(),
	)
}

func (p *tsNode) GetKeysContainer() layer2.IKeysContainer { return layer2.NewKeysContainer() }

func (p *tsNode) SendPayload(context.Context, layer2.IParticipantKey, []byte) error {
	if !p.fSendOK {
		return errors.New("some error") //nolint: err113
	}
	return nil
}
func (p *tsNode) FetchPayload(context.Context, layer2.IParticipantKey, []byte) ([]byte, error) {
	if !p.fFetchOK {
		return nil, errors.New("some error") //nolint: err113
	}
	if !p.fLoadResponseOK {
		return []byte{123}, nil
	}
	return response.NewResponseBuilder().WithCode(200).Build().ToBytes(), nil
}

var (
	_ network.INode = &tsNetworkNode{}
)

type tsNetworkNode struct {
	fConnectionsOK bool
}

func (p *tsNetworkNode) Close() error                                       { return nil }
func (p *tsNetworkNode) Run(context.Context) error                          { return nil }
func (p *tsNetworkNode) HandleFunc(uint32, network.IHandlerF) network.INode { return nil }

func (p *tsNetworkNode) GetSettings() network.ISettings {
	return network.NewSettings(&network.SSettings{
		FConnSettings: conn.NewSettings(&conn.SSettings{
			FLimitMessageSizeBytes: 1,
			FWaitReadTimeout:       time.Second,
			FDialTimeout:           time.Second,
			FReadTimeout:           time.Second,
			FWriteTimeout:          time.Second,
			FMessageSettings: layer1.NewSettings(&layer1.SSettings{
				FWorkSizeBits: 1,
				FNetworkKey:   "_",
			}),
		}),
		FMaxConnects:  1,
		FReadTimeout:  time.Second,
		FWriteTimeout: time.Second,
	})
}

func (p *tsNetworkNode) GetCacheSetter() cache.ICacheSetter { return nil }

func (p *tsNetworkNode) GetConnections() map[string]conn.IConn {
	return map[string]conn.IConn{
		"127.0.0.1:9999": nil,
	}
}
func (p *tsNetworkNode) AddConnection(context.Context, string) error { return nil }
func (p *tsNetworkNode) DelConnection(string) error {
	if !p.fConnectionsOK {
		return errors.New("some error") //nolint: err113
	}
	return nil
}

func (p *tsNetworkNode) BroadcastMessage(context.Context, layer1.IMessage) error { return nil }

type tsHiddenLakeNode struct {
	fAnon anonymity.INode
}

func (p *tsHiddenLakeNode) GetOriginNode() anonymity.INode {
	return p.fAnon
}

func (p *tsHiddenLakeNode) Run(_ context.Context) error {
	return nil
}

func (p *tsHiddenLakeNode) SendRequest(
	pCtx context.Context,
	pPubKey layer2.IParticipantKey,
	pRequest request.IRequest,
) error {
	return p.fAnon.SendPayload(
		pCtx,
		pPubKey,
		pRequest.ToBytes(),
	)
}

func (p *tsHiddenLakeNode) FetchRequest(
	pCtx context.Context,
	pPubKey layer2.IParticipantKey,
	pRequest request.IRequest,
) (response.IResponse, error) {
	rspBytes, err := p.fAnon.FetchPayload(
		pCtx,
		pPubKey,
		pRequest.ToBytes(),
	)
	if err != nil {
		return nil, err
	}
	return response.LoadResponse(rspBytes)
}
