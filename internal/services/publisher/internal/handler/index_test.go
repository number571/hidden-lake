package handler

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/number571/go-peer/pkg/crypto/asymmetric"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer2"
	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/hidden-lake/internal/services/publisher/internal/database"
	"github.com/number571/hidden-lake/internal/services/publisher/pkg/app/config"
	logger_std "github.com/number571/hidden-lake/internal/utils/logger/std"
	hlk_client "github.com/number571/hidden-lake/pkg/api/kernel/client"
	"github.com/number571/hidden-lake/pkg/api/kernel/client/scheme"
	hlk_config "github.com/number571/hidden-lake/pkg/api/kernel/config"
	hls_client "github.com/number571/hidden-lake/pkg/api/services/publisher/client"
	"github.com/number571/hidden-lake/pkg/api/services/publisher/client/dto"
	"github.com/number571/hidden-lake/pkg/network/request"
	"github.com/number571/hidden-lake/pkg/network/response"
)

func TestErrorsAPI(t *testing.T) {
	t.Parallel()

	client := hls_client.NewClient("", &http.Client{})

	if err := client.GetIndex(context.Background()); err == nil {
		t.Fatal("success incorrect getIndex")
	}
	if _, err := client.GetPushLimit(context.Background()); err == nil {
		t.Fatal("success incorrect getPushLimit")
	}
	if _, err := client.GetBoxSize(context.Background(), ""); err == nil {
		t.Fatal("success incorrect GetBoxSize")
	}
	if _, _, _, err := client.ListenMessage(context.Background(), ""); err == nil {
		t.Fatal("success incorrect listenChat")
	}
	if _, _, err := client.PushMessageToBox(context.Background(), "", "", []byte{}); err == nil {
		t.Fatal("success incorrect pushMessage")
	}
	if _, err := client.LoadMessageFromBoxByEnum(context.Background(), "", 0); err == nil {
		t.Fatal("success incorrect loadMessageByEnum")
	}
	if _, _, err := client.LoadMessageFromBoxByUID(context.Background(), "", ""); err == nil {
		t.Fatal("success incorrect loadMessageByUID")
	}
}

func TestHandleIndexAPI(t *testing.T) {
	t.Parallel()

	httpLogger := logger_std.NewStdLogger(
		func() logger_std.ILogging {
			logging, err := logger_std.LoadLogging([]string{})
			if err != nil {
				panic(err)
			}
			return logging
		}(),
		func(_ logger.ILogArg) string {
			return ""
		},
	)

	handler := HandleIndexAPI(httpLogger)
	if err := indexAPIRequestOK(handler); err != nil {
		t.Fatal(err)
	}
}

func indexAPIRequestOK(handler http.HandlerFunc) error {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	handler(w, req)
	res := w.Result()
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return errors.New("bad status code") // nolint: err113
	}

	if _, err := io.ReadAll(res.Body); err != nil {
		return err
	}

	return nil
}

var (
	_ hlk_client.IClient = &tsHLKClient{}
)

type tsHLKClient struct {
	fSettingsOK       bool
	fSendOK           bool
	fSmallPayloadSize bool
	fRespBuilder      response.IResponseBuilder
}

func newTsHLKClient(pSettingsOK bool, pSendOK bool, pSmallPayloadSize bool, pRespBuilder response.IResponseBuilder) *tsHLKClient {
	return &tsHLKClient{
		fSettingsOK:       pSettingsOK,
		fSendOK:           pSendOK,
		fSmallPayloadSize: pSmallPayloadSize,
		fRespBuilder:      pRespBuilder,
	}
}

func (p *tsHLKClient) GetIndex(context.Context) error { return nil }
func (p *tsHLKClient) GetSettings(context.Context) (hlk_config.IConfigSettings, error) {
	if !p.fSettingsOK {
		return nil, errors.New("error") // nolint: err113
	}
	payloadSize := uint64(1024)
	if p.fSmallPayloadSize {
		payloadSize = 6
	}
	return &hlk_config.SConfigSettings{
		FPayloadSizeBytes: payloadSize,
	}, nil
}

func (p *tsHLKClient) GetOnlines(context.Context) ([]string, error) {
	return []string{"tcp://aaa"}, nil
}
func (p *tsHLKClient) DelOnline(context.Context, string) error { return nil }

func (p *tsHLKClient) GetFriends(context.Context, scheme.ISchemeType) (map[string]layer2.IParticipantKey, error) {
	return map[string]layer2.IParticipantKey{
		"abc": asymmetric.NewPrivKey().GetPubKey(),
	}, nil
}

func (p *tsHLKClient) AddFriend(context.Context, string, layer2.IParticipantKey) error { return nil }
func (p *tsHLKClient) DelFriend(context.Context, string) error                         { return nil }

func (p *tsHLKClient) GetConnections(context.Context) ([]string, error) {
	return []string{"tcp://aaa"}, nil
}
func (p *tsHLKClient) AddConnection(context.Context, string) error { return nil }
func (p *tsHLKClient) DelConnection(context.Context, string) error { return nil }

func (p *tsHLKClient) SendRequest(context.Context, string, request.IRequest) error {
	if !p.fSendOK {
		return errors.New("error") // nolint: err113
	}
	return nil
}

func (p *tsHLKClient) FetchRequest(context.Context, string, request.IRequest) (response.IResponse, error) {
	if !p.fSendOK {
		return nil, errors.New("error") // nolint: err113
	}
	return p.fRespBuilder.Build(), nil
}

type tsConfig struct {
}

func (p *tsConfig) GetSettings() config.IConfigSettings {
	return &config.SConfigSettings{}
}
func (p *tsConfig) GetAddress() config.IAddress {
	return nil
}
func (p *tsConfig) GetLogging() logger_std.ILogging {
	return nil
}
func (p *tsConfig) GetConnection() string {
	return ""
}

type tsDatabase struct {
	fLoadOK bool
	fPushOK bool
	fRecvOK bool
	fMsg    dto.IMessage
}

func newTsDatabase(pLoadOK, pPushOK, pRecvOK bool) *tsDatabase {
	return &tsDatabase{
		fLoadOK: pLoadOK,
		fPushOK: pPushOK,
		fRecvOK: pRecvOK,
	}
}

func (p *tsDatabase) Close() error { return nil }

func (p *tsDatabase) Size(string) uint64 {
	return 1
}

func (p *tsDatabase) Push(_ string, pM dto.IMessage) (uint64, error) {
	if !p.fPushOK {
		return 0, errors.New("some error") // nolint: err113
	}
	p.fMsg = pM
	return 0, nil
}

func (p *tsDatabase) Recv(string, string) error {
	if !p.fRecvOK {
		return errors.New("some error") // nolint: err113
	}
	return nil
}

func (p *tsDatabase) LoadByUID(string, string) (uint64, dto.IMessage, error) {
	if !p.fLoadOK {
		return 0, nil, errors.New("some error") // nolint: err113
	}
	if p.fMsg == nil {
		return 0, nil, database.ErrNotFoundMessage
	}
	return 0, p.fMsg, nil
}

func (p *tsDatabase) LoadByEnum(string, uint64) (dto.IMessage, error) {
	if !p.fLoadOK {
		return nil, errors.New("some error") // nolint: err113
	}
	if p.fMsg == nil {
		return nil, database.ErrNotFoundMessage
	}
	return p.fMsg, nil
}
