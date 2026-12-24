package api

import (
	"net/http"
	"time"
)

func NewHTTPClient(pTimeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: pTimeout,
		Transport: &http.Transport{
			Proxy:             nil,
			DisableKeepAlives: true,
		},
	}
}
