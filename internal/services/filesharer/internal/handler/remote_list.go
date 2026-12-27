package handler

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/hidden-lake/internal/services/filesharer/internal/utils"
	"github.com/number571/hidden-lake/internal/services/filesharer/pkg/app/config"
	hls_settings "github.com/number571/hidden-lake/internal/services/filesharer/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/api"
	http_logger "github.com/number571/hidden-lake/internal/utils/logger/http"
	"github.com/number571/hidden-lake/internal/utils/query"
	hlk_client "github.com/number571/hidden-lake/pkg/api/kernel/client"
	"github.com/number571/hidden-lake/pkg/api/services/filesharer/request"
)

func HandleRemoteListAPI(
	pCtx context.Context,
	pCfg config.IConfig,
	pLogger logger.ILogger,
	pHlkClient hlk_client.IClient,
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
		if aliasName == "" {
			pLogger.PushWarn(logBuilder.WithMessage("alias_name_is_null"))
			_ = api.Response(pW, http.StatusBadRequest, "failed: alias name is null")
			return
		}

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

		isPublic, err := query.GetBoolValueFromQuery(queryParams, "pub")
		if err != nil {
			pLogger.PushWarn(logBuilder.WithMessage("parse_public"))
			_ = api.Response(pW, http.StatusBadRequest, "failed: parse public")
			return
		}

		req := request.NewListRequest(page, isPublic)
		resp, err := pHlkClient.FetchRequest(pCtx, aliasName, req)
		if err != nil {
			pLogger.PushErro(logBuilder.WithMessage("fetch_request"))
			_ = api.Response(pW, http.StatusBadGateway, "failed: fetch request")
			return
		}

		if code := resp.GetCode(); code != http.StatusOK {
			pLogger.PushWarn(logBuilder.WithMessage("status_error"))
			_ = api.Response(pW, http.StatusTeapot, fmt.Sprintf("failed: status %d", code))
			return
		}

		pagesCountValue := resp.GetHead()[hls_settings.CHeaderPagesCountOnList]
		if _, err := strconv.ParseUint(pagesCountValue, 10, 64); err != nil {
			pLogger.PushWarn(logBuilder.WithMessage("pages_count"))
			_ = api.Response(pW, http.StatusTeapot, "failed: read pages count")
			return
		}

		list := strings.Split(string(resp.GetBody()), "\n")
		for _, v := range list {
			if utils.FileNameIsInvalid(v) {
				pLogger.PushWarn(logBuilder.WithMessage("decode_response"))
				_ = api.Response(pW, http.StatusTeapot, "failed: decode response")
				return
			}
		}

		pW.Header().Set(hls_settings.CHeaderPagesCount, pagesCountValue)
		pLogger.PushInfo(logBuilder.WithMessage(http_logger.CLogSuccess))

		d, _ := encoding.SerializeJSON(list)
		_ = api.Response(pW, http.StatusOK, d, api.WithCustomContentType(api.CApplicationJSON))
	}
}
