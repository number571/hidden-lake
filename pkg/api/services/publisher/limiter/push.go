package limiter

import (
	"context"
	"net/http"

	hls_settings "github.com/number571/hidden-lake/internal/services/publisher/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/pldsize"
	hlk_client "github.com/number571/hidden-lake/pkg/api/kernel/client"
	hlk_request "github.com/number571/hidden-lake/pkg/network/request"
	hlk_response "github.com/number571/hidden-lake/pkg/network/response"
)

var (
	gPushReqSize = uint64(len(
		hlk_request.NewRequestBuilder().
			WithMethod(http.MethodPost).
			WithHost(hls_settings.CAppShortName).
			WithPath("/push?uid=0000000000000000000000").
			WithBody([]byte{}).
			Build().
			ToBytes(),
	))
	gPushRspSize = uint64(len(
		hlk_response.NewResponseBuilder().
			WithCode(200).
			WithBody([]byte("18446744073709551616")).
			Build().
			ToBytes(),
	))
)

func GetLimitOnPushRequestSize(pCtx context.Context, pHlkClient hlk_client.IClient) (uint64, error) {

	return pldsize.GetLimitBySize(pCtx, pHlkClient, gPushReqSize)
}

func GetLimitOnPushResponseSize(pCtx context.Context, pHlkClient hlk_client.IClient) (uint64, error) {
	return pldsize.GetLimitBySize(pCtx, pHlkClient, gPushRspSize)
}
