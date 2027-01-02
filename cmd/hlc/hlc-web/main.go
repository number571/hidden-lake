package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/hidden-lake/build"
	"github.com/number571/hidden-lake/pkg/api"
	"github.com/number571/hidden-lake/pkg/api/kernel/client/scheme"
	"github.com/number571/hidden-lake/pkg/api/services/publisher/client/dto"

	hlk_client "github.com/number571/hidden-lake/pkg/api/kernel/client"
	hls_filesharer_client "github.com/number571/hidden-lake/pkg/api/services/filesharer/client"
	hls_notifier_client "github.com/number571/hidden-lake/pkg/api/services/notifier/client"
	hls_publisher_client "github.com/number571/hidden-lake/pkg/api/services/publisher/client"
)

//go:embed web
var webFS embed.FS

const (
	appVersion = "v0.1.0"
)

const (
	maxLogLines            = 500
	filesharerMsgPrefix    = "hls-filesharer:"
	downloadsDir           = "hlc-web.stg"
	servicePingInterval    = 5 * time.Second
	friendPingInterval     = 3 * time.Minute
	listenRetryInterval    = 1 * time.Second
	filesharerPollInterval = 3 * time.Second
)

var (
	gHiddenLakeVersion = build.GetVersion()
)

var (
	gWebAddr        = uint64(0)
	gKernelAddr     = uint64(0)
	gPublisherAddr  = uint64(0)
	gNotifierAddr   = uint64(0)
	gFilesharerAddr = uint64(0)

	hlkClient               hlk_client.IClient
	hlsPublisherClient      hls_publisher_client.IClient
	hlsPublisherClientLocal hls_publisher_client.IClient
	hlsNotifierClient       hls_notifier_client.IClient
	hlsFilesharerClient     hls_filesharer_client.IClient
)

// --- Структуры данных для JSON API ---

type LogEntry struct {
	Time  string `json:"time"`
	Level string `json:"level"`
	Msg   string `json:"msg"`
}

type ServiceStatus struct {
	Name      string `json:"name"`
	Endpoint  uint16 `json:"endpoint"`
	Connected bool   `json:"connected"`
}

type FriendInfo struct {
	Alias  string `json:"alias"`
	Key    string `json:"key"`
	Online bool   `json:"online"`
	Unread bool   `json:"unread"`
}

type ChatMessageDTO struct {
	IsOwn     bool   `json:"isOwn"`
	Sender    string `json:"sender"`
	Text      string `json:"text"`
	Timestamp string `json:"timestamp"`
	Status    string `json:"status"` // "sent" | "received"
	IsFile    bool   `json:"isFile"`
	FileName  string `json:"fileName"`
	FileSize  string `json:"fileSize"`
}

type RemoteProcDTO struct {
	Alias    string `json:"alias"`
	FileName string `json:"fileName"`
	IncIndex uint64 `json:"incIndex"`
	Download uint64 `json:"download"`
	FileSize uint64 `json:"fileSize"`
	Finished bool   `json:"finished"`
}

type SSEEvent struct {
	Type    string `json:"type"`
	Payload any    `json:"payload"`
}

// --- Состояние сервера в памяти ---

type AppState struct {
	mu           sync.RWMutex
	networkKey   string
	services     []ServiceStatus
	friendOnline map[string]bool
	unread       map[string]bool
	logs         []LogEntry
	subscribers  map[chan SSEEvent]struct{}
}

func newAppState() *AppState {
	return &AppState{
		services: []ServiceStatus{
			{Name: "HLK", Endpoint: uint16(gKernelAddr)},                //nolint:gosec
			{Name: "HLS=filesharer", Endpoint: uint16(gFilesharerAddr)}, //nolint:gosec
			{Name: "HLS=publisher", Endpoint: uint16(gPublisherAddr)},   //nolint:gosec
			{Name: "HLS=notifier", Endpoint: uint16(gNotifierAddr)},     //nolint:gosec
		},
		friendOnline: make(map[string]bool),
		unread:       make(map[string]bool),
		logs:         make([]LogEntry, 0, maxLogLines),
		subscribers:  make(map[chan SSEEvent]struct{}),
	}
}

func (s *AppState) addLog(level, format string, args ...any) {
	entry := LogEntry{
		Time:  time.Now().Format("15:04:05.000"),
		Level: level,
		Msg:   fmt.Sprintf(format, args...),
	}
	s.mu.Lock()
	s.logs = append(s.logs, entry)
	if len(s.logs) > maxLogLines {
		s.logs = s.logs[len(s.logs)-maxLogLines:]
	}
	s.mu.Unlock()
	s.broadcast(SSEEvent{Type: "log", Payload: entry})
}

func (s *AppState) subscribe() chan SSEEvent {
	ch := make(chan SSEEvent, 32)
	s.mu.Lock()
	s.subscribers[ch] = struct{}{}
	s.mu.Unlock()
	return ch
}

func (s *AppState) unsubscribe(ch chan SSEEvent) {
	s.mu.Lock()
	delete(s.subscribers, ch)
	close(ch)
	s.mu.Unlock()
}

func (s *AppState) broadcast(ev SSEEvent) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for ch := range s.subscribers {
		select {
		case ch <- ev:
		default:
		}
	}
}

var state *AppState

func init() {
	webAddr := flag.Uint64("web", 8080, "address of the Web GUI")
	flag.Uint64Var(webAddr, "w", *webAddr, "alias for -web")

	kernelAddr := flag.Uint64("kernel", 9572, "address of the HLK")
	flag.Uint64Var(kernelAddr, "k", *kernelAddr, "alias for -kernel")

	publisherAddr := flag.Uint64("publisher", 9551, "address of the HLS=publisher")
	flag.Uint64Var(publisherAddr, "p", *publisherAddr, "alias for -publisher")

	notifierAddr := flag.Uint64("notifier", 9591, "address of the HLS=notifier")
	flag.Uint64Var(notifierAddr, "n", *notifierAddr, "alias for -notifier")

	filesharerAddr := flag.Uint64("filesharer", 9541, "address of the HLS=filesharer")
	flag.Uint64Var(filesharerAddr, "f", *filesharerAddr, "alias for -filesharer")

	flag.Parse()

	gWebAddr = *webAddr
	initClients(*kernelAddr, *publisherAddr, *notifierAddr, *filesharerAddr)
	state = newAppState()
}

func initClients(kernelAddr, publisherAddr, notifierAddr, filesharerAddr uint64) {
	authToken := os.Getenv(api.CEnvKeyAuthToken)
	timeout := build.GetSettings().GetHttpCallbackTimeout()

	gKernelAddr = kernelAddr
	hlkClient = hlk_client.NewClient(uint16(kernelAddr), authToken, newHTTPClient(timeout)) //nolint:gosec

	gPublisherAddr = publisherAddr
	hlsPublisherClient = hls_publisher_client.NewClient(
		uint16(publisherAddr), //nolint:gosec
		authToken,
		newHTTPClient(timeout),
		hls_publisher_client.WithPublic(false),
		hls_publisher_client.WithRemoteType(dto.CRemoteEnabledWithoutWaitResponse),
	)
	hlsPublisherClientLocal = hls_publisher_client.NewClient(
		uint16(publisherAddr), //nolint:gosec
		authToken,
		newHTTPClient(timeout),
		hls_publisher_client.WithPublic(false),
		hls_publisher_client.WithRemoteType(dto.CRemoteDisabled),
	)

	gNotifierAddr = notifierAddr
	hlsNotifierClient = hls_notifier_client.NewClient(
		uint16(notifierAddr), //nolint:gosec
		authToken,
		newHTTPClient(timeout),
		hls_notifier_client.WithWaitResponse(true),
	)

	gFilesharerAddr = filesharerAddr
	hlsFilesharerClient = hls_filesharer_client.NewClient(
		uint16(filesharerAddr), //nolint:gosec
		authToken,
		newHTTPClient(timeout),
		hls_filesharer_client.WithPublic(false),
	)
}

func newHTTPClient(pTimeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: pTimeout,
		Transport: &http.Transport{
			Proxy:             nil,
			DisableKeepAlives: true,
		},
	}
}

// --- Фоновые задачи (пинг сервисов, пинг друзей, real-time ListenMessage) ---

func startBackgroundWorkers(ctx context.Context) {
	// 1. Пинг локальных сервисов Hidden Lake + получение NetworkKey
	go func() {
		pingOnce := func() {
			reqCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()

			sett, err := hlkClient.GetSettings(reqCtx)
			hlkOK := (err == nil)
			nk := ""
			if sett != nil {
				nk = sett.GetNetworkKey()
			}

			fsOK := (hlsFilesharerClient.GetIndex(reqCtx) == nil)
			pubOK := (hlsPublisherClient.GetIndex(reqCtx) == nil)
			notOK := (hlsNotifierClient.GetIndex(reqCtx) == nil)

			state.mu.Lock()
			if nk != "" {
				state.networkKey = nk
			}
			state.services[0].Connected = hlkOK
			state.services[1].Connected = fsOK
			state.services[2].Connected = pubOK
			state.services[3].Connected = notOK
			svcsCopy := append([]ServiceStatus(nil), state.services...)
			curNK := state.networkKey
			state.mu.Unlock()

			state.broadcast(SSEEvent{
				Type: "services",
				Payload: map[string]any{
					"networkKey": curNK,
					"services":   svcsCopy,
				},
			})
		}

		pingOnce()
		ticker := time.NewTicker(servicePingInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				pingOnce()
			}
		}
	}()

	// 2. Пинг друзей через HLS=notifier
	go func() {
		ticker := time.NewTicker(friendPingInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				pingAllFriends(ctx)
			}
		}
	}()

	// 3. Подписка на входящие сообщения в real-time (HLS=publisher)
	go func() {
		for {
			if ctx.Err() != nil {
				return
			}
			sender, _, msg, err := hlsPublisherClient.ListenMessage(ctx, "hlc-web")
			if err != nil {
				if errors.Is(err, context.Canceled) {
					return
				}
				state.addLog("WARN", "ListenMessage (%v), retry in %v...", err, listenRetryInterval)
				select {
				case <-ctx.Done():
					return
				case <-time.After(listenRetryInterval):
					continue
				}
			}

			t1, _ := time.Parse(time.DateTime, msg.GetBody().GetTimestamp())
			ts := t1.Format("15:04")
			txt, fName, isFile := parsePublisherPayload(string(msg.GetBody().GetData()))

			dtoMsg := ChatMessageDTO{
				IsOwn:     false,
				Sender:    sender,
				Text:      txt,
				Timestamp: ts,
				Status:    "received",
				IsFile:    isFile,
				FileName:  fName,
			}

			state.mu.Lock()
			state.friendOnline[sender] = true
			state.unread[sender] = true
			state.mu.Unlock()

			state.addLog("NET", "ListenMessage: new message from %s", sender)
			state.broadcast(SSEEvent{
				Type: "message",
				Payload: map[string]any{
					"alias":   sender,
					"message": dtoMsg,
				},
			})
		}
	}()
}

func pingAllFriends(ctx context.Context) {
	sett, err := hlkClient.GetSettings(ctx)
	if err != nil {
		return
	}
	friends, err := hlkClient.GetFriends(ctx, sett.GetCryptoSchemeType())
	if err != nil {
		return
	}
	for alias := range friends {
		err := hlsNotifierClient.SendNotification(ctx, alias, []byte{1})
		state.mu.Lock()
		state.friendOnline[alias] = (err == nil)
		state.mu.Unlock()
	}
	state.broadcast(SSEEvent{Type: "friends_updated"})
}

// --- Утилиты валидации и форматирования (из TUI) ---

func hasNotGraphicCharacters(pS string) bool {
	for _, c := range pS {
		if !unicode.IsPrint(c) {
			return true
		}
	}
	return false
}

func hasInvalidMessageChars(pS string) bool {
	for _, c := range pS {
		if !unicode.IsPrint(c) && c != '\n' {
			return true
		}
	}
	return false
}
func isValidFileName(name string) bool {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return false
	}
	return !hasNotGraphicCharacters(name)
}
func stripRandomSuffix(fileName string) string {
	base := filepath.Base(fileName)
	ext := filepath.Ext(base)
	if len(ext) == 17 {
		trimmed := strings.TrimSuffix(base, ext)
		if isValidFileName(trimmed) {
			return trimmed
		}
	}
	return base
}
func parsePublisherPayload(raw string) (text string, fileName string, isFile bool) {
	if strings.HasPrefix(raw, filesharerMsgPrefix) {
		name := strings.TrimPrefix(raw, filesharerMsgPrefix)
		if isValidFileName(name) {
			return "", name, true
		}
	}
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\t", "    ")
	if hasInvalidMessageChars(normalized) {
		return "", "", false
	}
	return normalized, "", false
}
func normalizeKey(raw string) string {
	replacer := strings.NewReplacer(" ", "", "\n", "", "\r", "", "\t", "")
	return replacer.Replace(strings.TrimSpace(raw))
}
func writeJSON(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(data)
}
func writeErr(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, map[string]string{"error": err.Error()})
}

// --- HTTP Handlers ---
func handleSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "SSE unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	ch := state.subscribe()
	defer state.unsubscribe(ch)
	for {
		select {
		case <-r.Context().Done():
			return
		case ev := <-ch:
			data, _ := json.Marshal(ev)
			_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}
}
func handleStatus(w http.ResponseWriter, r *http.Request) {
	state.mu.RLock()
	nk := state.networkKey
	svcs := append([]ServiceStatus(nil), state.services...)
	state.mu.RUnlock()
	hlVer := strings.TrimSpace(gHiddenLakeVersion)
	if hlVer == "" {
		hlVer = "unknown"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"appVersion":        appVersion,
		"hiddenLakeVersion": hlVer,
		"networkKey":        nk,
		"services":          svcs,
	})
}
func handleFriends(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	switch r.Method {
	case http.MethodGet:
		sett, err := hlkClient.GetSettings(ctx)
		if err != nil {
			state.addLog("ERR", "GetFriends settings error: %v", err)
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		friendsMap, err := hlkClient.GetFriends(ctx, sett.GetCryptoSchemeType())
		if err != nil {
			state.addLog("ERR", "GetFriends error: %v", err)
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		state.mu.RLock()
		list := make([]FriendInfo, 0, len(friendsMap))
		for alias, key := range friendsMap {
			clean := strings.TrimSpace(alias)
			if clean == "" {
				continue
			}
			list = append(list, FriendInfo{
				Alias:  clean,
				Key:    strings.TrimSpace(key.ToString()),
				Online: state.friendOnline[clean],
				Unread: state.unread[clean],
			})
		}
		state.mu.RUnlock()
		sort.Slice(list, func(i, j int) bool { return list[i].Alias < list[j].Alias })
		writeJSON(w, http.StatusOK, list)
	case http.MethodPost:
		var req struct {
			Alias string `json:"alias"`
			Key   string `json:"key"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		alias := strings.TrimSpace(req.Alias)
		rawKey := normalizeKey(req.Key)
		if alias == "" || rawKey == "" {
			writeErr(w, http.StatusBadRequest, errors.New("alias and key are required")) //nolint:err113
			return
		}
		sett, err := hlkClient.GetSettings(ctx)
		if err != nil {
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		pKey := scheme.LoadParticipantKey(sett.GetCryptoSchemeType(), rawKey)
		if pKey == nil {
			writeErr(w, http.StatusBadRequest, errors.New("invalid participant key")) //nolint:err113
			return
		}
		if err := hlkClient.AddFriend(ctx, alias, pKey); err != nil {
			state.addLog("ERR", "AddFriend (%s): %v", alias, err)
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		state.addLog("NET", "AddFriend: %s", alias)
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	case http.MethodDelete:
		alias := strings.TrimSpace(r.URL.Query().Get("alias"))
		if alias == "" {
			writeErr(w, http.StatusBadRequest, errors.New("alias is required")) //nolint:err113
			return
		}
		if err := hlkClient.DelFriend(ctx, alias); err != nil {
			state.addLog("ERR", "DelFriend (%s): %v", alias, err)
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		state.mu.Lock()
		delete(state.friendOnline, alias)
		delete(state.unread, alias)
		state.mu.Unlock()
		state.addLog("WARN", "DelFriend: %s", alias)
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
func handlePingFriends(w http.ResponseWriter, r *http.Request) {
	go pingAllFriends(context.Background())
	writeJSON(w, http.StatusOK, map[string]string{"status": "started"})
}
func handleConnections(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	switch r.Method {
	case http.MethodGet:
		conns, err := hlkClient.GetConnections(ctx)
		if err != nil {
			state.addLog("ERR", "GetConnections: %v", err)
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		if conns == nil {
			conns = []string{}
		}
		writeJSON(w, http.StatusOK, conns)
	case http.MethodPost:
		var req struct {
			Address string `json:"address"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		addr := strings.TrimSpace(req.Address)
		if addr == "" {
			writeErr(w, http.StatusBadRequest, errors.New("address is required")) //nolint:err113
			return
		}
		if err := hlkClient.AddConnection(ctx, addr); err != nil {
			state.addLog("ERR", "AddConnection (%s): %v", addr, err)
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		state.addLog("NET", "AddConnection: %s", addr)
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	case http.MethodDelete:
		addr := strings.TrimSpace(r.URL.Query().Get("address"))
		if addr == "" {
			writeErr(w, http.StatusBadRequest, errors.New("address is required")) //nolint:err113
			return
		}
		if err := hlkClient.DelConnection(ctx, addr); err != nil {
			state.addLog("ERR", "DelConnection (%s): %v", addr, err)
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		state.addLog("WARN", "DelConnection: %s", addr)
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
func handleMessages(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	switch r.Method {
	case http.MethodGet:
		alias := strings.TrimSpace(r.URL.Query().Get("alias"))
		if alias == "" {
			writeErr(w, http.StatusBadRequest, errors.New("alias is required")) //nolint:err113
			return
		}
		state.mu.Lock()
		delete(state.unread, alias)
		state.mu.Unlock()
		const loadLimit = 256
		count, err := hlsPublisherClientLocal.GetBoxSize(ctx, alias)
		if err != nil {
			state.addLog("ERR", "GetBoxSize (%s): %v", alias, err)
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		index := uint64(0)
		if count >= loadLimit {
			index = count - loadLimit
		}
		items := make([]ChatMessageDTO, 0)
		for ; index < count; index++ {
			msg, err := hlsPublisherClientLocal.LoadMessageFromBoxByEnum(ctx, alias, index)
			if err != nil {
				break
			}
			isOwn := msg.GetHead().GetState() != dto.CIncomingState
			st := "sent"
			if !isOwn {
				st = "received"
			}
			t1, _ := time.Parse(time.DateTime, msg.GetBody().GetTimestamp())
			ts := t1.Format("15:04")
			txt, fName, isFile := parsePublisherPayload(string(msg.GetBody().GetData()))
			items = append(items, ChatMessageDTO{
				IsOwn:     isOwn,
				Sender:    alias,
				Text:      txt,
				Timestamp: ts,
				Status:    st,
				IsFile:    isFile,
				FileName:  fName,
			})
		}
		writeJSON(w, http.StatusOK, items)
	case http.MethodPost:
		var req struct {
			Alias string `json:"alias"`
			Text  string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		alias := strings.TrimSpace(req.Alias)
		text := strings.TrimSpace(req.Text)
		if alias == "" || text == "" {
			writeErr(w, http.StatusBadRequest, errors.New("alias and text are required")) //nolint:err113
			return
		}
		_, _, err := hlsPublisherClient.PushMessageToBox(ctx, alias, dto.NewMessageUID(), []byte(text))
		if err != nil {
			state.addLog("ERR", "PushMessageToBox (%s): %v", alias, err)
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		state.addLog("NET", "PushMessageToBox -> %s: %q", alias, text)
		writeJSON(w, http.StatusOK, ChatMessageDTO{
			IsOwn:     true,
			Sender:    alias,
			Text:      text,
			Timestamp: time.Now().Format("15:04"),
			Status:    "sent",
		})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
func handleFilesUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	alias := strings.TrimSpace(r.FormValue("alias"))
	if alias == "" {
		writeErr(w, http.StatusBadRequest, errors.New("alias is required")) //nolint:err113
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	defer func() { _ = file.Close() }()
	baseName := filepath.Base(header.Filename)
	if !isValidFileName(baseName) {
		writeErr(w, http.StatusBadRequest, errors.New("invalid file name")) //nolint:err113
		return
	}
	uniqueName := fmt.Sprintf("%s.%s", baseName, random.NewRandom().GetString(16))
	ctx := r.Context()
	if err := hlsFilesharerClient.PutLocalFile(ctx, alias, uniqueName, file); err != nil {
		state.addLog("ERR", "PutLocalFile (%s): %v", uniqueName, err)
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	payloadStr := filesharerMsgPrefix + uniqueName
	if _, _, err := hlsPublisherClient.PushMessageToBox(ctx, alias, dto.NewMessageUID(), []byte(payloadStr)); err != nil {
		state.addLog("ERR", "PushMessageToBox file (%s): %v", uniqueName, err)
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	state.addLog("NET", "PutLocalFile -> %s: %s (%d B)", alias, uniqueName, header.Size)
	writeJSON(w, http.StatusOK, ChatMessageDTO{
		IsOwn:     true,
		Sender:    alias,
		Timestamp: time.Now().Format("15:04"),
		Status:    "sent",
		IsFile:    true,
		FileName:  uniqueName,
		FileSize:  formatFileSize(header.Size),
	})
}
func handleFilesDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Alias    string `json:"alias"`
		FileName string `json:"fileName"`
		IsOwn    bool   `json:"isOwn"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if !isValidFileName(req.FileName) {
		writeErr(w, http.StatusBadRequest, errors.New("invalid file name")) //nolint:err113
		return
	}
	cleanName := stripRandomSuffix(req.FileName)
	if !isValidFileName(cleanName) {
		writeErr(w, http.StatusBadRequest, errors.New("invalid sanitized file name")) //nolint:err113
		return
	}
	absDir, err := filepath.Abs(downloadsDir)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	outPath := filepath.Join(absDir, cleanName)
	rel, err := filepath.Rel(absDir, outPath)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || strings.ContainsAny(rel, `/\`) {
		writeErr(w, http.StatusBadRequest, errors.New("path traversal detected")) //nolint:err113
		return
	}
	if err := os.MkdirAll(absDir, 0o700); err != nil { //nolint:gosec
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	tmpFile, err := os.CreateTemp(absDir, ".dl-*.tmp")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	tmpPath := tmpFile.Name()
	cleanupTmp := func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
	}
	ctx := r.Context()
	if req.IsOwn {
		if err := hlsFilesharerClient.GetLocalFile(tmpFile, ctx, req.Alias, req.FileName); err != nil {
			cleanupTmp()
			state.addLog("ERR", "GetLocalFile (%s): %v", req.FileName, err)
			writeErr(w, http.StatusBadGateway, err)
			return
		}
	} else {
		downloading, err := hlsFilesharerClient.GetRemoteFile(tmpFile, ctx, req.Alias, req.FileName)
		if err != nil {
			cleanupTmp()
			state.addLog("ERR", "GetRemoteFile (%s): %v", req.FileName, err)
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		if downloading {
			cleanupTmp()
			state.addLog("NET", "GetRemoteFile: download %s from %s", req.FileName, req.Alias)
			writeJSON(w, http.StatusAccepted, map[string]any{"downloading": true})
			return
		}
	}
	_ = tmpFile.Close()
	if err := os.Rename(tmpPath, outPath); err != nil {
		_ = os.Remove(tmpPath)
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	savedRel := filepath.Join(downloadsDir, cleanName)
	state.addLog("INFO", "File saved: %s", savedRel)
	writeJSON(w, http.StatusOK, map[string]any{
		"downloading": false,
		"savedPath":   savedRel,
		"cleanName":   cleanName,
	})
}
func handleFilesSaveBrowser(w http.ResponseWriter, r *http.Request) {
	cleanName := stripRandomSuffix(r.URL.Query().Get("name"))
	if !isValidFileName(cleanName) {
		http.Error(w, "invalid file name", http.StatusBadRequest)
		return
	}
	fullPath := filepath.Join(downloadsDir, cleanName)
	f, err := os.Open(fullPath) //nolint:gosec
	if err != nil {
		http.Error(w, "file not found", http.StatusNotFound)
		return
	}
	defer func() { _ = f.Close() }()
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", cleanName))
	w.Header().Set("Content-Type", "application/octet-stream")
	_, _ = io.Copy(w, f)
}
func handleProcs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	switch r.Method {
	case http.MethodGet:
		list, err := hlsFilesharerClient.GetRemoteListProc(ctx)
		if err != nil {
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		procs := make([]RemoteProcDTO, 0, len(list))
		for _, entry := range list {
			alias := entry.GetFriend()
			fileName := entry.GetFileName()
			proc := entry
			if detailed, pErr := hlsFilesharerClient.GetRemoteFileProc(ctx, alias, fileName); pErr == nil && detailed != nil {
				proc = detailed
			}
			dl := proc.GetDownload()
			sz := proc.GetFileSize()
			procs = append(procs, RemoteProcDTO{
				Alias:    alias,
				FileName: fileName,
				IncIndex: proc.GetIncIndex(),
				Download: dl,
				FileSize: sz,
				Finished: sz > 0 && dl >= sz,
			})
		}
		writeJSON(w, http.StatusOK, procs)
	case http.MethodDelete:
		alias := r.URL.Query().Get("alias")
		fileName := r.URL.Query().Get("fileName")
		if err := hlsFilesharerClient.DelRemoteFileProc(ctx, alias, fileName); err != nil {
			state.addLog("ERR", "DelRemoteFileProc (%s): %v", fileName, err)
			writeErr(w, http.StatusBadGateway, err)
			return
		}
		state.addLog("WARN", "DelRemoteFileProc: canceled %s (%s)", fileName, alias)
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
func handleLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete {
		state.mu.Lock()
		state.logs = make([]LogEntry, 0, maxLogLines)
		state.mu.Unlock()
		state.addLog("INFO", "Clear logs")
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	state.mu.RLock()
	logs := append([]LogEntry(nil), state.logs...)
	state.mu.RUnlock()
	writeJSON(w, http.StatusOK, logs)
}
func formatFileSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	suffixes := []string{"KB", "MB", "GB", "TB"}
	if exp >= len(suffixes) {
		exp = len(suffixes) - 1
	}
	return fmt.Sprintf("%.1f %s", float64(bytes)/float64(div), suffixes[exp])
}

func securityMiddleware(allowedHost string, next http.Handler) http.Handler {
	_, allowedPort, _ := net.SplitHostPort(allowedHost)

	isAllowedHost := func(h string) bool {
		if h == allowedHost {
			return true
		}
		host, port, err := net.SplitHostPort(h)
		if err != nil {
			return false
		}
		return port == allowedPort && (host == "127.0.0.1" || host == "localhost" || host == "::1")
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")

		if !isAllowedHost(r.Host) {
			http.Error(w, "invalid host", http.StatusForbidden)
			return
		}

		if origin := r.Header.Get("Origin"); origin != "" {
			originHost := strings.TrimPrefix(strings.TrimPrefix(origin, "http://"), "https://")
			if !isAllowedHost(originHost) {
				http.Error(w, "forbidden origin", http.StatusForbidden)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

func openBrowser(rawURL string) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return
	}
	if hasNotGraphicCharacters(rawURL) {
		return
	}

	safeURL := u.String()
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", safeURL) //nolint:gosec
	case "darwin":
		cmd = exec.Command("open", safeURL) //nolint:gosec
	default:
		cmd = exec.Command("xdg-open", safeURL) //nolint:gosec
	}
	_ = cmd.Start()
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	state.addLog("INFO", "Web GUI start on http://localhost:%d", gWebAddr)
	startBackgroundWorkers(ctx)
	mux := http.NewServeMux()
	subFS, err := fs.Sub(webFS, "web")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	mux.Handle("/", http.FileServer(http.FS(subFS)))
	mux.HandleFunc("/api/events", handleSSE)
	mux.HandleFunc("/api/status", handleStatus)
	mux.HandleFunc("/api/friends", handleFriends)
	mux.HandleFunc("/api/friends/ping", handlePingFriends)
	mux.HandleFunc("/api/connections", handleConnections)
	mux.HandleFunc("/api/messages", handleMessages)
	mux.HandleFunc("/api/files/upload", handleFilesUpload)
	mux.HandleFunc("/api/files/download", handleFilesDownload)
	mux.HandleFunc("/api/files/save", handleFilesSaveBrowser)
	mux.HandleFunc("/api/procs", handleProcs)
	mux.HandleFunc("/api/logs", handleLogs)

	ln, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", gWebAddr))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	actualAddr := ln.Addr().String()
	go openBrowser("http://" + actualAddr)

	log.Printf("HLC-Web listening on http://%s\n", actualAddr)
	if err := http.Serve(ln, securityMiddleware(actualAddr, mux)); err != nil { //nolint:gosec
		fmt.Fprintln(os.Stderr, err)
		return
	}
}
