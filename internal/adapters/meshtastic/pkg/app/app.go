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
	"github.com/number571/hidden-lake/internal/adapters/meshtastic/pkg/app/config"
	hla_meshtastic_config "github.com/number571/hidden-lake/internal/adapters/meshtastic/pkg/config"
	hla_meshtastic_settings "github.com/number571/hidden-lake/internal/adapters/meshtastic/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/closer"
	anon_logger "github.com/number571/hidden-lake/internal/utils/logger/anon"
	http_logger "github.com/number571/hidden-lake/internal/utils/logger/http"
	std_logger "github.com/number571/hidden-lake/internal/utils/logger/std"
	internal_types "github.com/number571/hidden-lake/internal/utils/types"
	"github.com/number571/hidden-lake/pkg/api"
	"github.com/number571/hidden-lake/pkg/network/adapters"
	hla_http "github.com/number571/hidden-lake/pkg/network/adapters/http"
	hla_meshtastic "github.com/number571/hidden-lake/pkg/network/adapters/meshtastic"
)

var (
	_ types.IRunner = &sApp{}
)

type sApp struct {
	fState  state.IState
	fConfig config.IConfig

	fPathTo   string
	fDatabase database.IKVDatabase

	fAnonLogger logger.ILogger
	fHTTPLogger logger.ILogger
	fStdfLogger logger.ILogger

	fIntAdapter hla_http.IHTTPAdapter
	fExtAdapter hla_meshtastic.IMeshtasticAdapter
}

func NewApp(
	pCfg config.IConfig,
	pPathTo string,
) types.IRunner {
	var (
		logging       = pCfg.GetLogging()
		cfgSettings   = pCfg.GetSettings()
		buildSettings = build.GetSettings()
	)

	lruCache := cache.NewLRUCache(buildSettings.FStorageManager.FCacheHashesCap)

	messageSizeBytes := cfgSettings.GetMessageSizeBytes()
	if messageSizeBytes == 0 {
		messageSizeBytes = hla_meshtastic.CLimitMessageSizeBytes
	}
	adaptersSettings := adapters.NewSettings(&adapters.SSettings{
		FMessageSizeBytes: messageSizeBytes,
		FWorkSizeBits:     0, // constant
		FNetworkKey:       cfgSettings.GetNetworkKey(),
	})

	return &sApp{
		fState:      state.NewBoolState(),
		fPathTo:     pPathTo,
		fConfig:     pCfg,
		fAnonLogger: std_logger.NewStdLogger(logging, anon_logger.GetLogFunc()),
		fStdfLogger: std_logger.NewStdLogger(logging, std_logger.GetLogFunc()),
		fHTTPLogger: std_logger.NewStdLogger(logging, http_logger.GetLogFunc()),
		fExtAdapter: hla_meshtastic.NewMeshtasticAdapter(
			hla_meshtastic.NewSettings(&hla_meshtastic.SSettings{
				FAdapterSettings: adaptersSettings,
				FServeSettings: &hla_meshtastic.SServeSettings{
					FConnection:   pCfg.GetAddress().GetExternal(),
					FMaxDelayTime: pCfg.GetSettings().GetMaxDelayTime(),
				},
			}),
			lruCache,
		),
		fIntAdapter: hla_http.NewHTTPAdapter(
			hla_http.NewSettings(&hla_http.SSettings{
				FAdapterSettings: adaptersSettings,
				FServeSettings: &hla_http.SServeSettings{
					FAddress:       fmt.Sprintf("localhost:%d", pCfg.GetAddress().GetInternal()),
					FAuthToken:     os.Getenv(api.CEnvKeyAuthToken),
					FSubscribeID:   fmt.Sprintf("%s-%s", hla_meshtastic_settings.CAppShortName, random.NewRandom().GetString(16)),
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
		p.runIntAdapter,
		p.runExtAdapter,
		p.runIntRelayer,
		p.runExtRelayer,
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

		d, _ := encoding.SerializeJSON(hla_meshtastic_config.GetConfigSettings(p.fConfig))
		p.fStdfLogger.PushInfo(fmt.Sprintf(
			"%s is started; %s",
			hla_meshtastic_settings.GetAppShortNameFMT(),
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
			hla_meshtastic_settings.GetAppShortNameFMT(),
		))
		return p.stop()
	}
}

func (p *sApp) runIntAdapter(pCtx context.Context, wg *sync.WaitGroup, pChErr chan<- error) {
	defer wg.Done()

	if err := p.fIntAdapter.Run(pCtx); err != nil {
		pChErr <- err
		return
	}
}

func (p *sApp) runExtAdapter(pCtx context.Context, wg *sync.WaitGroup, pChErr chan<- error) {
	defer wg.Done()

	if err := p.fExtAdapter.Run(pCtx); err != nil {
		pChErr <- err
		return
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
			// HTTP (endpoints) -> Meshtastic/LoRa (connections)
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

func (p *sApp) runExtRelayer(pCtx context.Context, wg *sync.WaitGroup, pChErr chan<- error) {
	defer wg.Done()

	for {
		select {
		case <-pCtx.Done():
			pChErr <- pCtx.Err()
			return
		default:
			// Meshtastic/LoRa (connections) -> HTTP (endpoints)
			msg, err := p.fExtAdapter.Consume(pCtx)
			if err != nil {
				continue
			}
			if err := p.setIntoDB(msg); err != nil {
				continue
			}
			_ = p.fIntAdapter.Produce(pCtx, msg)
			// not used: p.fExtAdapter.Produce(pCtx, msg)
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
