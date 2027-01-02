package app

import (
	"context"
	"fmt"
	"net/http"

	"github.com/number571/hidden-lake/build"
	"github.com/number571/hidden-lake/internal/kernel/internal/handler"
	hlk_settings "github.com/number571/hidden-lake/internal/kernel/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/api"
	"github.com/number571/hidden-lake/internal/utils/middleware"
	"github.com/number571/hidden-lake/pkg/api/adapters/http/client"
	"github.com/number571/hidden-lake/pkg/network/adapters"
)

func (p *sApp) initServiceHTTP(pCtx context.Context, pAuthToken string) {
	buildSettings := build.GetSettings()

	mux := http.NewServeMux()
	cfg := p.fCfgW.GetConfig()
	origNode := p.fNode.GetOriginNode()

	endpoints := cfg.GetEndpoints()
	epClients := make([]client.IClient, 0, len(endpoints))

	qbProcessor := p.fNode.GetOriginNode().GetQBProcessor()
	msgSettings := qbProcessor.GetSettings().GetMessageConstructSettings()

	for _, port := range endpoints {
		epClient := client.NewClient(
			fmt.Sprintf("localhost:%d", port),
			pAuthToken,
			api.NewHTTPClient(buildSettings.GetHttpHandleTimeout()),
			adapters.NewSettings(&adapters.SSettings{
				FMessageSizeBytes: qbProcessor.GetScheme().GetMessageSize(),
				FWorkSizeBits:     msgSettings.GetWorkSizeBits(),
				FNetworkKey:       msgSettings.GetNetworkKey(),
			}),
		)
		epClients = append(epClients, epClient)
	}

	mux.HandleFunc(hlk_settings.CHandleIndexPath, handler.HandleIndexAPI(p.fHTTPLogger))
	mux.HandleFunc(hlk_settings.CHandleConfigSettingsPath, handler.HandleConfigSettingsAPI(p.fCfgW, p.fHTTPLogger, origNode))
	mux.HandleFunc(hlk_settings.CHandleConfigConnectsPath, handler.HandleConfigConnectsAPI(pCtx, p.fHTTPLogger, epClients))
	mux.HandleFunc(hlk_settings.CHandleConfigFriendsPath, handler.HandleConfigFriendsAPI(p.fCfgW, p.fHTTPLogger, origNode))
	mux.HandleFunc(hlk_settings.CHandleNetworkOnlinePath, handler.HandleNetworkOnlineAPI(pCtx, p.fHTTPLogger, epClients))
	mux.HandleFunc(hlk_settings.CHandleNetworkRequestPath, handler.HandleNetworkRequestAPI(pCtx, cfg, p.fHTTPLogger, p.fNode))

	// response can take a long time to complete (x2 time QB-problem period)
	callbackTimeout := buildSettings.GetHttpCallbackTimeout()
	timeoutHandler := http.TimeoutHandler(mux, callbackTimeout, "handle timeout")

	p.fServiceHTTP = &http.Server{
		Addr:         fmt.Sprintf("localhost:%d", cfg.GetAddress().GetInternal()),
		Handler:      p.withMiddlewaresHandler(timeoutHandler, pAuthToken),
		ReadTimeout:  buildSettings.GetHttpReadTimeout(),
		WriteTimeout: callbackTimeout,
	}
}

func (p *sApp) withMiddlewaresHandler(h http.Handler, pAuthToken string) http.Handler {
	port := p.fCfgW.GetConfig().GetAddress().GetInternal()
	nh := middleware.AuthorizationMiddleware(pAuthToken, h)
	return middleware.LocalSecurityMiddleware(port, nh)
}
