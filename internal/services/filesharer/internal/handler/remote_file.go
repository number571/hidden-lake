package handler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/hidden-lake/internal/services/filesharer/internal/handler/process"
	"github.com/number571/hidden-lake/internal/services/filesharer/internal/handler/stream"
	"github.com/number571/hidden-lake/internal/services/filesharer/internal/utils"
	"github.com/number571/hidden-lake/internal/services/filesharer/pkg/app/config"
	hls_settings "github.com/number571/hidden-lake/internal/services/filesharer/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/api"
	http_logger "github.com/number571/hidden-lake/internal/utils/logger/http"
	"github.com/number571/hidden-lake/internal/utils/query"
	hlk_client "github.com/number571/hidden-lake/pkg/api/kernel/client"
	"github.com/number571/hidden-lake/pkg/api/services/filesharer/client/dto"
	"github.com/number571/hidden-lake/pkg/api/services/filesharer/request"
)

func HandleRemoteFileAPI( //nolint:maintidx
	pCtx context.Context,
	pConfig config.IConfig,
	pLogger logger.ILogger,
	pHlkClient hlk_client.IClient,
	pProcessManager process.IDownloadProcessManager,
	pPathTo string,
) http.HandlerFunc {
	return func(pW http.ResponseWriter, pR *http.Request) {
		logBuilder := http_logger.NewLogBuilder(hls_settings.GetAppShortNameFMT(), pR)

		if pR.Method != http.MethodGet && pR.Method != http.MethodDelete {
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

		fileName := queryParams.Get("name")
		if utils.FileNameIsInvalid(fileName) {
			pLogger.PushWarn(logBuilder.WithMessage("got_invalid_name"))
			_ = api.Response(pW, http.StatusBadRequest, "failed: got invalid name")
			return
		}

		isPublic, err := query.GetBoolValueFromQuery(queryParams, "pub")
		if err != nil {
			pLogger.PushWarn(logBuilder.WithMessage("parse_public"))
			_ = api.Response(pW, http.StatusBadRequest, "failed: parse public")
			return
		}

		ctx, cancel := context.WithCancel(pCtx)
		defer cancel()

		dpKey := dto.NewDownloadProcessKey(aliasName, fileName, isPublic)

		if ok := pProcessManager.TryLock(dpKey, cancel); !ok {
			pW.Header().Set(hls_settings.CHeaderInProcess, hls_settings.CHeaderProcessModeY)
			pLogger.PushInfo(logBuilder.WithMessage(http_logger.CLogSuccess))
			_ = api.Response(pW, http.StatusAccepted, "process: download")
			return
		}
		defer func() { _ = pProcessManager.Unlock(dpKey) }()

		stgPath := utils.GetPrivateStoragePath(pPathTo, aliasName)
		if err := os.MkdirAll(stgPath, 0700); err != nil {
			pLogger.PushErro(logBuilder.WithMessage("mkdir_all"))
			_ = api.Response(pW, http.StatusInternalServerError, "failed: mkdir all")
			return
		}

		filePath := filepath.Join(stgPath, fmt.Sprintf("%s.p%t", fileName, isPublic))
		fileInfoPath := filepath.Join(stgPath, fmt.Sprintf("~%s.p%t", fileName, isPublic))

		if pR.Method == http.MethodDelete {
			errInfo := os.Remove(fileInfoPath)
			if errInfo != nil && !errors.Is(errInfo, os.ErrNotExist) {
				pLogger.PushWarn(logBuilder.WithMessage("delete_file_info"))
				_ = api.Response(pW, http.StatusInternalServerError, "failed: delete file info")
				return
			}

			errFile := os.Remove(filePath)
			if errFile != nil && !errors.Is(errFile, os.ErrNotExist) {
				pLogger.PushWarn(logBuilder.WithMessage("delete_file"))
				_ = api.Response(pW, http.StatusInternalServerError, "failed: delete file")
				return
			}

			if errors.Is(errInfo, os.ErrNotExist) && errors.Is(errFile, os.ErrNotExist) {
				pLogger.PushWarn(logBuilder.WithMessage("file_not_found"))
				_ = api.Response(pW, http.StatusNotFound, "failed: file not found")
				return
			}

			pLogger.PushInfo(logBuilder.WithMessage(http_logger.CLogSuccess))
			_ = api.Response(pW, http.StatusOK, "success: delete file")
			return
		}

		req := request.NewInfoRequest(fileName, isPublic)
		resp, err := pHlkClient.FetchRequest(ctx, aliasName, req)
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

		fileInfo, err := dto.LoadFileInfo(resp.GetBody())
		if err != nil {
			pLogger.PushWarn(logBuilder.WithMessage("decode_response"))
			_ = api.Response(pW, http.StatusTeapot, "failed: decode response")
			return
		}

		if fileInfo.GetName() != fileName {
			pLogger.PushWarn(logBuilder.WithMessage("invalid_response"))
			_ = api.Response(pW, http.StatusTeapot, "failed: invalid response")
			return
		}

		needWriteFileInfo := false
		loadFileInfoBytes, err := os.ReadFile(fileInfoPath) //nolint:gosec
		if err != nil {                                     //nolint:nestif
			if !errors.Is(err, os.ErrNotExist) {
				pLogger.PushErro(logBuilder.WithMessage("read_file_info_file"))
				_ = api.Response(pW, http.StatusInternalServerError, "failed: read file info file")
				return
			}
			// file_info not exist
			needWriteFileInfo = true
		} else {
			loadFileInfo, err := dto.LoadFileInfo(loadFileInfoBytes)
			if err != nil || !bytes.Equal(loadFileInfo.ToBytes(), fileInfo.ToBytes()) {
				// clear cache if load file_info is invalid / changed
				pLogger.PushWarn(logBuilder.WithMessage("reset_changed_file_info"))
				needWriteFileInfo = true
			}
		}

		if needWriteFileInfo {
			_ = os.Remove(filePath)
			_ = os.Remove(fileInfoPath)
			if err := os.WriteFile(fileInfoPath, fileInfo.ToBytes(), 0600); err != nil {
				pLogger.PushErro(logBuilder.WithMessage("write_file_info_file"))
				_ = api.Response(pW, http.StatusInternalServerError, "failed: write file info file")
				return
			}
		}

		_ = pProcessManager.Update(dpKey, [2]uint64{0, fileInfo.GetSize()})
		streamReader, err := stream.BuildStreamReader(
			ctx,
			pConfig.GetSettings().GetRetryNum(),
			filePath,
			aliasName,
			pHlkClient,
			fileInfo,
			isPublic,
			func(u uint64) {
				_ = pProcessManager.Update(dpKey, [2]uint64{u, fileInfo.GetSize()})
			},
		)
		if err != nil {
			pLogger.PushErro(logBuilder.WithMessage("build_stream"))
			_ = api.Response(pW, http.StatusInternalServerError, "failed: build stream")
			return
		}

		// temp file used as a buffer
		if _, err := io.Copy(io.Discard, streamReader); err != nil {
			pLogger.PushErro(logBuilder.WithMessage("read_stream"))
			_ = api.Response(pW, http.StatusInternalServerError, "failed: read stream")
			return
		}

		file, err := os.Open(filePath) //nolint: gosec
		if err != nil {
			pLogger.PushErro(logBuilder.WithMessage("read_file"))
			_ = api.Response(pW, http.StatusInternalServerError, "failed: read file")
			return
		}
		defer func() { _ = file.Close() }()

		pW.Header().Set(hls_settings.CHeaderInProcess, hls_settings.CHeaderProcessModeN)

		if err := api.ResponseWithReader(pW, http.StatusOK, file); err != nil {
			pLogger.PushErro(logBuilder.WithMessage("stream_reader"))
			return
		}

		pLogger.PushInfo(logBuilder.WithMessage(http_logger.CLogSuccess))
	}
}
