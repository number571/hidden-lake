package app

import (
	"context"
	"net/http"
	"os"

	"github.com/number571/hidden-lake/build"
	"github.com/number571/hidden-lake/internal/kernel/internal/handler"
	hlk_settings "github.com/number571/hidden-lake/internal/kernel/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/middleware"
	"github.com/number571/hidden-lake/pkg/api"
	"github.com/number571/hidden-lake/pkg/api/adapters/http/client"
	"github.com/number571/hidden-lake/pkg/network/adapters"
)

func (p *sApp) initServiceHTTP(pCtx context.Context) {
	buildSettings := build.GetSettings()

	mux := http.NewServeMux()
	cfg := p.fCfgW.GetConfig()
	origNode := p.fNode.GetOriginNode()

	endpoints := cfg.GetEndpoints()
	epClients := make([]client.IClient, 0, len(endpoints))

	qbProcessor := p.fNode.GetOriginNode().GetQBProcessor()
	msgSettings := qbProcessor.GetSettings().GetMessageConstructSettings().GetSettings()

	authToken := os.Getenv(api.CEnvKeyAuthToken)
	for _, ep := range endpoints {
		epClient := client.NewClient(
			ep,
			authToken,
			&http.Client{Timeout: buildSettings.GetHttpHandleTimeout()},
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

	authHandler := middleware.AuthMiddlewareHandler(authToken, timeoutHandler)
	p.fServiceHTTP = &http.Server{
		Addr:         cfg.GetAddress().GetInternal(),
		Handler:      authHandler,
		ReadTimeout:  buildSettings.GetHttpReadTimeout(),
		WriteTimeout: callbackTimeout,
	}
}
