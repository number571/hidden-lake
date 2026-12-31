package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sync"

	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/go-peer/pkg/state"
	"github.com/number571/go-peer/pkg/types"
	"github.com/number571/hidden-lake/build"
	"github.com/number571/hidden-lake/internal/services/publisher/internal/database"
	"github.com/number571/hidden-lake/internal/services/publisher/internal/handler/process"
	"github.com/number571/hidden-lake/internal/services/publisher/pkg/app/config"

	pkg_config "github.com/number571/hidden-lake/internal/services/publisher/pkg/config"
	hls_publisher_settings "github.com/number571/hidden-lake/internal/services/publisher/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/api"
	"github.com/number571/hidden-lake/internal/utils/broker"
	"github.com/number571/hidden-lake/internal/utils/closer"
	http_logger "github.com/number571/hidden-lake/internal/utils/logger/http"
	std_logger "github.com/number571/hidden-lake/internal/utils/logger/std"
	internal_types "github.com/number571/hidden-lake/internal/utils/types"
	pkg_api "github.com/number571/hidden-lake/pkg/api"
	hlk_client "github.com/number571/hidden-lake/pkg/api/kernel/client"
)

var (
	_ types.IRunner = &sApp{}
)

type sApp struct {
	fState state.IState

	fConfig config.IConfig
	fPathTo string

	fDatabase       database.IKVDatabase
	fIntServiceHTTP *http.Server
	fExtServiceHTTP *http.Server

	fHTTPLogger logger.ILogger
	fStdfLogger logger.ILogger
}

func NewApp(
	pCfg config.IConfig,
	pPathTo string,
) types.IRunner {
	logging := pCfg.GetLogging()

	var (
		httpLogger = std_logger.NewStdLogger(logging, http_logger.GetLogFunc())
		stdfLogger = std_logger.NewStdLogger(logging, std_logger.GetLogFunc())
	)

	return &sApp{
		fState:      state.NewBoolState(),
		fConfig:     pCfg,
		fPathTo:     pPathTo,
		fHTTPLogger: httpLogger,
		fStdfLogger: stdfLogger,
	}
}

func (p *sApp) Run(pCtx context.Context) error {
	services := []internal_types.IServiceF{
		p.runExternalListenerHTTP,
		p.runInternalListenerHTTP,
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

		msgBroker := broker.NewDataBroker(256, 256)
		processManager := process.NewPublishProcessManager()

		authToken := os.Getenv(pkg_api.CEnvKeyAuthToken)
		hlkClient := hlk_client.NewClient(
			p.fConfig.GetConnection(),
			authToken,
			api.NewHTTPClient(build.GetSettings().GetHttpCallbackTimeout()),
		)

		p.initExternalServiceHTTP(pCtx, authToken, msgBroker)
		p.initInternalServiceHTTP(pCtx, authToken, hlkClient, msgBroker, processManager)

		d, _ := encoding.SerializeJSON(pkg_config.GetConfigSettings(p.fConfig))
		p.fStdfLogger.PushInfo(fmt.Sprintf(
			"%s is started; %s",
			hls_publisher_settings.GetAppShortNameFMT(),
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
			hls_publisher_settings.GetAppShortNameFMT(),
		))
		return p.stop()
	}
}

func (p *sApp) runInternalListenerHTTP(pCtx context.Context, wg *sync.WaitGroup, pChErr chan<- error) {
	defer wg.Done()
	defer func() { <-pCtx.Done() }()

	if p.fConfig.GetAddress().GetInternal() == "" {
		return
	}

	go func() {
		err := p.fIntServiceHTTP.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			pChErr <- err
			return
		}
	}()
}

func (p *sApp) runExternalListenerHTTP(pCtx context.Context, wg *sync.WaitGroup, pChErr chan<- error) {
	defer wg.Done()
	defer func() { <-pCtx.Done() }()

	if p.fConfig.GetAddress().GetExternal() == "" {
		return
	}

	go func() {
		err := p.fExtServiceHTTP.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			pChErr <- err
			return
		}
	}()
}

func (p *sApp) stop() error {
	closer := closer.NewCloser(
		p.fIntServiceHTTP,
		p.fExtServiceHTTP,
		p.fDatabase,
	)
	if err := closer.Close(); err != nil {
		return errors.Join(ErrClose, err)
	}
	return nil
}
