package handler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	anon_logger "github.com/number571/go-peer/pkg/anonymity/qb/logger"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer2"
	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/hidden-lake/build"
	"github.com/number571/hidden-lake/internal/kernel/pkg/app/config"
	hlk_settings "github.com/number571/hidden-lake/internal/kernel/pkg/settings"
	internal_anon_logger "github.com/number571/hidden-lake/internal/utils/logger/anon"
	pkg_api "github.com/number571/hidden-lake/pkg/api"
	"github.com/number571/hidden-lake/pkg/network/handler"
	"github.com/number571/hidden-lake/pkg/network/request"
	"github.com/number571/hidden-lake/pkg/network/response"
)

func HandleServiceFunc(
	pCfg config.IConfig,
	pAuthToken string,
	pLogger logger.ILogger,
) handler.IHandlerF {
	// http client without proxy alg
	httpClient := &http.Client{
		Timeout: build.GetSettings().GetHttpHandleTimeout(),
		Transport: &http.Transport{
			Proxy:             nil,
			DisableKeepAlives: true,
		},
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	return func(
		pCtx context.Context,
		pSender layer2.IParticipantKey,
		pRequest request.IRequest,
	) (response.IResponse, error) {
		logBuilder := anon_logger.NewLogBuilder(hlk_settings.GetAppShortNameFMT())

		// get service's address by hostname
		service, ok := pCfg.GetService(pRequest.GetHost())
		if !ok {
			pLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnUndefinedService))
			return nil, ErrUndefinedService
		}

		// generate new request to serivce
		pushURL := fmt.Sprintf("http://%s%s", service, pRequest.GetPath())
		if u, perr := url.Parse(pushURL); perr != nil || u.Host != service {
			// the sender-controlled path must not change the host (e.g. a path
			// like "@other/x" would turn the service address into userinfo)
			pLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogErroProxyRequestType))
			return nil, ErrInvalidServiceURL
		}
		pushReq, err := http.NewRequestWithContext(
			pCtx,
			pRequest.GetMethod(),
			pushURL,
			bytes.NewReader(pRequest.GetBody()),
		)
		if err != nil {
			pLogger.PushErro(logBuilder.WithType(internal_anon_logger.CLogErroProxyRequestType))
			return nil, errors.Join(ErrBuildRequest, err)
		}

		// append headers from request & set service headers
		for key, val := range pRequest.GetHead() {
			pushReq.Header.Set(key, val)
		}

		pushReq.Header.Set(pkg_api.CHeaderAuthToken, pAuthToken)
		if ok := setAliasNameToHeaders(pCfg, pushReq, pSender); !ok {
			pLogger.PushErro(logBuilder.WithType(internal_anon_logger.CLogErroKeyNotFoundType))
			return nil, ErrSetAliasNameToHeader
		}

		// send request and receive response from service; do not follow redirects
		// or honour environment proxies (the sender must not steer the request away)
		resp, err := httpClient.Do(pushReq)
		if err != nil {
			pLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnRequestToService))
			return nil, errors.Join(ErrBadRequest, err)
		}
		defer func() { _ = resp.Body.Close() }()

		// get response mode: on/off
		respMode := resp.Header.Get(hlk_settings.CHeaderResponseMode)
		switch respMode {
		case "", hlk_settings.CHeaderResponseModeON:
			// send response to the client
			pLogger.PushInfo(logBuilder.WithType(internal_anon_logger.CLogInfoResponseFromService))
			return response.NewResponseBuilder().
					WithCode(resp.StatusCode).
					WithHead(getResponseHead(resp)).
					WithBody(getResponseBody(resp)).
					Build(),
				nil
		case hlk_settings.CHeaderResponseModeOFF:
			// response is not required by the client side
			pLogger.PushInfo(logBuilder.WithType(internal_anon_logger.CLogBaseResponseModeFromService))
			return nil, nil
		default:
			// unknown response mode
			pLogger.PushErro(logBuilder.WithType(internal_anon_logger.CLogBaseResponseModeFromService))
			return nil, ErrInvalidResponseMode
		}
	}
}

func setAliasNameToHeaders(pCfg config.IConfig, pReq *http.Request, pSender layer2.IParticipantKey) bool {
	// drop any sender-supplied value first, so a peer cannot forge it
	pReq.Header.Del(hlk_settings.CHeaderFriendName)
	sender := pSender.GetHasher().ToString()
	for aliasName, key := range pCfg.GetFriends() {
		friend := key.GetOriginal().GetHasher().ToString()
		if friend == sender {
			pReq.Header.Set(hlk_settings.CHeaderFriendName, aliasName)
			return true
		}
	}
	return false
}

func getResponseHead(pResp *http.Response) map[string]string {
	headers := make(map[string]string, len(pResp.Header))
	for k, v := range pResp.Header {
		f, ok := gIgnoreHeaders[k]
		if ok && f(v[0]) {
			continue
		}
		headers[k] = pResp.Header.Get(k)
	}
	return headers
}

func getResponseBody(pResp *http.Response) []byte {
	data, err := io.ReadAll(pResp.Body)
	if err != nil {
		return nil
	}
	return data
}
