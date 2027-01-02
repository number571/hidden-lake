package app

import (
	"context"
	"fmt"
	"net/http"

	"github.com/number571/hidden-lake/build"
	"github.com/number571/hidden-lake/internal/services/publisher/internal/handler"
	"github.com/number571/hidden-lake/internal/services/publisher/internal/handler/incoming"
	"github.com/number571/hidden-lake/internal/services/publisher/internal/handler/process"
	hls_publisher_settings "github.com/number571/hidden-lake/internal/services/publisher/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/broker"
	"github.com/number571/hidden-lake/internal/utils/middleware"
	hlk_client "github.com/number571/hidden-lake/pkg/api/kernel/client"
)

func (p *sApp) initExternalServiceHTTP(
	pCtx context.Context,
	pAuthToken string,
	pMsgBroker broker.IDataBroker,
) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		hls_publisher_settings.CPushPath,
		incoming.HandleIncomingPushHTTP(pCtx, p.fHTTPLogger, p.fConfig, p.fDatabase, pMsgBroker),
	) // POST

	mux.HandleFunc(
		hls_publisher_settings.CLoadPath,
		incoming.HandleIncomingLoadHTTP(pCtx, p.fHTTPLogger, p.fConfig, p.fDatabase, pMsgBroker),
	) // GET

	mux.HandleFunc(
		hls_publisher_settings.CSizePath,
		incoming.HandleIncomingSizeHTTP(pCtx, p.fHTTPLogger, p.fConfig, p.fDatabase, pMsgBroker),
	) // GET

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
	pProcessManager process.IPublishProcessManager,
) {
	buildSettings := build.GetSettings()
	mux := http.NewServeMux()

	mux.HandleFunc(
		hls_publisher_settings.CHandleIndexPath,
		handler.HandleIndexAPI(p.fHTTPLogger),
	) // GET

	mux.HandleFunc(
		hls_publisher_settings.CHandleMsgboxSizePath,
		handler.HandleMsgboxSizeAPI(pCtx, p.fHTTPLogger, p.fConfig, pHlkClient, p.fDatabase),
	) // GET

	mux.HandleFunc(
		hls_publisher_settings.CHandleMsgboxLoadPath,
		handler.HandleMsgboxLoadAPI(pCtx, p.fHTTPLogger, p.fConfig, pHlkClient, p.fDatabase),
	) // GET

	mux.HandleFunc(
		hls_publisher_settings.CHandleMsgboxPushPath,
		handler.HandleMsgboxPushAPI(pCtx, p.fHTTPLogger, p.fConfig, pHlkClient, p.fDatabase, pProcessManager),
	) // POST

	mux.HandleFunc(
		hls_publisher_settings.CHandleMsgboxListenPath,
		handler.HandleMsgboxListenAPI(pCtx, p.fHTTPLogger, pMsgBroker),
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
