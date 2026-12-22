package handler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/hidden-lake/internal/services/publisher/internal/database"
	"github.com/number571/hidden-lake/internal/services/publisher/internal/handler/process"
	"github.com/number571/hidden-lake/internal/services/publisher/pkg/app/config"
	hls_settings "github.com/number571/hidden-lake/internal/services/publisher/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/api"
	http_logger "github.com/number571/hidden-lake/internal/utils/logger/http"
	"github.com/number571/hidden-lake/internal/utils/query"
	hlk_client "github.com/number571/hidden-lake/pkg/api/kernel/client"
	"github.com/number571/hidden-lake/pkg/api/services/publisher/client/dto"
	"github.com/number571/hidden-lake/pkg/api/services/publisher/limiter"
	"github.com/number571/hidden-lake/pkg/api/services/publisher/request"
)

func HandleMsgboxPushAPI(
	pCtx context.Context,
	pLogger logger.ILogger,
	pConfig config.IConfig,
	pHlkClient hlk_client.IClient,
	pDatabase database.IKVDatabase,
	pProcessManager process.IPublishProcessManager,
) http.HandlerFunc {
	return func(pW http.ResponseWriter, pR *http.Request) {
		logBuilder := http_logger.NewLogBuilder(hls_settings.GetAppShortNameFMT(), pR)

		if pR.Method != http.MethodGet && pR.Method != http.MethodPost {
			pLogger.PushWarn(logBuilder.WithMessage(http_logger.CLogMethod))
			_ = api.Response(pW, http.StatusMethodNotAllowed, "failed: incorrect method")
			return
		}

		if pR.Method == http.MethodGet {
			size, err := limiter.GetLimitOnPushRequestSize(pCtx, pHlkClient)
			if err != nil {
				pLogger.PushErro(logBuilder.WithMessage("get_limit"))
				_ = api.Response(pW, http.StatusBadGateway, "failed: get limit")
				return
			}
			pLogger.PushInfo(logBuilder.WithMessage(http_logger.CLogSuccess))
			_ = api.Response(pW, http.StatusOK, strconv.FormatUint(size, 10))
			return
		}

		msgBody, err := io.ReadAll(pR.Body)
		if err != nil {
			pLogger.PushWarn(logBuilder.WithMessage(http_logger.CLogDecodeBody))
			_ = api.Response(pW, http.StatusConflict, "failed: decode request")
			return
		}
		if len(msgBody) == 0 {
			pLogger.PushWarn(logBuilder.WithMessage("has_not_graphic_chars"))
			_ = api.Response(pW, http.StatusBadRequest, "failed: has not graphic characters")
			return
		}

		queryParams := pR.URL.Query()

		aliasName := queryParams.Get("friend")
		if aliasName == "" {
			pLogger.PushWarn(logBuilder.WithMessage("alias_name_is_null"))
			_ = api.Response(pW, http.StatusBadRequest, "failed: alias name is null")
			return
		}

		remoteType, err := dto.ParseRemoteType(queryParams.Get("remote"))
		if err != nil {
			pLogger.PushWarn(logBuilder.WithMessage("remote_error"))
			_ = api.Response(pW, http.StatusBadRequest, "failed: remote is unknown")
			return
		}

		isPublic, err := query.GetBoolValueFromQuery(queryParams, "pub")
		if err != nil {
			pLogger.PushWarn(logBuilder.WithMessage("public_error"))
			_ = api.Response(pW, http.StatusBadRequest, "failed: public is unknown")
			return
		}

		aliasNameForDB := aliasName
		if isPublic {
			aliasNameForDB = hls_settings.CUnknownCreatorName
		}

		msgUID := queryParams.Get("uid")
		if msgUID == "" {
			msgUID = dto.NewMessageUID()
		}
		if !dto.MessageUIDIsValid(msgUID) {
			pLogger.PushWarn(logBuilder.WithMessage("msg_uid"))
			_ = api.Response(pW, http.StatusBadRequest, "failed: message uid")
			return
		}

		index, msg, err := pDatabase.LoadByUID(aliasNameForDB, msgUID)
		if err != nil { //nolint:nestif
			if !errors.Is(err, database.ErrNotFoundMessage) {
				pLogger.PushErro(logBuilder.WithMessage("load_message"))
				_ = api.Response(pW, http.StatusInternalServerError, "failed: load message from database")
				return
			}
			state := dto.CSendingState
			if isPublic {
				state = dto.CPublishedState
			}
			// create new message
			msg = dto.NewMessage(
				dto.NewMessageHead(state, msgUID),
				dto.NewMessageBody(msgBody, time.Now()),
			)
			index, err = pDatabase.Push(aliasNameForDB, msg)
			if err != nil {
				pLogger.PushErro(logBuilder.WithMessage("push_message"))
				_ = api.Response(pW, http.StatusInternalServerError, "failed: push message to database")
				return
			}
		}

		pW.Header().Set(hls_settings.CHeaderMessageUID, msgUID)                   //nolint:perfsprint
		pW.Header().Set(hls_settings.CHeaderMessageNID, fmt.Sprintf("%d", index)) //nolint:perfsprint

		if remoteType == dto.CRemoteDisabled {
			pLogger.PushInfo(logBuilder.WithMessage(http_logger.CLogSuccess))
			_ = api.Response(pW, http.StatusCreated, msg.GetBody().GetTimestamp())
			return
		}

		// state(msg) = incoming OR delivered OR published
		if msg.GetHead().GetState() != dto.CSendingState {
			pLogger.PushInfo(logBuilder.WithMessage(http_logger.CLogSuccess))
			_ = api.Response(pW, http.StatusAccepted, msg.GetBody().GetTimestamp())
			return
		}

		// fetch process on UID already exist
		if ok := pProcessManager.TryLock(msgUID); !ok {
			pLogger.PushInfo(logBuilder.WithMessage("process_exist"))
			_ = api.Response(pW, http.StatusAlreadyReported, msg.GetBody().GetTimestamp())
			return
		}
		defer func() { _ = pProcessManager.Unlock(msgUID) }()

		req := request.NewMsgboxPushRequest(msgUID, msgBody)

		if remoteType == dto.CRemoteEnabledWithoutWaitResponse {
			if err := pHlkClient.SendRequest(pCtx, aliasName, req); err != nil {
				pLogger.PushWarn(logBuilder.WithMessage("send request"))
				_ = api.Response(pW, http.StatusBadGateway, "failed: send request")
				return
			}
			pLogger.PushInfo(logBuilder.WithMessage(http_logger.CLogSuccess))
			_ = api.Response(pW, http.StatusCreated, msg.GetBody().GetTimestamp())
			return
		}

		// try get response from node (delivery check)
		rsp, err := pHlkClient.FetchRequest(pCtx, aliasName, req)
		if err != nil {
			pLogger.PushWarn(logBuilder.WithMessage("no_response"))
			_ = api.Response(pW, http.StatusBadGateway, "failed: no response")
			return
		}

		switch rsp.GetCode() {
		case http.StatusOK, http.StatusAccepted:
			// ok
		default:
			pLogger.PushWarn(logBuilder.WithMessage("bad_status_code"))
			_ = api.Response(pW, http.StatusTeapot, "failed: status code")
			return
		}

		if err := pDatabase.Recv(aliasName, msgUID); err != nil {
			pLogger.PushErro(logBuilder.WithMessage("recv_response"))
			_ = api.Response(pW, http.StatusInternalServerError, "failed: recv database")
			return
		}

		pLogger.PushInfo(logBuilder.WithMessage(http_logger.CLogSuccess))
		_ = api.Response(pW, http.StatusOK, msg.GetBody().GetTimestamp())
	}
}
