package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	hls_settings "github.com/number571/hidden-lake/internal/services/publisher/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/api"
	pkg_api "github.com/number571/hidden-lake/pkg/api"
	"github.com/number571/hidden-lake/pkg/api/services/publisher/client/dto"
)

var (
	_ IClient = &sClient{}
)

const (
	cHandleIndexTemplate            = "http://localhost:%d" + hls_settings.CHandleIndexPath
	cHandleMsgboxPushTemplate       = "http://localhost:%d" + hls_settings.CHandleMsgboxPushPath + "?friend=%s&uid=%s&remote=%d&pub=%t"
	cHandleMsgboxSizeTemplate       = "http://localhost:%d" + hls_settings.CHandleMsgboxSizePath + "?friend=%s&remote=%d&pub=%t"
	cHandleMsgboxLoadByEnumTemplate = "http://localhost:%d" + hls_settings.CHandleMsgboxLoadPath + "?friend=%s&nid=%d&remote=%d&pub=%t"
	cHandleMsgboxLoadByUIDTemplate  = "http://localhost:%d" + hls_settings.CHandleMsgboxLoadPath + "?friend=%s&uid=%s&remote=%d&pub=%t"
	cHandleMsgboxListenTemplate     = "http://localhost:%d" + hls_settings.CHandleMsgboxListenPath + "?sid=%s"
)

type sClient struct {
	fPort      uint16
	fToken     string
	fClient    *http.Client
	fClientOps *sClientOps
}

func NewClient(pPort uint16, pToken string, pClient *http.Client, ops ...IClientOption) IClient {
	clientOps := &sClientOps{}
	for _, o := range ops {
		o(clientOps)
	}
	return &sClient{
		fPort:      pPort,
		fToken:     pToken,
		fClient:    pClient,
		fClientOps: clientOps,
	}
}

func (p *sClient) GetIndex(pCtx context.Context) error {
	_, res, err := api.Request(
		pCtx,
		p.fClient,
		http.MethodGet,
		fmt.Sprintf(cHandleIndexTemplate, p.fPort),
		http.Header{pkg_api.CHeaderAuthToken: []string{p.fToken}},
		nil,
	)
	if err != nil {
		return errors.Join(ErrBadRequest, err)
	}
	if string(res) != hls_settings.CAppFullName {
		return ErrInvalidTitle
	}
	return nil
}

func (p *sClient) GetPushLimit(pCtx context.Context) (uint64, error) {
	_, rsp, err := api.Request(
		pCtx,
		p.fClient,
		http.MethodGet,
		fmt.Sprintf(cHandleMsgboxPushTemplate, p.fPort, "_", "_", 0, false),
		http.Header{pkg_api.CHeaderAuthToken: []string{p.fToken}},
		nil,
	)
	if err != nil {
		return 0, errors.Join(ErrBadRequest, err)
	}
	limit, err := strconv.ParseUint(string(rsp), 10, 64)
	if err != nil {
		return 0, errors.Join(ErrDecodeResponse, err)
	}
	return limit, nil
}

func (p *sClient) GetBoxSize(pCtx context.Context, pFriend string) (uint64, error) {
	_, res, err := api.Request(
		pCtx,
		p.fClient,
		http.MethodGet,
		fmt.Sprintf(cHandleMsgboxSizeTemplate, p.fPort, url.QueryEscape(pFriend), p.fClientOps.fRemoteType, p.fClientOps.fPublic),
		http.Header{pkg_api.CHeaderAuthToken: []string{p.fToken}},
		nil,
	)
	if err != nil {
		return 0, errors.Join(ErrBadRequest, err)
	}
	count, err := strconv.ParseUint(string(res), 10, 64)
	if err != nil {
		return 0, errors.Join(ErrDecodeResponse, err)
	}
	return count, nil
}

func (p *sClient) PushMessageToBox(pCtx context.Context, pFriend string, pUID string, pBody []byte) (uint64, time.Time, error) {
	if !dto.MessageUIDIsValid(pUID) {
		return 0, time.Time{}, ErrSizeMessageUID
	}
	if len(pBody) == 0 {
		return 0, time.Time{}, ErrSizeBodyData
	}
	headers, rsp, err := api.Request(
		pCtx,
		p.fClient,
		http.MethodPost,
		fmt.Sprintf(cHandleMsgboxPushTemplate, p.fPort, url.QueryEscape(pFriend), pUID, p.fClientOps.fRemoteType, p.fClientOps.fPublic),
		http.Header{pkg_api.CHeaderAuthToken: []string{p.fToken}},
		pBody,
	)
	if err != nil {
		return 0, time.Time{}, errors.Join(ErrBadRequest, err)
	}
	t, err := dto.ParseTimestamp(string(rsp))
	if err != nil {
		return 0, time.Time{}, errors.Join(ErrDecodeResponse, err)
	}
	msgUID := headers.Get(hls_settings.CHeaderMessageUID)
	if msgUID != pUID {
		return 0, time.Time{}, errors.Join(ErrDecodeResponse, err)
	}
	msgNID := headers.Get(hls_settings.CHeaderMessageNID)
	index, err := strconv.ParseUint(msgNID, 10, 64)
	if err != nil {
		return 0, time.Time{}, errors.Join(ErrDecodeResponse, err)
	}
	return index, t, nil
}

func (p *sClient) LoadMessageFromBoxByEnum(pCtx context.Context, pFriend string, pIndex uint64) (dto.IMessage, error) {
	_, res, err := api.Request(
		pCtx,
		p.fClient,
		http.MethodGet,
		fmt.Sprintf(cHandleMsgboxLoadByEnumTemplate, p.fPort, url.QueryEscape(pFriend), pIndex, p.fClientOps.fRemoteType, p.fClientOps.fPublic),
		http.Header{pkg_api.CHeaderAuthToken: []string{p.fToken}},
		nil,
	)
	if err != nil {
		return nil, errors.Join(ErrBadRequest, err)
	}
	msg, err := dto.LoadMessage(res)
	if err != nil {
		return nil, errors.Join(ErrDecodeResponse, err)
	}
	return msg, nil
}

func (p *sClient) LoadMessageFromBoxByUID(pCtx context.Context, pFriend string, pUID string) (uint64, dto.IMessage, error) {
	headers, res, err := api.Request(
		pCtx,
		p.fClient,
		http.MethodGet,
		fmt.Sprintf(cHandleMsgboxLoadByUIDTemplate, p.fPort, url.QueryEscape(pFriend), url.QueryEscape(pUID), p.fClientOps.fRemoteType, p.fClientOps.fPublic),
		http.Header{pkg_api.CHeaderAuthToken: []string{p.fToken}},
		nil,
	)
	if err != nil {
		return 0, nil, errors.Join(ErrBadRequest, err)
	}
	msg, err := dto.LoadMessage(res)
	if err != nil {
		return 0, nil, errors.Join(ErrDecodeResponse, err)
	}
	if msg.GetHead().GetUID() != pUID {
		return 0, nil, errors.Join(ErrDecodeResponse, err)
	}
	msgNID := headers.Get(hls_settings.CHeaderMessageNID)
	index, err := strconv.ParseUint(msgNID, 10, 64)
	if err != nil {
		return 0, nil, errors.Join(ErrDecodeResponse, err)
	}
	return index, msg, nil
}

func (p *sClient) ListenMessage(pCtx context.Context, pSid string) (string, uint64, dto.IMessage, error) {
	for {
		headers, msgBodyBytes, err := api.Request(
			pCtx,
			p.fClient,
			http.MethodGet,
			fmt.Sprintf(cHandleMsgboxListenTemplate, p.fPort, url.QueryEscape(pSid)),
			http.Header{pkg_api.CHeaderAuthToken: []string{p.fToken}},
			nil,
		)
		if err != nil {
			return "", 0, nil, errors.Join(ErrBadRequest, err)
		}
		if len(msgBodyBytes) == 0 {
			continue
		}

		friendName := headers.Get(hls_settings.CHeaderFriendName)
		if friendName == "" {
			return "", 0, nil, ErrDecodeResponse
		}

		msgUID := headers.Get(hls_settings.CHeaderMessageUID)
		if !dto.MessageUIDIsValid(msgUID) {
			errMsg := errors.New("message uid invalid") //nolint:err113
			return "", 0, nil, errors.Join(ErrDecodeResponse, errMsg)
		}

		msgBody, err := dto.LoadMessageBody(msgBodyBytes)
		if err != nil {
			return "", 0, nil, errors.Join(ErrDecodeResponse, err)
		}

		msg := dto.NewMessage(
			dto.NewMessageHead(dto.CIncomingState, msgUID),
			msgBody,
		)
		if err != nil {
			return "", 0, nil, errors.Join(ErrDecodeResponse, err)
		}

		msgNID := headers.Get(hls_settings.CHeaderMessageNID)
		index, err := strconv.ParseUint(msgNID, 10, 64)
		if err != nil {
			return "", 0, nil, errors.Join(ErrDecodeResponse, err)
		}

		return friendName, index, msg, nil
	}
}
