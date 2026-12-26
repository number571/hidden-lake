package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/hidden-lake/internal/services/filesharer/internal/utils"
	"github.com/number571/hidden-lake/internal/services/filesharer/pkg/app/config"
	hls_settings "github.com/number571/hidden-lake/internal/services/filesharer/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/api"
	http_logger "github.com/number571/hidden-lake/internal/utils/logger/http"
	hlk_client "github.com/number571/hidden-lake/pkg/api/kernel/client"
)

func HandleLocalListAPI(
	pCtx context.Context,
	pCfg config.IConfig,
	pLogger logger.ILogger,
	pHlkClient hlk_client.IClient,
	pPathTo string,
) http.HandlerFunc {
	return func(pW http.ResponseWriter, pR *http.Request) {
		logBuilder := http_logger.NewLogBuilder(hls_settings.GetAppShortNameFMT(), pR)

		if pR.Method != http.MethodGet {
			pLogger.PushWarn(logBuilder.WithMessage(http_logger.CLogMethod))
			_ = api.Response(pW, http.StatusMethodNotAllowed, "failed: incorrect method")
			return
		}

		queryParams := pR.URL.Query()
		aliasName := queryParams.Get("friend")

		page := uint64(0)
		if v, ok := queryParams["page"]; ok && len(v) > 0 {
			var err error
			page, err = strconv.ParseUint(v[0], 10, 64)
			if err != nil {
				pLogger.PushWarn(logBuilder.WithMessage("incorrect_page"))
				_ = api.Response(pW, http.StatusBadRequest, "failed: incorrect page")
				return
			}
		}
		if page > pCfg.GetSettings().GetPagesLimit() {
			pLogger.PushWarn(logBuilder.WithMessage("page_limit"))
			_ = api.Response(pW, http.StatusBadRequest, "pagelimit", api.WithoutContentType())
			return
		}

		stgPath := utils.GetSharingStoragePath(pPathTo, aliasName, aliasName == "")
		pagesCount, list, err := utils.GetListFiles(stgPath, page, pCfg.GetSettings().GetPageOffset())
		if err != nil {
			pLogger.PushErro(logBuilder.WithMessage("open storage"))
			_ = api.Response(pW, http.StatusInternalServerError, "failed: open storage")
			return
		}

		pW.Header().Set(hls_settings.CHeaderPagesCount, strconv.FormatUint(pagesCount, 10))

		pLogger.PushInfo(logBuilder.WithMessage(http_logger.CLogSuccess))

		d, _ := encoding.SerializeJSON(list)
		_ = api.Response(pW, http.StatusOK, d, api.WithCustomContentType(api.CApplicationJSON))
	}
}
