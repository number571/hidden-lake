package incoming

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
	"github.com/number571/hidden-lake/internal/utils/query"
	hlk_client "github.com/number571/hidden-lake/pkg/api/kernel/client"

	hlk_settings "github.com/number571/hidden-lake/internal/kernel/pkg/settings"
)

func HandleIncomingListHTTP(
	pCtx context.Context,
	pCfg config.IConfig,
	pLogger logger.ILogger,
	pPathTo string,
	pHlkClient hlk_client.IClient,
) http.HandlerFunc {
	return func(pW http.ResponseWriter, pR *http.Request) {
		pW.Header().Set(hlk_settings.CHeaderResponseMode, hlk_settings.CHeaderResponseModeON)

		logBuilder := http_logger.NewLogBuilder(hls_settings.GetAppShortNameFMT(), pR)

		if pR.Method != http.MethodGet {
			pLogger.PushWarn(logBuilder.WithMessage(http_logger.CLogMethod))
			_ = api.Response(pW, http.StatusMethodNotAllowed, "method", api.WithoutContentType())
			return
		}

		queryParams := pR.URL.Query()
		isPublic, err := query.GetBoolValueFromQuery(queryParams, "pub")
		if err != nil {
			pLogger.PushWarn(logBuilder.WithMessage("parse_public"))
			_ = api.Response(pW, http.StatusBadRequest, "public", api.WithoutContentType())
			return
		}

		page := uint64(0)
		if v, ok := queryParams["page"]; ok && len(v) > 0 {
			var err error
			page, err = strconv.ParseUint(v[0], 10, 64)
			if err != nil {
				pLogger.PushWarn(logBuilder.WithMessage("incorrect_page"))
				_ = api.Response(pW, http.StatusBadRequest, "page", api.WithoutContentType())
				return
			}
		}
		if page > pCfg.GetSettings().GetPagesLimit() {
			pLogger.PushWarn(logBuilder.WithMessage("page_limit"))
			_ = api.Response(pW, http.StatusBadRequest, "pagelimit", api.WithoutContentType())
			return
		}

		aliasName := pR.Header.Get(hlk_settings.CHeaderFriendName)
		if aliasName == "" {
			pLogger.PushErro(logBuilder.WithMessage("alias_name_is_null"))
			_ = api.Response(pW, http.StatusBadGateway, "alias", api.WithoutContentType())
			return
		}

		stgPath := utils.GetSharingStoragePath(pPathTo, aliasName, isPublic)
		pagesCount, list, err := utils.GetListFiles(stgPath, page, pCfg.GetSettings().GetPageOffset()) //nolint:gosec
		if err != nil {
			pLogger.PushErro(logBuilder.WithMessage("open storage"))
			_ = api.Response(pW, http.StatusInternalServerError, "storage", api.WithoutContentType())
			return
		}

		pW.Header().Set(hls_settings.CHeaderPagesCountOnList, strconv.FormatUint(pagesCount, 10))

		pLogger.PushInfo(logBuilder.WithMessage(http_logger.CLogSuccess))

		d, _ := encoding.SerializeJSON(list)
		_ = api.Response(pW, http.StatusOK, d, api.WithoutContentType())
	}
}
