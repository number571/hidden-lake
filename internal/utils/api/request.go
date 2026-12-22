package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"

	"github.com/number571/go-peer/pkg/encoding"
)

const cMaxResponseBodySize = 64 << 20 // 64 MiB

func RequestWithReader(
	pCtx context.Context,
	pClient *http.Client,
	pMethod, pURL string,
	pHeader http.Header,
	pR io.Reader,
) (http.Header, []byte, error) {
	contentType := CApplicationOctetStream

	req, err := http.NewRequestWithContext(
		pCtx,
		pMethod,
		pURL,
		pR,
	)
	if err != nil {
		return nil, nil, errors.Join(ErrBuildRequest, err)
	}

	maps.Copy(req.Header, pHeader)
	req.Header.Set("Content-Type", contentType)

	resp, err := pClient.Do(req)
	if err != nil {
		return nil, nil, errors.Join(ErrBadRequest, err)
	}
	defer func() { _ = resp.Body.Close() }()

	result, err := loadResponse(resp.StatusCode, resp.Body)
	if err != nil {
		return nil, nil, errors.Join(ErrLoadResponse, err)
	}
	return resp.Header, result, nil
}

func RequestWithWriter(
	pW io.Writer,
	pCtx context.Context,
	pClient *http.Client,
	pMethod, pURL string,
	pHeader http.Header,
	pData interface{},
) (http.Header, error) {
	var (
		contentType string
		reqBytes    []byte
	)

	switch x := pData.(type) {
	case []byte:
		contentType = CApplicationOctetStream
		reqBytes = x
	case string:
		contentType = CTextPlain
		reqBytes = []byte(x)
	default:
		contentType = CApplicationJSON
		reqBytes, _ = encoding.SerializeJSON(x)
	}

	req, err := http.NewRequestWithContext(
		pCtx,
		pMethod,
		pURL,
		bytes.NewBuffer(reqBytes),
	)
	if err != nil {
		return nil, errors.Join(ErrBuildRequest, err)
	}

	maps.Copy(req.Header, pHeader)
	req.Header.Set("Content-Type", contentType)

	resp, err := pClient.Do(req)
	if err != nil {
		return nil, errors.Join(ErrBadRequest, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if statusCode := resp.StatusCode; statusCode < 200 || statusCode >= 300 {
		return nil, errors.Join(ErrBadStatusCode, fmt.Errorf("status code: %d", statusCode)) //nolint: err113
	}

	buf := make([]byte, 2048)
	if _, err := io.CopyBuffer(pW, resp.Body, buf); err != nil {
		return nil, errors.Join(ErrReadResponse, err)
	}

	return resp.Header, nil
}

func Request(
	pCtx context.Context,
	pClient *http.Client,
	pMethod, pURL string,
	pHeader http.Header,
	pData interface{},
) (http.Header, []byte, error) {
	var (
		contentType string
		reqBytes    []byte
	)

	switch x := pData.(type) {
	case []byte:
		contentType = CApplicationOctetStream
		reqBytes = x
	case string:
		contentType = CTextPlain
		reqBytes = []byte(x)
	default:
		contentType = CApplicationJSON
		reqBytes, _ = encoding.SerializeJSON(x)
	}

	req, err := http.NewRequestWithContext(
		pCtx,
		pMethod,
		pURL,
		bytes.NewBuffer(reqBytes),
	)
	if err != nil {
		return nil, nil, errors.Join(ErrBuildRequest, err)
	}

	maps.Copy(req.Header, pHeader)
	req.Header.Set("Content-Type", contentType)

	resp, err := pClient.Do(req)
	if err != nil {
		return nil, nil, errors.Join(ErrBadRequest, err)
	}
	defer func() { _ = resp.Body.Close() }()

	result, err := loadResponse(resp.StatusCode, resp.Body)
	if err != nil {
		return nil, nil, errors.Join(ErrLoadResponse, err)
	}
	return resp.Header, result, nil
}

func loadResponse(pStatusCode int, pReader io.ReadCloser) ([]byte, error) {
	resp, err := io.ReadAll(io.LimitReader(pReader, cMaxResponseBodySize))
	if err != nil {
		return nil, errors.Join(ErrReadResponse, err)
	}
	if pStatusCode < 200 || pStatusCode >= 300 {
		return nil, errors.Join(ErrBadStatusCode, fmt.Errorf("status code: %d", pStatusCode)) //nolint: err113
	}
	return resp, nil
}
