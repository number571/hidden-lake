package app

import (
	"context"
	"net/http"
	"os"

	hla_settings "github.com/number571/hidden-lake/internal/adapters/http/pkg/settings"
	"github.com/number571/hidden-lake/internal/adapters/tcp/internal/handler"
	"github.com/number571/hidden-lake/internal/utils/middleware"
	"github.com/number571/hidden-lake/pkg/api"
)

func (p *sApp) initHandlers(pCtx context.Context) {
	networkNode := p.fExtAdapter.GetConnKeeper().GetNetworkNode()
	p.fIntAdapter.
		WithHandlers(
			map[string]http.HandlerFunc{
				hla_settings.CHandleIndexPath:          handler.HandleIndexAPI(p.fHTTPLogger),
				hla_settings.CHandleConfigSettingsPath: handler.HandleConfigSettingsAPI(p.fWrapper.GetConfig(), p.fHTTPLogger),
				hla_settings.CHandleConfigConnectsPath: handler.HandleConfigConnectsAPI(pCtx, p.fWrapper, p.fHTTPLogger, networkNode),
				hla_settings.CHandleNetworkOnlinePath:  handler.HandleNetworkOnlineAPI(p.fHTTPLogger, networkNode),
			},
		).
		WithMiddlewares(
			func(h http.Handler) http.Handler {
				authToken := os.Getenv(api.CEnvKeyAuthToken)
				return middleware.AuthorizationMiddleware(authToken, h)
			},
			func(h http.Handler) http.Handler {
				port := p.fWrapper.GetConfig().GetAddress().GetInternal()
				return middleware.LocalSecurityMiddleware(port, h)
			},
		)
}
