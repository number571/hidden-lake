package app

import (
	"context"
	"fmt"
	"net/http"

	"github.com/number571/hidden-lake/build"
	"github.com/number571/hidden-lake/internal/services/notifier/internal/handler"
	"github.com/number571/hidden-lake/internal/services/notifier/internal/handler/incoming"
	"github.com/number571/hidden-lake/internal/services/notifier/pkg/app/config"
	hls_notifier_settings "github.com/number571/hidden-lake/internal/services/notifier/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/broker"
	"github.com/number571/hidden-lake/internal/utils/middleware"
	hlk_client "github.com/number571/hidden-lake/pkg/api/kernel/client"
)

func (p *sApp) initExternalServiceHTTP(
	pCtx context.Context,
	pAuthToken string,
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

	p.fExtServiceHTTP = &http.Server{
		Addr:         fmt.Sprintf("localhost:%d", p.fConfig.GetAddress().GetExternal()),
		Handler:      p.withMiddlewaresHandler(timeoutHandler, true, pAuthToken),
		ReadTimeout:  buildSettings.GetHttpReadTimeout(),
		WriteTimeout: buildSettings.GetHttpHandleTimeout(),
	}
}

func (p *sApp) initInternalServiceHTTP(
	pCtx context.Context,
	pAuthToken string,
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

	p.fIntServiceHTTP = &http.Server{ //nolint: gosec
		Addr:         fmt.Sprintf("localhost:%d", p.fConfig.GetAddress().GetInternal()),
		Handler:      p.withMiddlewaresHandler(timeoutHandler, false, pAuthToken),
		ReadTimeout:  buildSettings.GetHttpCallbackTimeout(),
		WriteTimeout: buildSettings.GetHttpCallbackTimeout(),
	}
}

func (p *sApp) withMiddlewaresHandler(h http.Handler, isExternal bool, pAuthToken string) http.Handler {
	port := p.fConfig.GetAddress().GetInternal()
	if isExternal {
		port = p.fConfig.GetAddress().GetExternal()
	}
	nh := middleware.AuthorizationMiddleware(pAuthToken, h)
	return middleware.LocalSecurityMiddleware(port, nh)
}
