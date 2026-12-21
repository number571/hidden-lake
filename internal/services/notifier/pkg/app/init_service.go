package app

import (
	"context"
	"net/http"
	"os"

	"github.com/number571/hidden-lake/build"
	"github.com/number571/hidden-lake/internal/services/notifier/internal/handler"
	"github.com/number571/hidden-lake/internal/services/notifier/internal/handler/incoming"
	"github.com/number571/hidden-lake/internal/services/notifier/pkg/app/config"
	hls_notifier_settings "github.com/number571/hidden-lake/internal/services/notifier/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/broker"
	"github.com/number571/hidden-lake/internal/utils/middleware"
	"github.com/number571/hidden-lake/pkg/api"
	hlk_client "github.com/number571/hidden-lake/pkg/api/kernel/client"
)

func (p *sApp) initExternalServiceHTTP(
	pCtx context.Context,
	pConfig config.IConfig,
	pMsgBroker broker.IDataBroker,
) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		hls_notifier_settings.CNotifyPath,
		incoming.HandleIncomingNotifyHTTP(pCtx, p.fHTTPLogger, pConfig, pMsgBroker),
	) // POST

	buildSettings := build.GetSettings()
	timeoutHandler := http.TimeoutHandler(mux, buildSettings.GetHttpHandleTimeout(), "handle timeout")

	authToken := os.Getenv(api.CEnvKeyAuthToken)
	authHandler := middleware.AuthMiddlewareHandler(authToken, timeoutHandler)

	p.fExtServiceHTTP = &http.Server{
		Addr:         p.fConfig.GetAddress().GetExternal(),
		Handler:      authHandler,
		ReadTimeout:  buildSettings.GetHttpReadTimeout(),
		WriteTimeout: buildSettings.GetHttpHandleTimeout(),
	}
}

func (p *sApp) initInternalServiceHTTP(
	pCtx context.Context,
	pHlkClient hlk_client.IClient,
	pMsgBroker broker.IDataBroker,
) {
	buildSettings := build.GetSettings()
	mux := http.NewServeMux()

	mux.HandleFunc(
		hls_notifier_settings.CHandleIndexPath,
		handler.HandleIndexAPI(p.fHTTPLogger),
	) // GET

	mux.HandleFunc(
		hls_notifier_settings.CHandleChanNotifyPath,
		handler.HandleChanNotifyAPI(pCtx, p.fHTTPLogger, pHlkClient),
	) // POST

	mux.HandleFunc(
		hls_notifier_settings.CHandleChanListenPath,
		handler.HandleChanListenAPI(pCtx, p.fHTTPLogger, pMsgBroker),
	) // GET

	callbackTimeout := buildSettings.GetHttpCallbackTimeout()
	timeoutHandler := http.TimeoutHandler(mux, callbackTimeout, "handle timeout")

	authToken := os.Getenv(api.CEnvKeyAuthToken)
	authHandler := middleware.AuthMiddlewareHandler(authToken, timeoutHandler)

	p.fIntServiceHTTP = &http.Server{ //nolint: gosec
		Addr:         p.fConfig.GetAddress().GetInternal(),
		Handler:      authHandler,
		ReadTimeout:  buildSettings.GetHttpCallbackTimeout(),
		WriteTimeout: buildSettings.GetHttpCallbackTimeout(),
	}
}
