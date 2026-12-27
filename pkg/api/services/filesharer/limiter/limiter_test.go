package limiter

import (
	"context"
	"testing"

	"github.com/number571/hidden-lake/internal/utils/pldsize"
	hlk_client "github.com/number571/hidden-lake/pkg/api/kernel/client"
	hlk_config "github.com/number571/hidden-lake/pkg/api/kernel/config"

	"github.com/number571/hidden-lake/pkg/api/kernel/client/scheme"
	"github.com/number571/hidden-lake/pkg/network/request"
	"github.com/number571/hidden-lake/pkg/network/response"
)

type tsTest struct {
	d string
	f func(context.Context, hlk_client.IClient) (uint64, error)
	r uint64
}

func TestLimiter(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	hlkClient := &tsHLKClient{pldsize.CStdPayloadMinSize}

	tt := []tsTest{
		{d: "info_request", f: GetLimitOnInfoRequestSize, r: 48},
		{d: "info_response", f: GetLimitOnInfoResponseSize, r: 27},
		{d: "list_request", f: GetLimitOnListRequestSize, r: 45},
		{d: "list_response", f: GetLimitOnListResponseSize, r: 81},
		{d: "load_request", f: GetLimitOnLoadRequestSize, r: 21},
		{d: "load_response", f: GetLimitOnLoadResponseSize, r: 68},
	}

	for _, tt := range tt {
		v, err := tt.f(ctx, hlkClient)
		if err != nil {
			t.Fatalf("%s: %s", tt.d, err)
		}
		if v != tt.r {
			t.Fatalf("%s: got(%d) != except(%d)", tt.d, v, tt.r)
		}
	}
}

type tsHLKClient struct {
	fPldSoze uint64
}

func (p *tsHLKClient) GetIndex(context.Context) error { return nil }
func (p *tsHLKClient) GetSettings(context.Context) (hlk_config.IConfigSettings, error) {
	return &hlk_config.SConfigSettings{FPayloadSizeBytes: p.fPldSoze}, nil
}

func (p *tsHLKClient) GetOnlines(context.Context) ([]string, error) {
	return []string{}, nil
}
func (p *tsHLKClient) DelOnline(context.Context, string) error { return nil }

func (p *tsHLKClient) GetFriends(context.Context, scheme.ISchemeType) (map[string]scheme.IParticipantKey, error) {
	return map[string]scheme.IParticipantKey{}, nil
}

func (p *tsHLKClient) AddFriend(context.Context, string, scheme.IParticipantKey) error { return nil }
func (p *tsHLKClient) DelFriend(context.Context, string) error                         { return nil }

func (p *tsHLKClient) GetConnections(context.Context) ([]string, error) {
	return []string{}, nil
}
func (p *tsHLKClient) AddConnection(context.Context, string) error { return nil }
func (p *tsHLKClient) DelConnection(context.Context, string) error { return nil }

func (p *tsHLKClient) SendRequest(context.Context, string, request.IRequest) error {
	return nil
}

func (p *tsHLKClient) FetchRequest(_ context.Context, _ string, pReq request.IRequest) (response.IResponse, error) {
	return nil, nil
}
