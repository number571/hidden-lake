package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/go-peer/pkg/state"
	"github.com/number571/go-peer/pkg/storage/cache"
	"github.com/number571/go-peer/pkg/storage/database"
	"github.com/number571/go-peer/pkg/types"
	"github.com/number571/hidden-lake/build"
	"github.com/number571/hidden-lake/internal/adapters/udpdht/pkg/app/config"
	hla_udpdht_config "github.com/number571/hidden-lake/internal/adapters/udpdht/pkg/config"
	hla_udpdht_settings "github.com/number571/hidden-lake/internal/adapters/udpdht/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/closer"
	anon_logger "github.com/number571/hidden-lake/internal/utils/logger/anon"
	http_logger "github.com/number571/hidden-lake/internal/utils/logger/http"
	std_logger "github.com/number571/hidden-lake/internal/utils/logger/std"
	internal_types "github.com/number571/hidden-lake/internal/utils/types"
	"github.com/number571/hidden-lake/pkg/api"
	"github.com/number571/hidden-lake/pkg/network/adapters"
	hla_http "github.com/number571/hidden-lake/pkg/network/adapters/http"
	hla_udpdht "github.com/number571/hidden-lake/pkg/network/adapters/udpdht"
)

var (
	_ types.IRunner = &sApp{}
)

type sApp struct {
	fState   state.IState
	fWrapper config.IWrapper

	fPathTo   string
	fDatabase database.IKVDatabase

	fAnonLogger logger.ILogger
	fHTTPLogger logger.ILogger
	fStdfLogger logger.ILogger

	fIntAdapter hla_http.IHTTPAdapter
	fExtAdapter hla_udpdht.IUDPDHTAdapter
}

func NewApp(pCfg config.IConfig, pPathTo string) types.IRunner {
	var (
		logging       = pCfg.GetLogging()
		cfgSettings   = pCfg.GetSettings()
		buildSettings = build.GetSettings()
	)

	lruCache := cache.NewLRUCache(buildSettings.FStorageManager.FCacheHashesCap)

	messageSizeBytes := cfgSettings.GetMessageSizeBytes()
	if messageSizeBytes == 0 {
		messageSizeBytes = hla_udpdht.CLimitMessageSizeBytes
	}
	adaptersSettings := adapters.NewSettings(&adapters.SSettings{
		FMessageSizeBytes: messageSizeBytes,
		FWorkSizeBits:     cfgSettings.GetWorkSizeBits(),
		FNetworkKey:       cfgSettings.GetNetworkKey(),
	})

	return &sApp{
		fState:      state.NewBoolState(),
		fPathTo:     pPathTo,
		fWrapper:    config.NewWrapper(pCfg),
		fAnonLogger: std_logger.NewStdLogger(logging, anon_logger.GetLogFunc()),
		fStdfLogger: std_logger.NewStdLogger(logging, std_logger.GetLogFunc()),
		fHTTPLogger: std_logger.NewStdLogger(logging, http_logger.GetLogFunc()),
		fExtAdapter: hla_udpdht.NewUDPDHTAdapter(
			hla_udpdht.NewSettings(&hla_udpdht.SSettings{
				FAdapterSettings: adaptersSettings,
				FServeSettings: &hla_udpdht.SServeSettings{
					FAddress:               pCfg.GetAddress().GetExternal(),
					FBootstrapAddrsEnabled: cfgSettings.GetBootstrapAddrsEnabled(),
					FBootstrapAddrs:        pCfg.GetBootstrapAddrs(),
					FRegisterPeriod:        cfgSettings.GetRegisterPeriod(),
					FFinderPeriod:          cfgSettings.GetFinderPeriod(),
					FCleanerPeriod:         cfgSettings.GetCleanerPeriod(),
					FKeepAlivePeriod:       cfgSettings.GetKeepAlivePeriod(),
				},
			}),
			lruCache,
			func() []string { return pCfg.GetConnections() },
		),
		fIntAdapter: hla_http.NewHTTPAdapter(
			hla_http.NewSettings(&hla_http.SSettings{
				FAdapterSettings: adaptersSettings,
				FServeSettings: &hla_http.SServeSettings{
					FAddress:       fmt.Sprintf("localhost:%d", pCfg.GetAddress().GetInternal()),
					FAuthToken:     os.Getenv(api.CEnvKeyAuthToken),
					FSubscribeID:   fmt.Sprintf("%s-%s", hla_udpdht_settings.CAppShortName, random.NewRandom().GetString(16)),
					FReadTimeout:   buildSettings.GetHttpReadTimeout(),
					FHandleTimeout: buildSettings.GetHttpHandleTimeout(),
					FDataBrokerParams: [2]uint64{
						buildSettings.FNetworkManager.FMessageBuffer,
						buildSettings.FNetworkManager.FConnNumLimit,
					},
				},
			}),
			lruCache,
			func() []string {
				endpoints := pCfg.GetEndpoints()
				result := make([]string, 0, len(endpoints))
				for _, v := range endpoints {
					result = append(result, fmt.Sprintf("localhost:%d", v))
				}
				return result
			},
		),
	}
}

func (p *sApp) Run(pCtx context.Context) error {
	services := []internal_types.IServiceF{
		p.runExtAdapter,
		p.runIntAdapter,
		p.runExtRelayer,
		p.runIntRelayer,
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
		return errors.Join(ErrService, err)
	}
}

func (p *sApp) enable(pCtx context.Context) state.IStateF {
	return func() error {
		if err := p.initDatabase(); err != nil {
			return errors.Join(ErrInitDB, err)
		}

		p.initLoggers()
		p.initHandlers(pCtx)

		d, _ := encoding.SerializeJSON(hla_udpdht_config.GetConfigSettings(p.fWrapper.GetConfig()))
		p.fStdfLogger.PushInfo(fmt.Sprintf(
			"%s is started; %s",
			hla_udpdht_settings.GetAppShortNameFMT(),
			d,
		))
		return nil
	}
}

func (p *sApp) disable(pCancel context.CancelFunc, pWg *sync.WaitGroup) state.IStateF {
	return func() error {
		pCancel()
		pWg.Wait() // wait canceled context

		p.fStdfLogger.PushInfo(fmt.Sprintf( //nolint: perfsprint
			"%s is stopped",
			hla_udpdht_settings.GetAppShortNameFMT(),
		))
		return p.stop()
	}
}

func (p *sApp) runExtAdapter(pCtx context.Context, wg *sync.WaitGroup, pChErr chan<- error) {
	defer wg.Done()

	if err := p.fExtAdapter.Run(pCtx); err != nil {
		pChErr <- err
		return
	}
}

func (p *sApp) runIntAdapter(pCtx context.Context, wg *sync.WaitGroup, pChErr chan<- error) {
	defer wg.Done()

	if err := p.fIntAdapter.Run(pCtx); err != nil {
		pChErr <- err
		return
	}
}

func (p *sApp) runExtRelayer(pCtx context.Context, wg *sync.WaitGroup, pChErr chan<- error) {
	defer wg.Done()

	for {
		select {
		case <-pCtx.Done():
			pChErr <- pCtx.Err()
			return
		default:
			// TCP (connections) -> HTTP (endpoints), TCP (connections)
			msg, err := p.fExtAdapter.Consume(pCtx)
			if err != nil {
				continue
			}
			if err := p.setIntoDB(msg); err != nil {
				continue
			}
			_ = p.fIntAdapter.Produce(pCtx, msg)
			_ = p.fExtAdapter.Produce(pCtx, msg)
		}
	}
}

func (p *sApp) runIntRelayer(pCtx context.Context, wg *sync.WaitGroup, pChErr chan<- error) {
	defer wg.Done()

	for {
		select {
		case <-pCtx.Done():
			pChErr <- pCtx.Err()
			return
		default:
			// HTTP (endpoints) -> TCP (connections)
			msg, err := p.fIntAdapter.Consume(pCtx)
			if err != nil {
				continue
			}
			if err := p.setIntoDB(msg); err != nil {
				continue
			}
			_ = p.fExtAdapter.Produce(pCtx, msg)
		}
	}
}

func (p *sApp) setIntoDB(msg layer1.IMessage) error {
	_, err := p.fDatabase.Get(msg.GetHash())
	if err == nil {
		return ErrExist
	}
	if !errors.Is(err, database.ErrNotFound) {
		return err
	}
	return p.fDatabase.Set(msg.GetHash(), []byte{})
}

func (p *sApp) stop() error {
	closer := closer.NewCloser(p.fDatabase)
	if err := closer.Close(); err != nil {
		return errors.Join(ErrClose, err)
	}
	return nil
}
