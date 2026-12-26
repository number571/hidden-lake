package app

import (
	"context"
	"net/http"
	"os"

	"github.com/number571/hidden-lake/build"
	"github.com/number571/hidden-lake/internal/services/filesharer/internal/handler"
	"github.com/number571/hidden-lake/internal/services/filesharer/internal/handler/incoming"
	"github.com/number571/hidden-lake/internal/services/filesharer/internal/handler/process"
	hls_filesharer_settings "github.com/number571/hidden-lake/internal/services/filesharer/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/middleware"
	"github.com/number571/hidden-lake/pkg/api"
	hlk_client "github.com/number571/hidden-lake/pkg/api/kernel/client"
)

func (p *sApp) initExternalServiceHTTP(pCtx context.Context, pHlkClient hlk_client.IClient) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		hls_filesharer_settings.CLoadPath,
		incoming.HandleIncomingLoadHTTP(pCtx, p.fHTTPLogger, p.fPathTo, pHlkClient),
	) // GET

	mux.HandleFunc(
		hls_filesharer_settings.CListPath,
		incoming.HandleIncomingListHTTP(pCtx, p.fConfig, p.fHTTPLogger, p.fPathTo, pHlkClient),
	) // GET

	mux.HandleFunc(
		hls_filesharer_settings.CInfoPath,
		incoming.HandleIncomingInfoHTTP(pCtx, p.fHTTPLogger, p.fPathTo, pHlkClient),
	) // GET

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

func (p *sApp) initInternalServiceHTTP(pCtx context.Context, pHlkClient hlk_client.IClient) {
	mux := http.NewServeMux()
	processMap := process.NewDownloadProcessesManager()

	mux.HandleFunc(
		hls_filesharer_settings.CHandleIndexPath,
		handler.HandleIndexAPI(p.fHTTPLogger),
	) // GET

	mux.HandleFunc(
		hls_filesharer_settings.CHandleRemoteListProcPath,
		handler.HandleRemoteListProcAPI(pCtx, p.fHTTPLogger, processMap),
	) // GET

	mux.HandleFunc(
		hls_filesharer_settings.CHandleRemoteFileProcPath,
		handler.HandleRemoteFileProcAPI(pCtx, p.fHTTPLogger, processMap),
	) // GET, DELETE

	mux.HandleFunc(
		hls_filesharer_settings.CHandleRemoteFileInfoPath,
		handler.HandleRemoteFileInfoAPI(pCtx, p.fHTTPLogger, pHlkClient),
	) // GET

	mux.HandleFunc(
		hls_filesharer_settings.CHandleRemoteFilePath,
		handler.HandleRemoteFileAPI(pCtx, p.fConfig, p.fHTTPLogger, pHlkClient, processMap, p.fPathTo),
	) // GET, DELETE

	mux.HandleFunc(
		hls_filesharer_settings.CHandleRemoteListPath,
		handler.HandleRemoteListAPI(pCtx, p.fConfig, p.fHTTPLogger, pHlkClient),
	) // GET

	mux.HandleFunc(
		hls_filesharer_settings.CHandleLocalListPath,
		handler.HandleLocalListAPI(pCtx, p.fConfig, p.fHTTPLogger, pHlkClient, p.fPathTo),
	) // GET

	mux.HandleFunc(
		hls_filesharer_settings.CHandleLocalFilePath,
		handler.HandleLocalFileAPI(pCtx, p.fHTTPLogger, pHlkClient, p.fPathTo),
	) // GET, POST, DELETE

	mux.HandleFunc(
		hls_filesharer_settings.CHandleLocalFileInfoPath,
		handler.HandleLocalFileInfoAPI(pCtx, p.fHTTPLogger, pHlkClient, p.fPathTo),
	) // GET

	// without timeout handler
	authToken := os.Getenv(api.CEnvKeyAuthToken)
	authHandler := middleware.AuthMiddlewareHandler(authToken, mux)

	p.fIntServiceHTTP = &http.Server{ //nolint: gosec
		Addr:    p.fConfig.GetAddress().GetInternal(),
		Handler: authHandler,
	}
}
