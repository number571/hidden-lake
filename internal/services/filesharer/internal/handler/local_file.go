package handler

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/hidden-lake/internal/services/filesharer/internal/utils"
	hls_settings "github.com/number571/hidden-lake/internal/services/filesharer/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/api"
	http_logger "github.com/number571/hidden-lake/internal/utils/logger/http"
	hlk_client "github.com/number571/hidden-lake/pkg/api/kernel/client"
)

func HandleLocalFileAPI(
	pCtx context.Context,
	pLogger logger.ILogger,
	pHlkClient hlk_client.IClient,
	pPathTo string,
) http.HandlerFunc {
	return func(pW http.ResponseWriter, pR *http.Request) {
		logBuilder := http_logger.NewLogBuilder(hls_settings.GetAppShortNameFMT(), pR)

		if pR.Method != http.MethodGet && pR.Method != http.MethodPost && pR.Method != http.MethodDelete {
			pLogger.PushWarn(logBuilder.WithMessage(http_logger.CLogMethod))
			_ = api.Response(pW, http.StatusMethodNotAllowed, "failed: incorrect method")
			return
		}

		queryParams := pR.URL.Query()
		aliasName := queryParams.Get("friend")

		fileName := queryParams.Get("name")
		if utils.FileNameIsInvalid(fileName) {
			pLogger.PushWarn(logBuilder.WithMessage("got_invalid_name"))
			_ = api.Response(pW, http.StatusBadRequest, "failed: got invalid name")
			return
		}

		stgPath := utils.GetSharingStoragePath(pPathTo, aliasName, aliasName == "")
		fullPath := filepath.Join(stgPath, fileName)

		switch pR.Method {
		case http.MethodGet:
			file, err := os.Open(fullPath) //nolint: gosec
			if err != nil {
				if os.IsNotExist(err) {
					pLogger.PushWarn(logBuilder.WithMessage("file_not_found"))
					_ = api.Response(pW, http.StatusNotFound, "failed: file not found")
					return
				}
				pLogger.PushErro(logBuilder.WithMessage("read_file"))
				_ = api.Response(pW, http.StatusInternalServerError, "failed: read file")
				return
			}
			defer func() { _ = file.Close() }()

			if err := api.ResponseWithReader(pW, http.StatusOK, file); err != nil {
				pLogger.PushErro(logBuilder.WithMessage("stream_reader"))
				return
			}

			pLogger.PushInfo(logBuilder.WithMessage(http_logger.CLogSuccess))

		case http.MethodDelete:
			if err := os.Remove(fullPath); err != nil {
				if errors.Is(err, os.ErrNotExist) {
					pLogger.PushWarn(logBuilder.WithMessage("file_not_found"))
					_ = api.Response(pW, http.StatusNotFound, "failed: file not found")
					return
				}
				pLogger.PushErro(logBuilder.WithMessage("delete_file"))
				_ = api.Response(pW, http.StatusInternalServerError, "failed: delete file")
				return
			}

			pLogger.PushInfo(logBuilder.WithMessage(http_logger.CLogSuccess))
			_ = api.Response(pW, http.StatusOK, "success: delete file")

		case http.MethodPost:
			if err := os.MkdirAll(stgPath, 0700); err != nil {
				pLogger.PushErro(logBuilder.WithMessage("mkdir_all"))
				_ = api.Response(pW, http.StatusInternalServerError, "failed: mkdir all")
				return
			}

			if _, err := os.Stat(fullPath); err == nil {
				pLogger.PushWarn(logBuilder.WithMessage("file_already_exist"))
				_ = api.Response(pW, http.StatusConflict, "failed: file already exist")
				return
			}

			tmpFile, err := os.CreateTemp(stgPath, "~upload-*.tmp")
			if err != nil {
				pLogger.PushErro(logBuilder.WithMessage("create_temp_file"))
				_ = api.Response(pW, http.StatusInternalServerError, "failed: create temp file")
				return
			}
			tmpPath := tmpFile.Name()

			success := false
			defer func() {
				_ = tmpFile.Close()
				if !success {
					_ = os.Remove(tmpPath)
				}
			}()

			if _, err := io.Copy(tmpFile, pR.Body); err != nil {
				pLogger.PushErro(logBuilder.WithMessage("copy_file"))
				_ = api.Response(pW, http.StatusInternalServerError, "failed: copy file")
				return
			}

			if err := tmpFile.Close(); err != nil {
				pLogger.PushErro(logBuilder.WithMessage("close_temp_file"))
				_ = api.Response(pW, http.StatusInternalServerError, "failed: close temp file")
				return
			}

			if _, err := os.Stat(fullPath); err == nil {
				pLogger.PushWarn(logBuilder.WithMessage("file_already_exist"))
				_ = api.Response(pW, http.StatusConflict, "failed: file already exist")
				return
			}

			if err := os.Rename(tmpPath, fullPath); err != nil {
				pLogger.PushErro(logBuilder.WithMessage("rename_file"))
				_ = api.Response(pW, http.StatusInternalServerError, "failed: rename file")
				return
			}

			success = true

			pLogger.PushInfo(logBuilder.WithMessage(http_logger.CLogSuccess))
			_ = api.Response(pW, http.StatusOK, "success: upload file")
		}
	}
}
