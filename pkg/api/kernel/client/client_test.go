package client

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/number571/go-peer/pkg/crypto/asymmetric"
	hlk_settings "github.com/number571/hidden-lake/internal/kernel/pkg/settings"
	"github.com/number571/hidden-lake/pkg/api"
	"github.com/number571/hidden-lake/pkg/api/kernel/client/scheme"
	"github.com/number571/hidden-lake/pkg/network/request"
	"github.com/number571/hidden-lake/pkg/network/response"
)

func TestError(t *testing.T) {
	t.Parallel()

	str := "value"
	err := &SError{str}
	if err.Error() != errPrefix+str {
		t.Fatal("incorrect err.Error()")
	}
}

func TestClientOKAndErrors(t *testing.T) { //nolint:gocyclo,maintidx
	t.Parallel()

	const authToken = "test-auth-token" //nolint:gosec
	pubKey := asymmetric.NewPrivKey().GetPubKey()

	var (
		indexResp      = hlk_settings.CAppFullName
		settingsResp   = `{"network_key":"test-net","message_size_bytes":8192,"payload_size_bytes":4096}`
		friendsResp    = `[["alice","` + pubKey.ToString() + `"]]`
		onlinesResp    = `["tcp://127.0.0.1:9001"]`
		connectsResp   = `["tcp://127.0.0.1:9002"]`
		fetchRespBytes = response.NewResponseBuilder().WithCode(http.StatusOK).WithBody([]byte("pong")).Build().ToString()
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(api.CHeaderAuthToken) != authToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case hlk_settings.CHandleIndexPath:
			_, _ = w.Write([]byte(indexResp))
		case hlk_settings.CHandleConfigSettingsPath:
			_, _ = w.Write([]byte(settingsResp))
		case hlk_settings.CHandleConfigFriendsPath:
			if r.Method == http.MethodGet {
				_, _ = w.Write([]byte(friendsResp))
				return
			}
			w.WriteHeader(http.StatusOK)
		case hlk_settings.CHandleNetworkOnlinePath:
			if r.Method == http.MethodGet {
				_, _ = w.Write([]byte(onlinesResp))
				return
			}
			w.WriteHeader(http.StatusOK)
		case hlk_settings.CHandleConfigConnectsPath:
			if r.Method == http.MethodGet {
				_, _ = w.Write([]byte(connectsResp))
				return
			}
			w.WriteHeader(http.StatusOK)
		case hlk_settings.CHandleNetworkRequestPath:
			if r.Method == http.MethodPost {
				_, _ = w.Write([]byte(fetchRespBytes))
				return
			}
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	u, _ := url.Parse(srv.URL)
	p, _ := strconv.Atoi(u.Port())

	ctx := context.Background()
	cl := NewClient(uint16(p), authToken, srv.Client()) //nolint:gosec

	// 1. Успешные сценарии всех методов клиента
	if err := cl.GetIndex(ctx); err != nil {
		t.Fatalf("GetIndex failed: %v", err)
	}

	sett, err := cl.GetSettings(ctx)
	if err != nil || sett.GetNetworkKey() != "test-net" || sett.GetPayloadSizeBytes() != 4096 {
		t.Fatalf("GetSettings failed: %v, sett=%v", err, sett)
	}

	pKey := scheme.NewParticipantKey(scheme.CHybridScheme, pubKey)
	if err := cl.AddFriend(ctx, "alice", pKey); err != nil {
		t.Fatalf("AddFriend failed: %v", err)
	}
	friends, err := cl.GetFriends(ctx, scheme.CHybridScheme)
	if err != nil || len(friends) != 1 || friends["alice"].ToString() != pubKey.ToString() {
		t.Fatalf("GetFriends failed: %v, friends=%v", err, friends)
	}
	if err := cl.DelFriend(ctx, "alice"); err != nil {
		t.Fatalf("DelFriend failed: %v", err)
	}

	if err := cl.AddConnection(ctx, "tcp://127.0.0.1:9002"); err != nil {
		t.Fatalf("AddConnection failed: %v", err)
	}
	conns, err := cl.GetConnections(ctx)
	if err != nil || len(conns) != 1 || conns[0] != "tcp://127.0.0.1:9002" {
		t.Fatalf("GetConnections failed: %v, conns=%v", err, conns)
	}
	if err := cl.DelConnection(ctx, "tcp://127.0.0.1:9002"); err != nil {
		t.Fatalf("DelConnection failed: %v", err)
	}

	onlines, err := cl.GetOnlines(ctx)
	if err != nil || len(onlines) != 1 || onlines[0] != "tcp://127.0.0.1:9001" {
		t.Fatalf("GetOnlines failed: %v, onlines=%v", err, onlines)
	}
	if err := cl.DelOnline(ctx, "tcp://127.0.0.1:9001"); err != nil {
		t.Fatalf("DelOnline failed: %v", err)
	}

	req := request.NewRequestBuilder().WithMethod(http.MethodGet).WithHost("svc").WithPath("/ping").Build()
	if err := cl.SendRequest(ctx, "alice", req); err != nil {
		t.Fatalf("SendRequest failed: %v", err)
	}
	rsp, err := cl.FetchRequest(ctx, "alice", req)
	if err != nil || string(rsp.GetBody()) != "pong" {
		t.Fatalf("FetchRequest failed: %v, rsp=%v", err, rsp)
	}

	// 2. Ветки ошибок валидации и декодирования ответов
	indexResp = "wrong-service-title"
	if err := cl.GetIndex(ctx); !errors.Is(err, ErrInvalidTitle) {
		t.Fatalf("expected ErrInvalidTitle, got: %v", err)
	}

	settingsResp = "{invalid-json" //nolint:goconst
	if _, err := cl.GetSettings(ctx); !errors.Is(err, ErrDecodeResponse) {
		t.Fatalf("expected ErrDecodeResponse in GetSettings, got: %v", err)
	}

	friendsResp = "{invalid-json" //nolint:goconst
	if _, err := cl.GetFriends(ctx, scheme.CHybridScheme); !errors.Is(err, ErrDecodeResponse) {
		t.Fatalf("expected ErrDecodeResponse in GetFriends, got: %v", err)
	}

	friendsResp = `[["alice","invalid-pub-key"]]`
	if _, err := cl.GetFriends(ctx, scheme.CHybridScheme); !errors.Is(err, ErrInvalidParticipantKey) {
		t.Fatalf("expected ErrInvalidParticipantKey in GetFriends, got: %v", err)
	}

	onlinesResp = "{invalid-json"
	if _, err := cl.GetOnlines(ctx); !errors.Is(err, ErrDecodeResponse) {
		t.Fatalf("expected ErrDecodeResponse in GetOnlines, got: %v", err)
	}

	connectsResp = "{invalid-json"
	if _, err := cl.GetConnections(ctx); !errors.Is(err, ErrDecodeResponse) {
		t.Fatalf("expected ErrDecodeResponse in GetConnections, got: %v", err)
	}

	fetchRespBytes = "{invalid-response-json"
	if _, err := cl.FetchRequest(ctx, "alice", req); !errors.Is(err, ErrDecodeResponse) {
		t.Fatalf("expected ErrDecodeResponse in FetchRequest, got: %v", err)
	}

	// 3. Ошибки HTTP-запросов (неверный токен -> 401 -> ErrBadRequest)
	badClient := NewClient(0, "wrong-token", srv.Client())
	if err := badClient.GetIndex(ctx); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest on GetIndex, got: %v", err)
	}
	if _, err := badClient.GetSettings(ctx); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest on GetSettings, got: %v", err)
	}
	if _, err := badClient.GetFriends(ctx, scheme.CHybridScheme); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest on GetFriends, got: %v", err)
	}
	if err := badClient.AddFriend(ctx, "alice", pKey); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest on AddFriend, got: %v", err)
	}
	if err := badClient.DelFriend(ctx, "alice"); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest on DelFriend, got: %v", err)
	}
	if _, err := badClient.GetOnlines(ctx); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest on GetOnlines, got: %v", err)
	}
	if err := badClient.DelOnline(ctx, "tcp://127.0.0.1:9001"); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest on DelOnline, got: %v", err)
	}
	if _, err := badClient.GetConnections(ctx); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest on GetConnections, got: %v", err)
	}
	if err := badClient.AddConnection(ctx, "tcp://127.0.0.1:9002"); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest on AddConnection, got: %v", err)
	}
	if err := badClient.DelConnection(ctx, "tcp://127.0.0.1:9002"); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest on DelConnection, got: %v", err)
	}
	if err := badClient.SendRequest(ctx, "alice", req); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest on SendRequest, got: %v", err)
	}
	if _, err := badClient.FetchRequest(ctx, "alice", req); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest on FetchRequest, got: %v", err)
	}
}
