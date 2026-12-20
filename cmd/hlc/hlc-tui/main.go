package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer2"
	"github.com/number571/hidden-lake/build"
	"github.com/number571/hidden-lake/pkg/api/kernel/client/scheme"
	hls_publisher_client "github.com/number571/hidden-lake/pkg/api/services/publisher/client"
	"github.com/number571/hidden-lake/pkg/api/services/publisher/client/dto"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
)

type focusArea int

const (
	focusSidebar focusArea = iota
	focusInput
	focusAddFriend
	focusServers
	focusAddServer
	focusDebug
	focusConfirmDelete
	focusSendFile
	focusFriendKey
	focusDownloads
	focusServices
)

type deleteTarget int

const (
	deleteNone deleteTarget = iota
	deleteFriend
	deleteServer
	deleteDownload
)

type uiLang int

const (
	langRU uiLang = iota
	langEN
)

type msgStatus int

const (
	statusSent msgStatus = iota
	statusDelivered
	statusReceived
)

const (
	sidebarWidth              = 24
	maxLogLines               = 500
	minKeyLength              = 8
	maxInputHeight            = 5
	minTermWidth              = 64
	minTermHeight             = 14
	maxVisibleFileSuggestions = 5
	servicePingInterval       = 5 * time.Second
	friendPingInterval        = 3 * time.Minute
	listenRetryInterval       = 1 * time.Second
	filesharerPollInterval    = 3 * time.Second
	filesharerMsgPrefix       = "hls-filesharer:"
	downloadsDir              = "hlc-tui.stg"
)

type chatMessage struct {
	isOwn     bool
	sender    string
	text      string
	timestamp string
	status    msgStatus
	isFile    bool
	fileName  string
	fileSize  string
}

type remoteProcItem struct {
	alias     string
	fileName  string
	incIndex  uint64
	download  uint64
	fileSize  uint64
	finished  bool
	errString string
}

type IClient interface {
	GetIndex(context.Context) error
}

type hlServiceItem struct {
	connected bool
	name      string
	endpoint  string
	client    IClient
}

// --- HLK / HLS API Сообщения и команды ---

type hlkFriendsLoadedMsg struct {
	friends map[string]layer2.IParticipantKey
	err     error
}

type hlkFriendAddedMsg struct {
	alias string
	pKey  layer2.IParticipantKey
	err   error
}

type hlkFriendDeletedMsg struct {
	alias string
	err   error
}

type hlkConnectionsLoadedMsg struct {
	connections []string
	err         error
}

type hlkConnectionAddedMsg struct {
	address string
	err     error
}

type hlkConnectionDeletedMsg struct {
	address string
	err     error
}

type servicesPingResultMsg struct {
	statuses   map[string]bool
	networkKey string
}

type publisherPushResultMsg struct {
	alias  string
	msgIdx int
	err    error
}

type publisherIncomingItem struct {
	isOwn     bool
	sender    string
	text      string
	timestamp string
}

type friendsPingResultMsg struct {
	online map[string]bool
}

type filesharerPutResultMsg struct {
	alias    string
	fileName string
	fileSize string
	err      error
}

type filesharerDownloadResultMsg struct {
	alias       string
	fileName    string
	savedPath   string
	downloading bool
	isOwn       bool
	err         error
}

type filesharerProcsLoadedMsg struct {
	procs []remoteProcItem
	err   error
}

type filesharerProcDeletedMsg struct {
	alias    string
	fileName string
	err      error
}

func hasNotGraphicCharacters(pS string) bool {
	for _, c := range pS {
		if !unicode.IsPrint(c) && c != '\n' && c != '\r' && c != '\t' {
			return true
		}
	}
	return false
}

func parsePublisherPayload(raw string) (text string, fileName string, isFile bool) {
	if strings.HasPrefix(raw, filesharerMsgPrefix) {
		name := strings.TrimPrefix(raw, filesharerMsgPrefix)
		if name != "" {
			return "", name, true
		}
	}
	if hasNotGraphicCharacters(raw) {
		return "<binary data>", "", false
	}
	return raw, "", false
}

func cmdGetFriends() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		sett, err := hlkClient.GetSettings(ctx)
		if err != nil {
			return hlkFriendsLoadedMsg{err: err}
		}

		friends, err := hlkClient.GetFriends(ctx, sett.GetCryptoSchemeType())
		if err != nil {
			return hlkFriendsLoadedMsg{err: err}
		}
		return hlkFriendsLoadedMsg{friends: friends}
	}
}

func cmdAddFriend(alias, rawKey string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		sett, err := hlkClient.GetSettings(ctx)
		if err != nil {
			return hlkFriendAddedMsg{alias: alias, err: err}
		}
		pKey, ok := scheme.LoadParticipantKey(sett.GetCryptoSchemeType(), rawKey)
		if !ok {
			return hlkFriendAddedMsg{alias: alias, err: errors.New("load participant key")}
		}
		err = hlkClient.AddFriend(ctx, alias, pKey)
		return hlkFriendAddedMsg{alias: alias, pKey: pKey, err: err}
	}
}

func cmdDelFriend(alias string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		err := hlkClient.DelFriend(ctx, alias)
		return hlkFriendDeletedMsg{alias: alias, err: err}
	}
}

func cmdGetConnections() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		conns, err := hlkClient.GetConnections(ctx)
		return hlkConnectionsLoadedMsg{connections: conns, err: err}
	}
}

func cmdAddConnection(address string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		err := hlkClient.AddConnection(ctx, address)
		return hlkConnectionAddedMsg{address: address, err: err}
	}
}

func cmdDelConnection(address string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		err := hlkClient.DelConnection(ctx, address)
		return hlkConnectionDeletedMsg{address: address, err: err}
	}
}

func cmdPushMessage(alias, text string, msgIdx int) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		_, _, err := hlsPublisherClient.PushMessageToBox(
			ctx,
			alias,
			dto.NewMessageUID(),
			[]byte(text),
		)
		return publisherPushResultMsg{
			alias:  alias,
			msgIdx: msgIdx,
			err:    err,
		}
	}
}

// cmdPutLocalFile загружает локальный файл в HLS=filesharer через PutLocalFile(ctx, alias, fileName, reader)
func cmdPutLocalFile(alias, absPath, fileName, fileSize string) tea.Cmd {
	return func() tea.Msg {
		f, err := os.Open(absPath)
		if err != nil {
			return filesharerPutResultMsg{
				alias:    alias,
				fileName: fileName,
				fileSize: fileSize,
				err:      err,
			}
		}
		defer f.Close()

		ctx := context.Background()
		err = hlsFilesharerClient.PutLocalFile(ctx, alias, fileName, f)
		return filesharerPutResultMsg{
			alias:    alias,
			fileName: fileName,
			fileSize: fileSize,
			err:      err,
		}
	}
}

// cmdDownloadFile скачивает файл аналогично Fyne-клиенту:
// если isOwn == true -> GetLocalFile(writer, ctx, alias, fileName)
// если isOwn == false -> GetRemoteFile(writer, ctx, alias, fileName)
func cmdDownloadFile(alias, fileName string, isOwn bool) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		if err := os.MkdirAll(downloadsDir, 0o755); err != nil {
			return filesharerDownloadResultMsg{
				alias:    alias,
				fileName: fileName,
				isOwn:    isOwn,
				err:      err,
			}
		}

		outPath := filepath.Join(downloadsDir, filepath.Base(fileName))
		writer, err := os.Create(outPath)
		if err != nil {
			return filesharerDownloadResultMsg{
				alias:    alias,
				fileName: fileName,
				isOwn:    isOwn,
				err:      err,
			}
		}

		if isOwn {
			err := hlsFilesharerClient.GetLocalFile(writer, ctx, alias, fileName)
			_ = writer.Close()
			if err != nil {
				_ = os.Remove(outPath)
				return filesharerDownloadResultMsg{
					alias:    alias,
					fileName: fileName,
					isOwn:    true,
					err:      err,
				}
			}
			return filesharerDownloadResultMsg{
				alias:     alias,
				fileName:  fileName,
				savedPath: outPath,
				isOwn:     true,
			}
		}

		downloading, err := hlsFilesharerClient.GetRemoteFile(writer, ctx, alias, fileName)
		_ = writer.Close()
		if err != nil {
			_ = os.Remove(outPath)
			return filesharerDownloadResultMsg{
				alias:    alias,
				fileName: fileName,
				isOwn:    false,
				err:      err,
			}
		}
		if downloading {
			_ = os.Remove(outPath)
			return filesharerDownloadResultMsg{
				alias:       alias,
				fileName:    fileName,
				downloading: true,
				isOwn:       false,
			}
		}

		return filesharerDownloadResultMsg{
			alias:     alias,
			fileName:  fileName,
			savedPath: outPath,
			isOwn:     false,
		}
	}
}

// cmdLoadFilesharerProcs получает список процессов скачивания (GetRemoteListProc + GetRemoteFileProc)
func cmdLoadFilesharerProcs() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		list, err := hlsFilesharerClient.GetRemoteListProc(ctx)
		if err != nil {
			return filesharerProcsLoadedMsg{err: err}
		}

		procs := make([]remoteProcItem, 0, len(list))
		for _, entry := range list {
			alias := entry.GetFriend()
			fileName := entry.GetFileName()

			proc := entry
			if detailed, pErr := hlsFilesharerClient.GetRemoteFileProc(ctx, alias, fileName); pErr == nil && detailed != nil {
				proc = detailed
			}

			download := proc.GetDownload()
			fileSize := proc.GetFileSize()
			finished := fileSize > 0 && download >= fileSize

			procs = append(procs, remoteProcItem{
				alias:    alias,
				fileName: fileName,
				incIndex: proc.GetIncIndex(),
				download: download,
				fileSize: fileSize,
				finished: finished,
			})
		}

		return filesharerProcsLoadedMsg{procs: procs}
	}
}

type filesharerPollTickMsg struct{}

func scheduleFilesharerPoll() tea.Cmd {
	return tea.Tick(filesharerPollInterval, func(time.Time) tea.Msg {
		return filesharerPollTickMsg{}
	})
}

// cmdDelRemoteFileProc отменяет процесс скачивания через DelRemoteFileProc(ctx, alias, fileName)
func cmdDelRemoteFileProc(alias, fileName string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		err := hlsFilesharerClient.DelRemoteFileProc(ctx, alias, fileName)

		return filesharerProcDeletedMsg{
			alias:    alias,
			fileName: fileName,
			err:      err,
		}
	}
}
func cmdPingFriendsNotifier(friends []string) tea.Cmd {
	snapshot := make([]string, len(friends))
	copy(snapshot, friends)
	return func() tea.Msg {
		ctx := context.Background()
		online := make(map[string]bool, len(snapshot))
		for _, alias := range snapshot {
			err := hlsNotifierClient.SendNotification(
				ctx,
				alias,
				[]byte{1},
			)
			online[alias] = (err == nil)
		}
		return friendsPingResultMsg{online: online}
	}
}
func scheduleFriendsPing(friends []string) tea.Cmd {
	snapshot := make([]string, len(friends))
	copy(snapshot, friends)
	return tea.Tick(friendPingInterval, func(time.Time) tea.Msg {
		return cmdPingFriendsNotifier(snapshot)()
	})
}
func pingServicesCmd(services []hlServiceItem) tea.Cmd {
	snapshot := make([]hlServiceItem, len(services))
	copy(snapshot, services)
	return func() tea.Msg {
		ctx := context.Background()
		statuses := make(map[string]bool, len(snapshot))
		networkKey := ""
		for _, svc := range snapshot {
			if svc.name == "HLK" {
				sett, err := hlkClient.GetSettings(ctx)
				statuses[svc.name] = (err == nil)
				if sett != nil {
					networkKey = sett.GetNetworkKey()
				}
				continue
			}
			err := svc.client.GetIndex(ctx)
			statuses[svc.name] = (err == nil)
		}
		return servicesPingResultMsg{statuses: statuses, networkKey: networkKey}
	}
}
func scheduleServicesPing(services []hlServiceItem) tea.Cmd {
	snapshot := make([]hlServiceItem, len(services))
	copy(snapshot, services)
	return tea.Tick(servicePingInterval, func(time.Time) tea.Msg {
		return pingServicesCmd(snapshot)()
	})
}

var (
	urlRegex        = regexp.MustCompile("https?://[^[:space:]]+")
	ansiEscapeRegex = regexp.MustCompile("\x1b\\[[0-9;]*m|\x1b\\]8;;[^\x07]*\x07")
)

type model struct {
	// Язык интерфейса
	lang uiLang
	// Ключ сети и пул соединений
	networkKey      string
	servers         []string
	serverCursorIdx int
	serverViewport  viewport.Model
	serverInput     textinput.Model
	serverErr       string
	prevFocus       focusArea
	// Состояние локальных сервисов Hidden Lake
	hlServices       []hlServiceItem
	serviceCursorIdx int
	// Состояние подгрузки локальной истории и real-time подписки (HLS=publisher)
	friendHistoryLoaded map[string]bool
	listenGen           uint64
	listenCancel        context.CancelFunc
	// Подтверждение удаления
	delTarget   deleteTarget
	delIndex    int
	delName     string
	delReturnTo focusArea
	// Отправка файла и автодополнение путей
	fileInput         textinput.Model
	fileErr           string
	fileSuggestions   []string
	fileSuggestIdx    int
	fileSuggestScroll int
	// Процессы скачивания HLS=filesharer
	remoteProcs []remoteProcItem
	dlCursorIdx int
	dlViewport  viewport.Model
	// Друзья, ключи шифрования, статус онлайн и сообщения
	friends          []string
	friendKeys       map[string]string
	friendOnline     map[string]bool
	selectedIdx      int
	sidebarOffset    int
	histories        map[string][]chatMessage
	renderedLines    []string
	renderedMsgIdx   []int
	friendInput      textinput.Model
	friendKeyInput   textinput.Model
	addFriendStepIdx int
	addFriendErr     string
	// Просмотр ключа собеседника
	keyViewport viewport.Model
	keyCopied   bool
	// Отладка (только в памяти)
	debugLogs     []string
	debugViewport viewport.Model
	// Состояние UI
	focus         focusArea
	viewport      viewport.Model
	msgInput      textarea.Model
	width, height int
	// Стили
	sidebarStyle        lipgloss.Style
	chatBoxStyle        lipgloss.Style
	modalStyle          lipgloss.Style
	addFriendModalStyle lipgloss.Style
	debugModalStyle     lipgloss.Style
	confirmModalStyle   lipgloss.Style
	fileModalStyle      lipgloss.Style
	keyModalStyle       lipgloss.Style
	dlModalStyle        lipgloss.Style
	servicesModalStyle  lipgloss.Style
	selectedUserStyle   lipgloss.Style
	normalUserStyle     lipgloss.Style
	onlineDotStyle      lipgloss.Style
	offlineDotStyle     lipgloss.Style
	senderStyle         lipgloss.Style
	friendStyle         lipgloss.Style
	friendMsgNameStyle  lipgloss.Style
	timeStyle           lipgloss.Style
	serverBadgeStyle    lipgloss.Style
	offlineBadgeStyle   lipgloss.Style
	debugBadgeStyle     lipgloss.Style
	langBadgeStyle      lipgloss.Style
	keyBadgeStyle       lipgloss.Style
	fileBtnStyle        lipgloss.Style
	fileMsgStyle        lipgloss.Style
	addBtnStyle         lipgloss.Style
	linkStyle           lipgloss.Style
	errStyle            lipgloss.Style
}

var (
	colorPureWhite   = lipgloss.Color("#E8E6E1") // Выбеленный пергамент (активная рамка, курсор)
	colorLightGray   = lipgloss.Color("#CFCBC2") // Светлый известняк (имена друзей, заголовки)
	colorSilver      = lipgloss.Color("#A39E93") // Мягкий грифель (выбранные элементы, узел)
	colorWhiteSmoke  = lipgloss.Color("#F2F0EC") // Слоновая кость (ссылки, файлы)
	colorDarkBorder  = lipgloss.Color("#2E2D2B") // Тёмный графитово-грифельный (неактивная рамка)
	colorNeutralGray = lipgloss.Color("#7A766E") // Спокойный пепельный (обычный текст списка)
	colorCharcoal    = lipgloss.Color("#524F49") // Глубокий уголь (подсказки)
	colorMidGray     = lipgloss.Color("#9E9A90") // Приглушённый серый (логи и предупреждения)
)

func (m model) tr(ru, en string) string {
	if m.lang == langEN {
		return en
	}
	return ru
}
func (m model) statusLabel(st msgStatus) string {
	switch st {
	case statusDelivered:
		return "✓"
	case statusReceived:
		return "↙"
	default:
		return "↖"
	}
}
func (m model) presenceText(online bool) string {
	if online {
		return m.tr("● онлайн", "● online")
	}
	return m.tr("○ офлайн", "○ offline")
}
func (m *model) applyLanguageToInputs() {
	m.msgInput.Placeholder = m.tr(
		"Сообщение... (Alt+Enter — новая строка)",
		"Message... (Alt+Enter — new line)",
	)
	m.friendInput.Placeholder = m.tr("Например: Алиса", "e.g. Alice")
	m.friendInput.Prompt = m.tr("Имя: ", "Name: ")
	m.friendKeyInput.Prompt = m.tr("Ключ: ", "Key: ")
	m.fileInput.Placeholder = m.tr("./document.pdf или ~/photo.png", "./document.pdf or ~/photo.png")
	m.fileInput.Prompt = m.tr("Путь: ", "Path: ")
}
func (m *model) toggleLanguage() {
	if m.lang == langRU {
		m.lang = langEN
	} else {
		m.lang = langRU
	}
	m.applyLanguageToInputs()
	m.recalcLayout()
	m.addLog("UI", m.tr("Язык интерфейса переключен: Русский", "Interface language switched: English"))
}
func initialModel() model {
	linkStyle := lipgloss.NewStyle().
		Foreground(colorWhiteSmoke).
		Underline(true)
	friendMsgNameStyle := lipgloss.NewStyle().
		Foreground(colorLightGray).
		Bold(true)
	timeStyle := lipgloss.NewStyle().
		Foreground(colorCharcoal)
	servers := make([]string, 0)
	hlServices := []hlServiceItem{
		{name: "HLK", endpoint: gKernelAddr, client: hlkClient},
		{name: "HLS=filesharer", endpoint: gFilesharerAddr, client: hlsFilesharerClient},
		{name: "HLS=publisher", endpoint: gPublisherAddr, client: hlsPublisherClient},
		{name: "HLS=notifier", endpoint: gNotifierAddr, client: hlsNotifierClient},
	}
	friends := make([]string, 0)
	friendOnline := make(map[string]bool)
	friendKeys := make(map[string]string)
	histories := make(map[string][]chatMessage)
	ta := textarea.New()
	ta.Blur()
	ta.Prompt = "┃ "
	ta.ShowLineNumbers = false
	ta.CharLimit = 2000
	ta.SetHeight(1)
	ta.FocusedStyle.Prompt = lipgloss.NewStyle().Foreground(colorPureWhite)
	ta.BlurredStyle.Prompt = lipgloss.NewStyle().Foreground(colorCharcoal)
	ta.FocusedStyle.CursorLine = lipgloss.NewStyle()
	ta.BlurredStyle.CursorLine = lipgloss.NewStyle()
	ta.FocusedStyle.Placeholder = lipgloss.NewStyle().Foreground(colorCharcoal)
	ta.BlurredStyle.Placeholder = lipgloss.NewStyle().Foreground(colorCharcoal)
	ta.FocusedStyle.Text = lipgloss.NewStyle().Foreground(colorLightGray)
	ta.BlurredStyle.Text = lipgloss.NewStyle().Foreground(colorNeutralGray)
	ta.Cursor.Style = lipgloss.NewStyle().Foreground(colorPureWhite)
	ta.KeyMap.InsertNewline.SetEnabled(false)
	fi := textinput.New()
	fi.PromptStyle = lipgloss.NewStyle().Foreground(colorPureWhite)
	fi.Cursor.Style = lipgloss.NewStyle().Foreground(colorPureWhite)
	fi.CharLimit = 20
	fi.Width = 36
	fki := textinput.New()
	fki.PromptStyle = lipgloss.NewStyle().Foreground(colorPureWhite)
	fki.Cursor.Style = lipgloss.NewStyle().Foreground(colorPureWhite)
	fki.CharLimit = 0
	fki.Width = 34
	si := textinput.New()
	si.Placeholder = "proto://connection"
	si.Prompt = "+ "
	si.PromptStyle = lipgloss.NewStyle().Foreground(colorPureWhite)
	si.Cursor.Style = lipgloss.NewStyle().Foreground(colorPureWhite)
	si.CharLimit = 25
	si.Width = 28
	fli := textinput.New()
	fli.PromptStyle = lipgloss.NewStyle().Foreground(colorWhiteSmoke)
	fli.Cursor.Style = lipgloss.NewStyle().Foreground(colorPureWhite)
	fli.CharLimit = 260
	fli.Width = 42
	vp := viewport.New(50, 10)
	dvp := viewport.New(60, 14)
	kvp := viewport.New(64, 10)
	dlvp := viewport.New(60, 12)
	srvVp := viewport.New(40, 6)
	m := model{
		lang:                langRU,
		networkKey:          "",
		servers:             servers,
		serverCursorIdx:     0,
		serverViewport:      srvVp,
		serverInput:         si,
		hlServices:          hlServices,
		friendHistoryLoaded: make(map[string]bool),
		fileInput:           fli,
		remoteProcs:         make([]remoteProcItem, 0),
		dlViewport:          dlvp,
		friends:             friends,
		friendKeys:          friendKeys,
		friendOnline:        friendOnline,
		selectedIdx:         0,
		sidebarOffset:       0,
		histories:           histories,
		renderedLines:       make([]string, 0),
		renderedMsgIdx:      make([]int, 0),
		friendInput:         fi,
		friendKeyInput:      fki,
		keyViewport:         kvp,
		debugLogs:           make([]string, 0),
		debugViewport:       dvp,
		focus:               focusSidebar,
		msgInput:            ta,
		viewport:            vp,
		sidebarStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(0, 1),
		chatBoxStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(0, 1),
		modalStyle: lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(colorPureWhite).
			Padding(1, 2).
			Width(46),
		addFriendModalStyle: lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(colorPureWhite).
			Padding(1, 2).
			Width(54),
		debugModalStyle: lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(colorMidGray).
			Padding(1, 2),
		confirmModalStyle: lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(colorPureWhite).
			Padding(1, 2).
			Width(46),
		fileModalStyle: lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(colorWhiteSmoke).
			Padding(1, 2).
			Width(56),
		keyModalStyle: lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(colorPureWhite).
			Padding(1, 2),
		dlModalStyle: lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(colorPureWhite).
			Padding(1, 2),
		servicesModalStyle: lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(colorPureWhite).
			Padding(1, 2),
		selectedUserStyle: lipgloss.NewStyle().
			Foreground(colorPureWhite).
			Bold(true),
		normalUserStyle: lipgloss.NewStyle().
			Foreground(colorNeutralGray),
		onlineDotStyle: lipgloss.NewStyle().
			Foreground(colorPureWhite).
			Bold(true),
		offlineDotStyle: lipgloss.NewStyle().
			Foreground(colorCharcoal),
		senderStyle: lipgloss.NewStyle().
			Foreground(colorPureWhite).
			Bold(true),
		friendStyle: lipgloss.NewStyle().
			Foreground(colorLightGray).
			Bold(true),
		friendMsgNameStyle: friendMsgNameStyle,
		timeStyle:          timeStyle,
		serverBadgeStyle: lipgloss.NewStyle().
			Foreground(colorSilver),
		offlineBadgeStyle: lipgloss.NewStyle().
			Foreground(colorNeutralGray),
		debugBadgeStyle: lipgloss.NewStyle().
			Foreground(colorMidGray),
		langBadgeStyle: lipgloss.NewStyle().
			Foreground(colorPureWhite).
			Bold(true),
		keyBadgeStyle: lipgloss.NewStyle().
			Foreground(colorNeutralGray),
		fileBtnStyle: lipgloss.NewStyle().
			Foreground(colorWhiteSmoke).
			Bold(true),
		fileMsgStyle: lipgloss.NewStyle().
			Foreground(colorWhiteSmoke).
			Bold(true),
		addBtnStyle: lipgloss.NewStyle().
			Foreground(colorSilver).
			Bold(true),
		linkStyle: linkStyle,
		errStyle: lipgloss.NewStyle().
			Foreground(colorPureWhite).
			Bold(true),
	}
	m.applyLanguageToInputs()
	m.addLog("INFO", m.tr("Приложение запущено", "Application launched"))
	m.updateViewportContent()
	return m
}
func (m *model) startRealtimeListen(alias string) tea.Cmd {
	if m.listenCancel != nil {
		m.listenCancel()
		m.listenCancel = nil
	}
	m.listenGen++
	ctx, cancel := context.WithCancel(context.Background())
	m.listenCancel = cancel
	return cmdListenMessage(ctx, m.listenGen, alias)
}

func (m *model) selectFriend(idx int) tea.Cmd {
	if idx < 0 || idx >= len(m.friends) {
		return nil
	}
	m.selectedIdx = idx
	m.ensureFriendVisible()
	m.updateViewportContent()

	alias := m.friends[idx]
	m.addLog("UI", m.tr("Выбран чат: %s", "Selected chat: %s"), alias)

	if !m.friendHistoryLoaded[alias] {
		if m.listenCancel != nil {
			m.listenCancel()
			m.listenCancel = nil
		}
		m.listenGen++
		return cmdLoadFriendHistory(alias)
	}

	return m.startRealtimeListen(alias)
}

func (m *model) scheduleRealtimeListen(alias string, delay time.Duration) tea.Cmd {
	if m.listenCancel != nil {
		m.listenCancel()
		m.listenCancel = nil
	}
	m.listenGen++
	gen := m.listenGen
	ctx, cancel := context.WithCancel(context.Background())
	m.listenCancel = cancel

	return tea.Tick(delay, func(time.Time) tea.Msg {
		if ctx.Err() != nil {
			return publisherRealtimeMsg{gen: gen, err: ctx.Err()}
		}
		return cmdListenMessage(ctx, gen, alias)()
	})
}

type publisherHistoryLoadedMsg struct {
	alias string
	items []publisherIncomingItem
	err   error
}

type publisherRealtimeMsg struct {
	gen  uint64
	item publisherIncomingItem
	err  error
	pass bool
}

// cmdLoadFriendHistory вычитывает последние 256 сообщений из локальной БД HLS=publisher (аналогично loadMessages)
func cmdLoadFriendHistory(alias string) tea.Cmd {
	const loadLimit = 256

	hlsPublisherClientLocal := hls_publisher_client.NewClient(
		gPublisherAddr,
		&http.Client{Timeout: build.GetSettings().GetHttpCallbackTimeout()},
		hls_publisher_client.WithPublic(false),
		hls_publisher_client.WithRemoteType(dto.CRemoteDisabled),
	)

	return func() tea.Msg {
		ctx := context.Background()
		count, err := hlsPublisherClientLocal.GetBoxSize(ctx, alias)
		if err != nil {
			return publisherHistoryLoadedMsg{alias: alias, err: err}
		}

		index := uint64(0)
		if count >= loadLimit {
			index = count - loadLimit
		}

		var items []publisherIncomingItem
		for ; index < count; index++ {
			msg, err := hlsPublisherClientLocal.LoadMessageFromBoxByEnum(ctx, alias, index)
			if err != nil {
				break
			}

			isOwn := true
			sender := alias
			if msg.GetHead().GetState() == dto.CIncomingState {
				isOwn = false
			}

			t1, _ := time.Parse(time.DateTime, msg.GetBody().GetTimestamp())
			ts := t1.Format("15:04")

			items = append(items, publisherIncomingItem{
				isOwn:     isOwn,
				sender:    sender,
				text:      string(msg.GetBody().GetData()),
				timestamp: ts,
			})
		}

		return publisherHistoryLoadedMsg{
			alias: alias,
			items: items,
		}
	}
}

// cmdListenMessage подписывается на новые сообщения выбранного собеседника в real-time
func cmdListenMessage(ctx context.Context, gen uint64, alias string) tea.Cmd {
	return func() tea.Msg {
		sender, _, msg, err := hlsPublisherClient.ListenMessage(ctx, "hlc-tui")
		if err != nil {
			return publisherRealtimeMsg{gen: gen, err: err}
		}
		if sender != alias {
			return publisherRealtimeMsg{gen: gen, pass: true}
		}

		t1, _ := time.Parse(time.DateTime, msg.GetBody().GetTimestamp())
		ts := t1.Format("15:04")

		return publisherRealtimeMsg{
			gen: gen,
			item: publisherIncomingItem{
				isOwn:     false,
				sender:    alias,
				text:      string(msg.GetBody().GetData()),
				timestamp: ts,
			},
		}
	}
}

func (m model) normalizeKey(raw string) string {
	replacer := strings.NewReplacer(" ", "", "\n", "", "\r", "", "\t", "")
	return replacer.Replace(strings.TrimSpace(raw))
}

func (m model) validateFriendKey(key string) error {
	if key == "" {
		return fmt.Errorf("%s", m.tr("Ключ обязателен", "Key is required"))
	}
	return nil
}

func (m model) serversPoolSummary() string {
	if len(m.servers) == 0 {
		return m.tr("0 соединений", "0 connections")
	}
	return fmt.Sprintf(m.tr("соединений: %d", "connections: %d"), len(m.servers))
}

func (m model) networkHeaderPlain() string {
	nk := strings.TrimSpace(m.networkKey)
	if nk == "" {
		nk = "<nil>"
	}
	bullet := "● "
	if len(m.servers) == 0 {
		bullet = "○ "
	}
	return bullet + nk + " [Ctrl+N]"
}

func (m model) servicesHeaderPlain() string {
	connectedCount := 0
	for _, s := range m.hlServices {
		if s.connected {
			connectedCount++
		}
	}
	return fmt.Sprintf("[HL %d/%d]", connectedCount, len(m.hlServices))
}

func (m model) hasActiveDownloads() bool {
	for _, p := range m.remoteProcs {
		if !p.finished && p.errString == "" {
			return true
		}
	}
	return false
}

func (m model) downloadsHeaderPlain() string {
	active := 0
	for _, p := range m.remoteProcs {
		if !p.finished && p.errString == "" {
			active++
		}
	}
	if active > 0 {
		return fmt.Sprintf("[↓ %d]", active)
	}
	return "[↓]"
}

func (m model) chatHeaderPlain() string {
	if len(m.friends) == 0 {
		return m.tr("Нет выбранного чата", "No chat selected")
	}
	currentFriend := m.friends[m.selectedIdx]
	status := m.presenceText(m.friendOnline[currentFriend])
	return fmt.Sprintf("%s%s [%s]", m.tr("Чат с: ", "Chat with: "), currentFriend, status)
}

func (m model) buildChatHeader() string {
	w := m.viewport.Width
	if w < 1 {
		w = 1
	}

	langPlain := m.tr("[RU]", "[EN]")

	var nkPlain, hlPlain, dlPlain, dbgPlain string
	nkFull := m.networkHeaderPlain() + " "
	hlFull := m.servicesHeaderPlain() + " "
	dlFull := m.downloadsHeaderPlain() + " "
	dbgFull := "[Ctrl+D] "

	if lipgloss.Width(nkFull+hlFull+dlFull+dbgFull+langPlain)+10 <= w {
		nkPlain = nkFull
		hlPlain = hlFull
		dlPlain = dlFull
		dbgPlain = dbgFull
	} else {
		nkCompact := "● [Ctrl+N] "
		if len(m.servers) == 0 {
			nkCompact = "○ [Ctrl+N] "
		}
		if lipgloss.Width(nkCompact+hlFull+dlFull+dbgFull+langPlain)+4 <= w {
			nkPlain = nkCompact
			hlPlain = hlFull
			dlPlain = dlFull
			dbgPlain = dbgFull
		} else {
			nkMini := "●[N] "
			if len(m.servers) == 0 {
				nkMini = "○[N] "
			}
			active := 0
			for _, p := range m.remoteProcs {
				if !p.finished && p.errString == "" {
					active++
				}
			}
			dlMini := "[↓] "
			if active > 0 {
				dlMini = fmt.Sprintf("[↓%d] ", active)
			}

			nkPlain = nkMini
			hlPlain = "[HL] "
			dlPlain = dlMini
			dbgPlain = "[D] "
		}
	}

	nkStyle := m.serverBadgeStyle
	if len(m.servers) == 0 {
		nkStyle = m.offlineBadgeStyle
	}
	dlStyle := m.debugBadgeStyle
	if m.hasActiveDownloads() {
		dlStyle = m.selectedUserStyle
	}

	rightHeader := nkStyle.Render(nkPlain) +
		m.serverBadgeStyle.Render(hlPlain) +
		dlStyle.Render(dlPlain) +
		m.debugBadgeStyle.Render(dbgPlain) +
		m.langBadgeStyle.Render(langPlain)

	rightWidth := lipgloss.Width(rightHeader)
	maxLeftWidth := w - rightWidth - 1

	var leftHeader string
	leftWidth := 0
	if maxLeftWidth > 2 {
		rawLeft := m.chatHeaderPlain()
		truncated := truncateText(rawLeft, maxLeftWidth)
		leftHeader = m.friendStyle.Render(truncated)
		leftWidth = lipgloss.Width(leftHeader)
	}

	gap := w - leftWidth - rightWidth
	if gap < 0 {
		gap = 0
	}

	return leftHeader + strings.Repeat(" ", gap) + rightHeader
}

func plainColsRange(plainLine, substr string) (int, int, bool) {
	idx := strings.Index(plainLine, substr)
	if idx == -1 {
		return 0, 0, false
	}
	start := lipgloss.Width(plainLine[:idx])
	end := start + lipgloss.Width(substr)
	return start, end, true
}

func (m model) isFileButtonClick(x, y int) bool {
	lines := strings.Split(m.View(), "\n")
	if y < 0 || y >= len(lines) {
		return false
	}
	plainLine := stripANSI(lines[y])
	btnText := m.tr("[Файл]", "[File]")
	s, e, ok := plainColsRange(plainLine, btnText)
	return ok && x >= s && x < e
}

func (m *model) handleHeaderClick(x int) tea.Cmd {
	lines := strings.Split(m.View(), "\n")
	if len(lines) < 2 {
		return nil
	}
	plainLine := stripANSI(lines[1])

	// 1. Язык: [RU] или [EN]
	if s, e, ok := plainColsRange(plainLine, m.tr("[RU]", "[EN]")); ok && x >= s && x < e {
		m.toggleLanguage()
		return nil
	}

	// 2. Журнал: [Ctrl+D] или [D]
	for _, token := range []string{"[Ctrl+D]", "[D]"} {
		if s, e, ok := plainColsRange(plainLine, token); ok && x >= s && x < e {
			m.openDebugModal()
			return nil
		}
	}

	// 3. Загрузки: [↓ ...] или [↓]
	if idx := strings.Index(plainLine, "[↓"); idx != -1 {
		if endIdx := strings.Index(plainLine[idx:], "]"); endIdx != -1 {
			token := plainLine[idx : idx+endIdx+1]
			if s, e, ok := plainColsRange(plainLine, token); ok && x >= s && x < e {
				return m.openDownloadsModal()
			}
		}
	}

	// 4. Сервисы Hidden Lake: [HL ...] или [HL]
	if idx := strings.Index(plainLine, "[HL"); idx != -1 {
		if endIdx := strings.Index(plainLine[idx:], "]"); endIdx != -1 {
			token := plainLine[idx : idx+endIdx+1]
			if s, e, ok := plainColsRange(plainLine, token); ok && x >= s && x < e {
				m.openServicesModal()
				return nil
			}
		}
	}

	// 5. Сеть / соединения: [Ctrl+N] или [N]
	for _, token := range []string{"[Ctrl+N]", "[N]"} {
		if s, e, ok := plainColsRange(plainLine, token); ok && x >= s && x < e {
			return m.openServerManager()
		}
	}

	// 6. Заголовок чата (ключ собеседника)
	if len(m.friends) > 0 {
		chatPrefix := m.tr("Чат с:", "Chat with:")
		if idx := strings.Index(plainLine, chatPrefix); idx != -1 {
			start := lipgloss.Width(plainLine[:idx])
			end := lipgloss.Width(plainLine) - 2
			for _, sep := range []string{"● ", "○ ", "●[N]", "○[N]"} {
				if sIdx := strings.Index(plainLine[idx:], sep); sIdx != -1 {
					end = lipgloss.Width(plainLine[:idx+sIdx])
					break
				}
			}
			if x >= start && x < end {
				m.openFriendKeyModal()
			}
		}
	}
	return nil
}

func (m *model) addLog(level, format string, args ...any) {
	ts := time.Now().Format("15:04:05.000")
	msg := fmt.Sprintf(format, args...)

	var levelStyled string
	switch level {
	case "WARN":
		levelStyled = lipgloss.NewStyle().Foreground(colorLightGray).Bold(true).Render("WARN")
	case "ERR":
		levelStyled = lipgloss.NewStyle().Foreground(colorPureWhite).Bold(true).Underline(true).Render("ERR ")
	case "NET":
		levelStyled = lipgloss.NewStyle().Foreground(colorPureWhite).Bold(true).Render("NET ")
	case "UI":
		levelStyled = lipgloss.NewStyle().Foreground(colorWhiteSmoke).Render("UI  ")
	default:
		levelStyled = lipgloss.NewStyle().Foreground(colorSilver).Render("INFO")
	}
	tsStyled := lipgloss.NewStyle().Foreground(colorCharcoal).Render(ts)
	line := fmt.Sprintf("%s %s %s", tsStyled, levelStyled, msg)
	m.debugLogs = append(m.debugLogs, line)
	if len(m.debugLogs) > maxLogLines {
		m.debugLogs = m.debugLogs[len(m.debugLogs)-maxLogLines:]
	}
	m.debugViewport.SetContent(strings.Join(m.debugLogs, "\n"))
	m.debugViewport.GotoBottom()
}
func (m model) debugModalSize() (int, int) {
	w := m.width - 10
	if w < 44 {
		w = 44
	}
	if w > 96 {
		w = 96
	}
	h := m.height - 6
	if h < 10 {
		h = 10
	}
	if h > 26 {
		h = 26
	}
	return w, h
}
func (m model) serverModalSize() (int, int) {
	w := 46
	if m.width > 0 && w > m.width-4 {
		w = m.width - 4
	}
	if w < 36 {
		w = 36
	}
	h := m.height - 4
	if h < 11 {
		h = 11
	}
	if h > 22 {
		h = 22
	}
	return w, h
}
func (m *model) syncServerViewport() {
	sw, sh := m.serverModalSize()
	innerW := sw - 6
	if innerW < 20 {
		innerW = 20
	}
	overhead := 9
	if m.focus == focusAddServer {
		overhead = 8
	}
	if m.serverErr != "" {
		overhead++
	}
	maxListH := sh - overhead
	if maxListH < 2 {
		maxListH = 2
	}
	listH := len(m.servers)
	if listH < 1 {
		listH = 1
	}
	if listH > maxListH {
		listH = maxListH
	}
	m.serverViewport.Width = innerW
	m.serverViewport.Height = listH
	if len(m.servers) == 0 {
		m.serverViewport.SetContent(lipgloss.NewStyle().Foreground(colorCharcoal).Render(
			m.tr("  (список соединений пуст)", "  (connections list is empty)"),
		))
		return
	}
	var lines []string
	for i, srv := range m.servers {
		prefix := "  "
		if i == m.serverCursorIdx {
			prefix = "▸ "
		}
		line := truncateText(prefix+srv, innerW)
		if i == m.serverCursorIdx {
			lines = append(lines, m.selectedUserStyle.Render(line))
		} else {
			lines = append(lines, m.normalUserStyle.Render(line))
		}
	}
	m.serverViewport.SetContent(strings.Join(lines, "\n"))
}
func (m *model) ensureServerVisible() {
	if len(m.servers) == 0 {
		m.serverViewport.GotoTop()
		return
	}
	if m.serverCursorIdx < m.serverViewport.YOffset {
		m.serverViewport.SetYOffset(m.serverCursorIdx)
	} else if m.serverCursorIdx >= m.serverViewport.YOffset+m.serverViewport.Height {
		m.serverViewport.SetYOffset(m.serverCursorIdx - m.serverViewport.Height + 1)
	}
}
func (m model) dlModalSize() (int, int) {
	w := m.width - 8
	if w < 52 {
		w = 52
	}
	if w > 88 {
		w = 88
	}
	h := m.height - 4
	if h < 10 {
		h = 10
	}
	if h > 26 {
		h = 26
	}
	return w, h
}
func (m *model) syncDownloadsViewport() {
	dw, dh := m.dlModalSize()
	innerW := dw - 6
	if innerW < 24 {
		innerW = 24
	}
	innerH := dh - 7
	if innerH < 3 {
		innerH = 3
	}
	m.dlViewport.Width = innerW
	m.dlViewport.Height = innerH
	if len(m.remoteProcs) == 0 {
		m.dlViewport.SetContent(lipgloss.NewStyle().Foreground(colorCharcoal).Render(
			m.tr(
				"  Активных процессов скачивания (HLS=filesharer) нет.\n  Кликните по файлу в чате, чтобы начать загрузку.",
				"  No active download processes (HLS=filesharer).\n  Click a file message in chat to start downloading.",
			),
		))
		return
	}
	var b strings.Builder
	for i, p := range m.remoteProcs {
		prefix := "  "
		if i == m.dlCursorIdx {
			prefix = "▸ "
		}
		total := int(p.fileSize)
		done := int(p.download)
		if done > total && total > 0 {
			done = total
		}
		pct := 0
		if total > 0 {
			pct = (done * 100) / total
		}
		var stateStr string
		switch {
		case p.errString != "":
			stateStr = fmt.Sprintf(m.tr("ошибка: %s", "error: %s"), p.errString)
		case p.finished:
			stateStr = m.tr("завершено", "finished")
		default:
			stateStr = fmt.Sprintf(m.tr("чанк #%d", "chunk #%d"), p.incIndex)
		}
		headerLine := truncateText(
			fmt.Sprintf("%s%s (%s) — %s", prefix, p.fileName, p.alias, stateStr),
			innerW,
		)
		barLine := truncateText(
			fmt.Sprintf(
				"    %s %3d%% (%s / %s)",
				renderProgressBar(done, total, 24),
				pct,
				m.formatFileSize(int64(p.download)),
				m.formatFileSize(int64(p.fileSize)),
			),
			innerW,
		)
		if i == m.dlCursorIdx {
			b.WriteString(m.selectedUserStyle.Render(headerLine) + "\n")
			b.WriteString(lipgloss.NewStyle().Foreground(colorLightGray).Render(barLine))
		} else {
			b.WriteString(m.normalUserStyle.Render(headerLine) + "\n")
			b.WriteString(lipgloss.NewStyle().Foreground(colorCharcoal).Render(barLine))
		}
		if i < len(m.remoteProcs)-1 {
			b.WriteString("\n\n")
		}
	}
	m.dlViewport.SetContent(b.String())
}
func (m *model) ensureDownloadVisible() {
	if len(m.remoteProcs) == 0 {
		m.dlViewport.GotoTop()
		return
	}
	itemTop := m.dlCursorIdx * 3
	itemBottom := itemTop + 1
	if itemTop < m.dlViewport.YOffset {
		m.dlViewport.SetYOffset(itemTop)
	} else if itemBottom >= m.dlViewport.YOffset+m.dlViewport.Height {
		m.dlViewport.SetYOffset(itemBottom - m.dlViewport.Height + 1)
	}
}
func (m model) keyModalSize() (int, int) {
	w := m.width - 10
	if w < 46 {
		w = 46
	}
	if w > 84 {
		w = 84
	}
	h := m.height - 4
	if h < 10 {
		h = 10
	}
	if h > 24 {
		h = 24
	}
	return w, h
}
func (m *model) syncKeyViewport() {
	if len(m.friends) == 0 {
		return
	}
	kw, kh := m.keyModalSize()
	innerW := kw - 6
	if innerW < 20 {
		innerW = 20
	}
	innerH := kh - 8
	if innerH < 2 {
		innerH = 2
	}
	key := m.friendKeys[m.friends[m.selectedIdx]]
	wrapped := wrapLongString(key, innerW)
	linesCount := strings.Count(wrapped, "\n") + 1
	if linesCount < innerH {
		innerH = linesCount
	}
	m.keyViewport.Width = innerW
	m.keyViewport.Height = innerH
	m.keyViewport.SetContent(lipgloss.NewStyle().Foreground(colorLightGray).Render(wrapped))
}
func (m *model) syncInputHeight() {
	if m.height == 0 {
		return
	}
	lines := strings.Count(m.msgInput.Value(), "\n") + 1
	if lines < 1 {
		lines = 1
	}
	if lines > maxInputHeight {
		lines = maxInputHeight
	}
	if m.msgInput.Height() != lines {
		m.msgInput.SetHeight(lines)
	}
	vpHeight := m.height - 5 - lines
	if vpHeight < 3 {
		vpHeight = 3
	}
	if m.viewport.Height != vpHeight {
		m.viewport.Height = vpHeight
		m.viewport.GotoBottom()
	}
}
func (m *model) recalcLayout() {
	if m.width == 0 || m.height == 0 {
		return
	}
	chatWidth := m.width - sidebarWidth - 6
	if chatWidth < 14 {
		chatWidth = 14
	}
	innerWidth := chatWidth - 4
	if innerWidth < 10 {
		innerWidth = 10
	}
	m.viewport.Width = innerWidth
	fileBtnWidth := lipgloss.Width(m.tr("[Файл]", "[File]"))
	taWidth := innerWidth - fileBtnWidth - 2
	if taWidth < 8 {
		taWidth = 8
	}
	m.msgInput.SetWidth(taWidth)
	m.syncInputHeight()
	dw, dh := m.debugModalSize()
	m.debugViewport.Width = dw - 6
	m.debugViewport.Height = dh - 7
	m.debugViewport.GotoBottom()
	if m.focus == focusFriendKey {
		m.syncKeyViewport()
	}
	if m.focus == focusDownloads {
		m.syncDownloadsViewport()
		m.ensureDownloadVisible()
	}
	if m.focus == focusServers || m.focus == focusAddServer {
		m.syncServerViewport()
		m.ensureServerVisible()
	}
	if m.focus == focusSendFile {
		m.ensureFileSuggestionVisible()
	}
	m.clampSidebarOffset()
	m.updateViewportContent()
}
func shortKeyFingerprint(key string) string {
	k := strings.TrimSpace(key)
	if len(k) <= 17 {
		return k
	}
	return k[:11] + "…" + k[len(k)-5:]
}
func truncateText(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= maxWidth {
		return s
	}
	if maxWidth == 1 {
		return "…"
	}
	var b strings.Builder
	w := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if w+rw > maxWidth-1 {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	b.WriteRune('…')
	return b.String()
}
func wrapLongString(s string, width int) string {
	if width <= 0 || s == "" {
		return s
	}
	var b strings.Builder
	col := 0
	for _, r := range s {
		if r == '\n' {
			b.WriteRune('\n')
			col = 0
			continue
		}
		rw := lipgloss.Width(string(r))
		if col+rw > width {
			b.WriteRune('\n')
			col = 0
		}
		b.WriteRune(r)
		col += rw
	}
	return b.String()
}
func copyToClipboard(text string) error {
	encoded := base64.StdEncoding.EncodeToString([]byte(text))
	_, _ = fmt.Fprintf(os.Stdout, "\x1b]52;c;%s\x07", encoded)
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("clip")
	case "darwin":
		cmd = exec.Command("pbcopy")
	default:
		if _, err := exec.LookPath("wl-copy"); err == nil {
			cmd = exec.Command("wl-copy")
		} else if _, err := exec.LookPath("xclip"); err == nil {
			cmd = exec.Command("xclip", "-selection", "clipboard")
		} else if _, err := exec.LookPath("xsel"); err == nil {
			cmd = exec.Command("xsel", "--clipboard", "--input")
		}
	}
	if cmd != nil {
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	}
	return nil
}
func (m model) formatFileSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d %s", bytes, m.tr("Б", "B"))
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	var suffixes []string
	if m.lang == langEN {
		suffixes = []string{"KB", "MB", "GB", "TB"}
	} else {
		suffixes = []string{"КБ", "МБ", "ГБ", "ТБ"}
	}
	if exp >= len(suffixes) {
		exp = len(suffixes) - 1
	}
	return fmt.Sprintf("%.1f %s", float64(bytes)/float64(div), suffixes[exp])
}
func (m model) resolveAndCheckFile(rawPath string) (string, os.FileInfo, error) {
	cleaned := strings.TrimSpace(rawPath)
	quotes := string([]rune{34, 39})
	cleaned = strings.Trim(cleaned, quotes)
	if cleaned == "" {
		return "", nil, fmt.Errorf("%s", m.tr("путь не может быть пустым", "path cannot be empty"))
	}
	winPrefix := "~" + string(rune(92))
	if cleaned == "~" || strings.HasPrefix(cleaned, "~/") || strings.HasPrefix(cleaned, winPrefix) {
		home, err := os.UserHomeDir()
		if err == nil {
			cleaned = filepath.Join(home, cleaned[1:])
		}
	}
	absPath, err := filepath.Abs(cleaned)
	if err != nil {
		absPath = cleaned
	}
	info, err := os.Stat(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil, fmt.Errorf("%s", m.tr("файл не найден", "file not found"))
		}
		return "", nil, fmt.Errorf("%s", m.tr("нет доступа к файлу", "cannot access file"))
	}
	if info.IsDir() {
		return "", nil, fmt.Errorf("%s", m.tr("указана папка, а не файл", "path is a directory, not a file"))
	}
	return absPath, info, nil
}
func (m model) maxFileSuggestionsVisible() int {
	if m.height == 0 {
		return maxVisibleFileSuggestions
	}
	avail := m.height - 11
	if avail < 1 {
		return 1
	}
	if avail > maxVisibleFileSuggestions {
		return maxVisibleFileSuggestions
	}
	return avail
}
func (m *model) updateFileSuggestions() {
	raw := strings.TrimSpace(m.fileInput.Value())
	quotes := string([]rune{34, 39})
	raw = strings.Trim(raw, quotes)
	m.fileSuggestions = nil
	m.fileSuggestIdx = 0
	m.fileSuggestScroll = 0
	expanded := raw
	hasTilde := false
	winPrefix := "~" + string(rune(92))
	if expanded == "~" || strings.HasPrefix(expanded, "~/") || strings.HasPrefix(expanded, winPrefix) {
		if home, err := os.UserHomeDir(); err == nil {
			hasTilde = true
			expanded = filepath.Join(home, expanded[1:])
		}
	}
	var searchDir, prefix, displayDir string
	if raw == "" {
		searchDir = "."
		prefix = ""
		displayDir = ""
	} else if strings.HasSuffix(raw, "/") || strings.HasSuffix(raw, string(os.PathSeparator)) {
		searchDir = expanded
		prefix = ""
		displayDir = raw
	} else {
		searchDir = filepath.Dir(expanded)
		prefix = strings.ToLower(filepath.Base(expanded))
		dirPart := filepath.Dir(raw)
		if dirPart == "." && !strings.HasPrefix(raw, "./") && !strings.HasPrefix(raw, "."+string(os.PathSeparator)) {
			displayDir = ""
		} else if dirPart == "/" || dirPart == string(os.PathSeparator) {
			displayDir = dirPart
		} else {
			displayDir = dirPart + "/"
		}
	}
	entries, err := os.ReadDir(searchDir)
	if err != nil {
		return
	}
	var dirs, files []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") && !strings.HasPrefix(prefix, ".") {
			continue
		}
		if prefix != "" && !strings.HasPrefix(strings.ToLower(name), prefix) {
			continue
		}
		candidate := displayDir + name
		if hasTilde && !strings.HasPrefix(candidate, "~") {
			if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(candidate, home) {
				candidate = "~" + strings.TrimPrefix(candidate, home)
			}
		}
		if entry.IsDir() {
			dirs = append(dirs, candidate+"/")
		} else {
			files = append(files, candidate)
		}
	}
	m.fileSuggestions = append(dirs, files...)
}
func (m *model) applySelectedFileSuggestion() bool {
	if len(m.fileSuggestions) == 0 || m.fileSuggestIdx < 0 || m.fileSuggestIdx >= len(m.fileSuggestions) {
		return false
	}
	chosen := m.fileSuggestions[m.fileSuggestIdx]
	m.fileInput.SetValue(chosen)
	m.fileInput.CursorEnd()
	m.fileErr = ""
	m.updateFileSuggestions()
	return true
}
func (m *model) ensureFileSuggestionVisible() {
	if len(m.fileSuggestions) == 0 {
		m.fileSuggestScroll = 0
		return
	}
	maxVis := m.maxFileSuggestionsVisible()
	if m.fileSuggestIdx < m.fileSuggestScroll {
		m.fileSuggestScroll = m.fileSuggestIdx
	} else if m.fileSuggestIdx >= m.fileSuggestScroll+maxVis {
		m.fileSuggestScroll = m.fileSuggestIdx - maxVis + 1
	}
}
func formatMessage(sender, text, timestamp, statusText string, senderSt, linkSt, timeSt lipgloss.Style) string {
	styledText := urlRegex.ReplaceAllStringFunc(text, func(rawURL string) string {
		cleanURL := strings.TrimRight(rawURL, ".,!?;:")
		suffix := rawURL[len(cleanURL):]
		rendered := linkSt.Render(cleanURL)
		osc8 := fmt.Sprintf("\x1b]8;;%s\x07%s\x1b]8;;\x07", cleanURL, rendered)
		return osc8 + suffix
	})
	meta := fmt.Sprintf("[%s %s] ", timestamp, statusText)
	prefix := timeSt.Render(meta) + senderSt.Render(sender+": ")
	lines := strings.Split(styledText, "\n")
	if len(lines) == 1 {
		return prefix + lines[0]
	}
	var b strings.Builder
	b.WriteString(prefix + "|")
	for _, line := range lines {
		b.WriteString("\n" + line)
	}
	return b.String()
}
func (m model) renderChatMessage(msg chatMessage) string {
	sender := msg.sender
	senderSt := m.friendMsgNameStyle
	if msg.isOwn {
		sender = m.tr("Вы", "You")
		senderSt = m.senderStyle
	}
	stLabel := m.statusLabel(msg.status)
	if msg.isFile {
		label := m.tr("Файл", "File")
		meta := fmt.Sprintf("[%s %s] ", msg.timestamp, stLabel)
		viewName := strings.TrimSuffix(msg.fileName, filepath.Ext(msg.fileName))
		if viewName == "" {
			viewName = msg.fileName
		}
		hint := m.tr(" (клик — скачать)", " (click to download)")
		details := viewName
		if msg.fileSize != "" {
			details = fmt.Sprintf("%s | %s", viewName, msg.fileSize)
		}
		attachment := m.fileMsgStyle.Render(fmt.Sprintf("[%s: %s%s]", label, details, hint))
		return m.timeStyle.Render(meta) + senderSt.Render(sender+": ") + attachment
	}
	return formatMessage(sender, msg.text, msg.timestamp, stLabel, senderSt, m.linkStyle, m.timeStyle)
}
func stripANSI(s string) string {
	return ansiEscapeRegex.ReplaceAllString(s, "")
}
func getURLAtPosition(renderedLine string, clickX int) string {
	plainLine := stripANSI(renderedLine)
	matches := urlRegex.FindAllStringIndex(plainLine, -1)
	for _, loc := range matches {
		rawURL := plainLine[loc[0]:loc[1]]
		cleanURL := strings.TrimRight(rawURL, ".,!?;:")
		startCol := lipgloss.Width(plainLine[:loc[0]])
		endCol := startCol + lipgloss.Width(cleanURL)
		if clickX >= startCol && clickX < endCol {
			return cleanURL
		}
	}
	return ""
}
func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
func (m model) maxVisibleFriends() int {
	if m.height == 0 {
		return 10
	}
	if m.height >= 18 {
		avail := m.height - 16
		if avail < 1 {
			return 1
		}
		return avail
	}
	avail := m.height - 9
	if avail < 1 {
		return 1
	}
	return avail
}
func (m *model) ensureFriendVisible() {
	maxVis := m.maxVisibleFriends()
	if m.selectedIdx < m.sidebarOffset {
		m.sidebarOffset = m.selectedIdx
	} else if m.selectedIdx >= m.sidebarOffset+maxVis {
		m.sidebarOffset = m.selectedIdx - maxVis + 1
	}
	m.clampSidebarOffset()
}
func (m *model) clampSidebarOffset() {
	maxVis := m.maxVisibleFriends()
	maxOffset := len(m.friends) - maxVis
	if maxOffset < 0 {
		maxOffset = 0
	}
	if m.sidebarOffset > maxOffset {
		m.sidebarOffset = maxOffset
	}
	if m.sidebarOffset < 0 {
		m.sidebarOffset = 0
	}
}
func (m *model) updateViewportContent() {
	w := m.viewport.Width
	if w < 1 {
		w = 1
	}
	wrapStyle := lipgloss.NewStyle().Width(w)
	if len(m.friends) == 0 {
		m.renderedLines = nil
		m.renderedMsgIdx = nil
		m.viewport.SetContent(wrapStyle.Foreground(colorCharcoal).Render(
			m.tr(
				"Список друзей пуст.\nНажмите [+ Добавить друга] или [A / +] в левой панели.",
				"Friends list is empty.\nClick [+ Add friend] or press [A / +] in the left sidebar.",
			),
		))
		return
	}
	currentFriend := m.friends[m.selectedIdx]
	msgs := m.histories[currentFriend]
	if len(msgs) == 0 {
		m.renderedLines = nil
		m.renderedMsgIdx = nil
		fp := shortKeyFingerprint(m.friendKeys[currentFriend])
		m.viewport.SetContent(wrapStyle.Foreground(colorCharcoal).Render(
			fmt.Sprintf(
				m.tr(
					"Защищённый канал с %s установлен (%s).\nНапишите первое сообщение...",
					"Encrypted channel with %s established (%s).\nSend your first message...",
				),
				currentFriend,
				fp,
			),
		))
	} else {
		allLines := make([]string, 0, len(msgs))
		msgIndices := make([]int, 0, len(msgs))
		for idx, msg := range msgs {
			rendered := m.renderChatMessage(msg)
			wrapped := wrapStyle.Render(rendered)
			splitLines := strings.Split(wrapped, "\n")
			allLines = append(allLines, splitLines...)
			for range splitLines {
				msgIndices = append(msgIndices, idx)
			}
		}
		m.renderedLines = allLines
		m.renderedMsgIdx = msgIndices
		m.viewport.SetContent(strings.Join(allLines, "\n"))
	}
	m.viewport.GotoBottom()
}
func (m *model) isModalFocus() bool {
	return m.focus == focusServers ||
		m.focus == focusAddServer ||
		m.focus == focusDebug ||
		m.focus == focusConfirmDelete ||
		m.focus == focusSendFile ||
		m.focus == focusAddFriend ||
		m.focus == focusFriendKey ||
		m.focus == focusDownloads ||
		m.focus == focusServices
}
func (m *model) openServicesModal() {
	if !m.isModalFocus() {
		m.prevFocus = m.focus
	}
	m.focus = focusServices
	if m.serviceCursorIdx < 0 || m.serviceCursorIdx >= len(m.hlServices) {
		m.serviceCursorIdx = 0
	}
	m.msgInput.Blur()
	m.addLog("UI", m.tr("Открыто окно состояния сервисов Hidden Lake", "Opened Hidden Lake services status modal"))
}
func (m *model) closeServicesModal() {
	m.restorePrevFocus()
	m.addLog("UI", m.tr("Закрыто окно состояния сервисов Hidden Lake", "Closed Hidden Lake services status modal"))
}
func (m *model) openDownloadsModal() tea.Cmd {
	if !m.isModalFocus() {
		m.prevFocus = m.focus
	}
	m.focus = focusDownloads
	if m.dlCursorIdx >= len(m.remoteProcs) {
		m.dlCursorIdx = len(m.remoteProcs) - 1
	}
	if m.dlCursorIdx < 0 {
		m.dlCursorIdx = 0
	}
	m.msgInput.Blur()
	m.syncDownloadsViewport()
	m.ensureDownloadVisible()
	m.addLog("UI", m.tr("Открыто окно процессов скачивания (HLS=filesharer)", "Opened download processes modal (HLS=filesharer)"))
	return cmdLoadFilesharerProcs()
}
func (m *model) closeDownloadsModal() {
	m.restorePrevFocus()
	m.addLog("UI", m.tr("Закрыто окно процессов скачивания", "Closed download processes modal"))
}
func (m *model) openFriendKeyModal() {
	if len(m.friends) == 0 {
		return
	}
	if !m.isModalFocus() {
		m.prevFocus = m.focus
	}
	m.focus = focusFriendKey
	m.keyCopied = false
	m.msgInput.Blur()
	m.syncKeyViewport()
	m.keyViewport.GotoTop()
	m.addLog("UI", m.tr("Просмотр ключа собеседника: %s (%d симв.)", "Viewing contact key: %s (%d chars)"), m.friends[m.selectedIdx], len(m.friendKeys[m.friends[m.selectedIdx]]))
}
func (m *model) copyCurrentFriendKey() {
	if len(m.friends) == 0 {
		return
	}
	name := m.friends[m.selectedIdx]
	key := m.friendKeys[name]
	if err := copyToClipboard(key); err != nil {
		m.addLog("ERR", m.tr("Не удалось скопировать ключ в буфер: %v", "Failed to copy key to clipboard: %v"), err)
		return
	}
	m.keyCopied = true
	m.addLog("UI", m.tr("Ключ собеседника %s скопирован в буфер обмена (%d симв.)", "Contact %s key copied to clipboard (%d chars)"), name, len(key))
}
func (m *model) closeFriendKeyModal() {
	m.keyCopied = false
	m.restorePrevFocus()
	m.addLog("UI", m.tr("Закрыто окно просмотра ключа", "Closed contact key modal"))
}
func (m *model) startAddingFriend() {
	if !m.isModalFocus() {
		m.prevFocus = m.focus
	}
	m.focus = focusAddFriend
	m.addFriendStepIdx = 0
	m.addFriendErr = ""
	m.msgInput.Blur()
	m.friendInput.Reset()
	m.friendKeyInput.Reset()
	m.friendKeyInput.Blur()
	m.friendInput.Focus()
	m.addLog("UI", m.tr("Открыто окно добавления друга", "Opened add friend dialog"))
}
func (m *model) closeAddFriendModal() {
	m.addFriendErr = ""
	m.friendInput.Blur()
	m.friendInput.Reset()
	m.friendKeyInput.Blur()
	m.friendKeyInput.Reset()
	m.restorePrevFocus()
	m.addLog("UI", m.tr("Закрыто окно добавления друга", "Closed add friend dialog"))
}
func (m *model) setAddFriendStep(step int) {
	m.addFriendStepIdx = step
	m.addFriendErr = ""
	if step == 0 {
		m.friendKeyInput.Blur()
		m.friendInput.Focus()
	} else {
		m.friendInput.Blur()
		m.friendKeyInput.Focus()
	}
}
func (m *model) openFileModal() {
	if len(m.friends) == 0 {
		m.addLog("WARN", m.tr("Невозможно отправить файл: список друзей пуст", "Cannot send file: friends list is empty"))
		return
	}
	if !m.isModalFocus() {
		m.prevFocus = m.focus
	}
	m.focus = focusSendFile
	m.fileErr = ""
	m.fileInput.Reset()
	m.fileInput.Focus()
	m.updateFileSuggestions()
	m.msgInput.Blur()
	m.friendInput.Blur()
	m.addLog("UI", m.tr("Открыто окно отправки файла для: %s", "Opened send file modal for: %s"), m.friends[m.selectedIdx])
}
func (m *model) closeFileModal() {
	m.fileErr = ""
	m.fileSuggestions = nil
	m.fileSuggestIdx = 0
	m.fileSuggestScroll = 0
	m.fileInput.Blur()
	m.fileInput.Reset()
	m.restorePrevFocus()
	m.addLog("UI", m.tr("Закрыто окно отправки файла", "Closed send file modal"))
}
func (m *model) askDeleteFriend(idx int) {
	if idx < 0 || idx >= len(m.friends) {
		return
	}
	m.delTarget = deleteFriend
	m.delIndex = idx
	m.delName = m.friends[idx]
	m.delReturnTo = focusSidebar
	m.focus = focusConfirmDelete
	m.addLog("UI", m.tr("Запрос подтверждения удаления друга: %s", "Delete confirmation requested for friend: %s"), m.delName)
}
func (m *model) askDeleteServer(idx int) {
	if len(m.servers) == 0 || idx < 0 || idx >= len(m.servers) {
		return
	}
	m.serverErr = ""
	m.delTarget = deleteServer
	m.delIndex = idx
	m.delName = m.servers[idx]
	m.delReturnTo = focusServers
	m.focus = focusConfirmDelete
	m.addLog("UI", m.tr("Запрос подтверждения удаления соединения: %s", "Delete confirmation requested for connection: %s"), m.delName)
}
func (m *model) askDeleteDownload(idx int) {
	if len(m.remoteProcs) == 0 || idx < 0 || idx >= len(m.remoteProcs) {
		return
	}
	p := m.remoteProcs[idx]
	m.delTarget = deleteDownload
	m.delIndex = idx
	m.delName = fmt.Sprintf("%s (%s)", p.fileName, p.alias)
	m.delReturnTo = focusDownloads
	m.focus = focusConfirmDelete
	m.addLog("UI", m.tr("Запрос подтверждения отмены скачивания: %s", "Delete confirmation requested for download process: %s"), m.delName)
}
func (m *model) executeConfirmedDelete() tea.Cmd {
	var cmd tea.Cmd
	switch m.delTarget {
	case deleteFriend:
		if m.delIndex >= 0 && m.delIndex < len(m.friends) {
			cmd = cmdDelFriend(m.friends[m.delIndex])
		}
	case deleteServer:
		if m.delIndex >= 0 && m.delIndex < len(m.servers) {
			cmd = cmdDelConnection(m.servers[m.delIndex])
		}
	case deleteDownload:
		if m.delIndex >= 0 && m.delIndex < len(m.remoteProcs) {
			p := m.remoteProcs[m.delIndex]
			cmd = cmdDelRemoteFileProc(p.alias, p.fileName)
		}
	}
	m.cancelDelete()
	return cmd
}
func (m *model) cancelDelete() {
	if m.delTarget != deleteNone && m.focus == focusConfirmDelete {
		m.addLog("UI", m.tr("Закрытие диалога удаления (%s)", "Closed delete dialog (%s)"), m.delName)
	}
	m.delTarget = deleteNone
	m.delIndex = -1
	m.delName = ""
	m.focus = m.delReturnTo
	if m.focus == focusServers || m.focus == focusAddServer {
		m.syncServerViewport()
		m.ensureServerVisible()
	}
	if m.focus == focusDownloads {
		m.syncDownloadsViewport()
		m.ensureDownloadVisible()
	}
}
func (m *model) openServerManager() tea.Cmd {
	if !m.isModalFocus() {
		m.prevFocus = m.focus
	}
	m.focus = focusServers
	if len(m.servers) == 0 || m.serverCursorIdx >= len(m.servers) {
		m.serverCursorIdx = 0
	}
	m.serverErr = ""
	m.msgInput.Blur()
	m.friendInput.Blur()
	m.serverInput.Blur()
	m.syncServerViewport()
	m.ensureServerVisible()
	m.addLog("UI", m.tr("Открыто окно сети", "Opened network modal"))
	return cmdGetConnections()
}
func (m *model) closeServerManager() {
	m.serverErr = ""
	m.serverInput.Blur()
	m.serverInput.Reset()
	m.restorePrevFocus()
	m.addLog("UI", m.tr("Закрыто окно сети", "Closed network modal"))
}
func (m *model) openDebugModal() {
	if !m.isModalFocus() {
		m.prevFocus = m.focus
	}
	m.focus = focusDebug
	m.msgInput.Blur()
	m.friendInput.Blur()
	m.serverInput.Blur()
	m.debugViewport.GotoBottom()
	m.addLog("UI", m.tr("Открыто окно журнала", "Opened event log modal"))
}
func (m *model) closeDebugModal() {
	m.restorePrevFocus()
	m.addLog("UI", m.tr("Закрыто окно журнала", "Closed event log modal"))
}
func (m *model) restorePrevFocus() {
	if m.prevFocus == focusSidebar || len(m.friends) == 0 {
		m.focus = focusSidebar
		m.msgInput.Blur()
	} else {
		m.focus = focusInput
		m.msgInput.Focus()
	}
}
func (m model) Init() tea.Cmd {
	return tea.Batch(
		textarea.Blink,
		cmdGetFriends(),
		cmdGetConnections(),
		pingServicesCmd(m.hlServices),
		scheduleFriendsPing(m.friends),
		cmdLoadFilesharerProcs(),
		scheduleFilesharerPoll(),
	)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		taCmd   tea.Cmd
		fiCmd   tea.Cmd
		fkiCmd  tea.Cmd
		siCmd   tea.Cmd
		fliCmd  tea.Cmd
		vpCmd   tea.Cmd
		dvpCmd  tea.Cmd
		kvpCmd  tea.Cmd
		dlVpCmd tea.Cmd
		srvCmd  tea.Cmd
	)

	// Ответы от HLK / HLS API, пинг сервисов и друзей, процессы filesharer
	switch apiMsg := msg.(type) {
	case filesharerPollTickMsg:
		return m, tea.Batch(cmdLoadFilesharerProcs(), scheduleFilesharerPoll())

	case filesharerProcsLoadedMsg:
		if apiMsg.err != nil {
			m.addLog("ERR", m.tr("Ошибка GetRemoteListProc: %v", "GetRemoteListProc error: %v"), apiMsg.err)
			return m, nil
		}
		m.remoteProcs = apiMsg.procs
		if m.dlCursorIdx >= len(m.remoteProcs) {
			m.dlCursorIdx = len(m.remoteProcs) - 1
		}
		if m.dlCursorIdx < 0 {
			m.dlCursorIdx = 0
		}
		if m.focus == focusDownloads {
			m.syncDownloadsViewport()
			m.ensureDownloadVisible()
		}
		return m, nil

	case filesharerPutResultMsg:
		if apiMsg.err != nil {
			m.fileErr = apiMsg.err.Error()
			m.addLog("ERR", m.tr("Ошибка PutLocalFile (%s): %v", "PutLocalFile error (%s): %v"), apiMsg.fileName, apiMsg.err)
			return m, nil
		}
		payloadStr := filesharerMsgPrefix + apiMsg.fileName
		nowStr := time.Now().Format("15:04")
		msgIdx := len(m.histories[apiMsg.alias])
		m.histories[apiMsg.alias] = append(m.histories[apiMsg.alias], chatMessage{
			isOwn:     true,
			timestamp: nowStr,
			status:    statusSent,
			isFile:    true,
			fileName:  apiMsg.fileName,
			fileSize:  apiMsg.fileSize,
		})
		m.addLog("NET", "PutLocalFile -> %s: %s (%s)", apiMsg.alias, apiMsg.fileName, apiMsg.fileSize)
		m.updateViewportContent()
		m.closeFileModal()
		return m, cmdPushMessage(apiMsg.alias, payloadStr, msgIdx)

	case filesharerDownloadResultMsg:
		if apiMsg.err != nil {
			m.addLog("ERR", m.tr("Ошибка скачивания %s (%s): %v", "Download error %s (%s): %v"), apiMsg.fileName, apiMsg.alias, apiMsg.err)
			return m, nil
		}
		if apiMsg.isOwn {
			m.addLog("INFO", m.tr("GetLocalFile: сохранено в %s", "GetLocalFile: saved to %s"), apiMsg.savedPath)
			return m, nil
		}
		if apiMsg.downloading {
			m.addLog("NET", m.tr("GetRemoteFile: запущено скачивание %s от %s", "GetRemoteFile: started downloading %s from %s"), apiMsg.fileName, apiMsg.alias)
			return m, m.openDownloadsModal()
		}
		m.addLog("INFO", m.tr("GetRemoteFile: скачивание завершено -> %s", "GetRemoteFile: download completed -> %s"), apiMsg.savedPath)
		return m, cmdLoadFilesharerProcs()

	case filesharerProcDeletedMsg:
		if apiMsg.err != nil {
			m.addLog("ERR", m.tr("Ошибка DelRemoteFileProc (%s): %v", "DelRemoteFileProc error (%s): %v"), apiMsg.fileName, apiMsg.err)
			return m, nil
		}
		m.addLog("WARN", m.tr("DelRemoteFileProc: отменён процесс %s (%s)", "DelRemoteFileProc: cancelled process %s (%s)"), apiMsg.fileName, apiMsg.alias)
		return m, cmdLoadFilesharerProcs()

	case publisherHistoryLoadedMsg:
		if apiMsg.err != nil {
			m.addLog("ERR", m.tr("Ошибка LoadMessageFromBoxByEnum (%s): %v", "LoadMessageFromBoxByEnum error (%s): %v"), apiMsg.alias, apiMsg.err)
			return m, nil
		}
		m.friendHistoryLoaded[apiMsg.alias] = true
		loaded := make([]chatMessage, 0, len(apiMsg.items))
		for _, item := range apiMsg.items {
			st := statusReceived
			if item.isOwn {
				st = statusSent
			}
			txt, fName, isFile := parsePublisherPayload(item.text)
			if isFile {
				loaded = append(loaded, chatMessage{
					isOwn:     item.isOwn,
					sender:    item.sender,
					timestamp: item.timestamp,
					status:    st,
					isFile:    true,
					fileName:  fName,
				})
			} else {
				loaded = append(loaded, chatMessage{
					isOwn:     item.isOwn,
					sender:    item.sender,
					text:      txt,
					timestamp: item.timestamp,
					status:    st,
				})
			}
		}
		m.histories[apiMsg.alias] = loaded
		m.addLog("NET", m.tr("Локальная БД (%s): загружено %d сообщ., запуск ListenMessage", "Local DB (%s): loaded %d msgs, starting ListenMessage"), apiMsg.alias, len(loaded))

		if len(m.friends) > 0 && m.friends[m.selectedIdx] == apiMsg.alias {
			m.updateViewportContent()
			return m, m.startRealtimeListen(apiMsg.alias)
		}
		return m, nil

	case publisherRealtimeMsg:
		if apiMsg.gen != m.listenGen {
			return m, nil
		}
		if apiMsg.pass {
			if len(m.friends) > 0 {
				return m, m.startRealtimeListen(m.friends[m.selectedIdx])
			}
			return m, nil
		}
		if apiMsg.err != nil {
			if errors.Is(apiMsg.err, context.Canceled) {
				return m, nil
			}
			m.addLog("WARN", m.tr("ListenMessage (%v), повтор через %v...", "ListenMessage (%v), retry in %v..."), apiMsg.err, listenRetryInterval)
			if len(m.friends) > 0 {
				return m, m.scheduleRealtimeListen(m.friends[m.selectedIdx], listenRetryInterval)
			}
			return m, nil
		}
		sender := apiMsg.item.sender
		txt, fName, isFile := parsePublisherPayload(apiMsg.item.text)
		if isFile {
			m.histories[sender] = append(m.histories[sender], chatMessage{
				isOwn:     false,
				sender:    sender,
				timestamp: apiMsg.item.timestamp,
				status:    statusReceived,
				isFile:    true,
				fileName:  fName,
			})
		} else {
			m.histories[sender] = append(m.histories[sender], chatMessage{
				isOwn:     false,
				sender:    sender,
				text:      txt,
				timestamp: apiMsg.item.timestamp,
				status:    statusReceived,
			})
		}
		m.friendOnline[sender] = true
		m.addLog("NET", m.tr("ListenMessage: новое сообщение от %s", "ListenMessage: new message from %s"), sender)
		if len(m.friends) > 0 && m.friends[m.selectedIdx] == sender {
			m.updateViewportContent()
			return m, m.startRealtimeListen(sender)
		}
		return m, nil

	case servicesPingResultMsg:
		if apiMsg.networkKey != "" {
			m.networkKey = apiMsg.networkKey
		}
		for i := range m.hlServices {
			if ok, exists := apiMsg.statuses[m.hlServices[i].name]; exists {
				m.hlServices[i].connected = ok
			}
		}
		return m, scheduleServicesPing(m.hlServices)

	case friendsPingResultMsg:
		for alias, isOnline := range apiMsg.online {
			m.friendOnline[alias] = isOnline
		}
		return m, scheduleFriendsPing(m.friends)

	case publisherPushResultMsg:
		if apiMsg.err != nil {
			m.addLog("ERR", m.tr("Ошибка PushMessageToBox (%s): %v", "PushMessageToBox error (%s): %v"), apiMsg.alias, apiMsg.err)
			return m, nil
		}
		if msgs, ok := m.histories[apiMsg.alias]; ok && apiMsg.msgIdx >= 0 && apiMsg.msgIdx < len(msgs) {
			msgs[apiMsg.msgIdx].status = statusDelivered
			m.histories[apiMsg.alias] = msgs
			if len(m.friends) > 0 && m.friends[m.selectedIdx] == apiMsg.alias {
				m.updateViewportContent()
			}
		}
		m.addLog("NET", m.tr("PushMessageToBox: доставлено в ящик %s", "PushMessageToBox: pushed to box %s"), apiMsg.alias)
		return m, nil

	case hlkFriendsLoadedMsg:
		if apiMsg.err != nil {
			m.addLog("ERR", m.tr("Ошибка GetFriends: %v", "GetFriends error: %v"), apiMsg.err)
			return m, nil
		}
		var prevSelected string
		if len(m.friends) > 0 && m.selectedIdx >= 0 && m.selectedIdx < len(m.friends) {
			prevSelected = m.friends[m.selectedIdx]
		}
		names := make([]string, 0, len(apiMsg.friends))
		newKeys := make(map[string]string, len(apiMsg.friends))
		for alias, key := range apiMsg.friends {
			cleanAlias := strings.TrimSpace(alias)
			if cleanAlias == "" {
				continue
			}
			names = append(names, cleanAlias)
			newKeys[cleanAlias] = strings.TrimSpace(key.ToString())
			if _, ok := m.histories[cleanAlias]; !ok {
				m.histories[cleanAlias] = make([]chatMessage, 0)
			}
		}
		sort.Strings(names)
		m.friends = names
		m.friendKeys = newKeys
		if len(m.friends) == 0 {
			m.selectedIdx = 0
			m.sidebarOffset = 0
			if m.listenCancel != nil {
				m.listenCancel()
				m.listenCancel = nil
			}
			m.listenGen++
		} else {
			m.selectedIdx = 0
			for i, name := range m.friends {
				if name == prevSelected {
					m.selectedIdx = i
					break
				}
			}
			m.ensureFriendVisible()
		}
		m.updateViewportContent()
		m.addLog("NET", m.tr("GetFriends: загружено %d", "GetFriends: loaded %d"), len(m.friends))
		if len(m.friends) > 0 {
			return m, tea.Batch(
				m.selectFriend(m.selectedIdx),
				cmdPingFriendsNotifier(m.friends),
			)
		}
		return m, nil

	case hlkFriendAddedMsg:
		if apiMsg.err != nil {
			m.addFriendErr = apiMsg.err.Error()
			m.addLog("ERR", m.tr("Ошибка AddFriend (%s): %v", "AddFriend error (%s): %v"), apiMsg.alias, apiMsg.err)
			return m, nil
		}
		m.addFriendErr = ""
		m.friendInput.Blur()
		m.friendInput.Reset()
		m.friendKeyInput.Blur()
		m.friendKeyInput.Reset()
		m.focus = focusInput
		m.msgInput.Focus()
		m.addLog("NET", m.tr("AddFriend: добавлен %s", "AddFriend: added %s"), apiMsg.alias)
		return m, cmdGetFriends()

	case hlkFriendDeletedMsg:
		if apiMsg.err != nil {
			m.addLog("ERR", m.tr("Ошибка DelFriend (%s): %v", "DelFriend error (%s): %v"), apiMsg.alias, apiMsg.err)
			return m, nil
		}
		delete(m.histories, apiMsg.alias)
		delete(m.friendKeys, apiMsg.alias)
		delete(m.friendOnline, apiMsg.alias)
		delete(m.friendHistoryLoaded, apiMsg.alias)
		m.addLog("WARN", m.tr("DelFriend: удалён %s", "DelFriend: removed %s"), apiMsg.alias)
		return m, cmdGetFriends()

	case hlkConnectionsLoadedMsg:
		if apiMsg.err != nil {
			m.addLog("ERR", m.tr("Ошибка GetConnections: %v", "GetConnections error: %v"), apiMsg.err)
			return m, nil
		}
		m.servers = apiMsg.connections
		if m.serverCursorIdx >= len(m.servers) {
			m.serverCursorIdx = len(m.servers) - 1
		}
		if m.serverCursorIdx < 0 {
			m.serverCursorIdx = 0
		}
		m.syncServerViewport()
		m.ensureServerVisible()
		m.addLog("NET", m.tr("GetConnections: загружено %d", "GetConnections: loaded %d"), len(m.servers))
		return m, nil

	case hlkConnectionAddedMsg:
		if apiMsg.err != nil {
			m.serverErr = apiMsg.err.Error()
			m.addLog("ERR", m.tr("Ошибка AddConnection (%s): %v", "AddConnection error (%s): %v"), apiMsg.address, apiMsg.err)
			return m, nil
		}
		m.serverErr = ""
		m.serverInput.Blur()
		m.serverInput.Reset()
		m.focus = focusServers
		m.addLog("NET", m.tr("AddConnection: добавлено %s", "AddConnection: added %s"), apiMsg.address)
		return m, cmdGetConnections()
	case hlkConnectionDeletedMsg:
		if apiMsg.err != nil {
			m.serverErr = apiMsg.err.Error()
			m.addLog("ERR", m.tr("Ошибка DelConnection (%s): %v", "DelConnection error (%s): %v"), apiMsg.address, apiMsg.err)
			return m, nil
		}
		m.addLog("WARN", m.tr("DelConnection: удалено %s", "DelConnection: removed %s"), apiMsg.address)
		return m, cmdGetConnections()
	}
	if mouseMsg, isMouse := msg.(tea.MouseMsg); isMouse && mouseMsg.Action == tea.MouseActionMotion {
		return m, nil
	}
	if keyMsg, isKey := msg.(tea.KeyMsg); isKey && m.focus == focusInput {
		isNewlineKey := false
		switch {
		case keyMsg.Type == tea.KeyEnter && keyMsg.Alt:
			isNewlineKey = true
		case keyMsg.Type == tea.KeyCtrlJ:
			isNewlineKey = true
		case strings.EqualFold(keyMsg.String(), "shift+enter") || strings.EqualFold(keyMsg.String(), "alt+enter"):
			isNewlineKey = true
		}
		if isNewlineKey {
			m.msgInput.InsertString("\n")
			m.syncInputHeight()
			return m, nil
		}
		if keyMsg.Type == tea.KeyEnter && !keyMsg.Alt {
			if len(m.friends) > 0 {
				input := strings.TrimSpace(m.msgInput.Value())
				if input != "" {
					currentFriend := m.friends[m.selectedIdx]
					nowStr := time.Now().Format("15:04")
					msgIdx := len(m.histories[currentFriend])
					m.histories[currentFriend] = append(m.histories[currentFriend], chatMessage{
						isOwn:     true,
						text:      input,
						timestamp: nowStr,
						status:    statusSent,
					})
					m.addLog("NET", "[net:%s | %s] -> %s (%s): %q", m.networkKey, m.serversPoolSummary(), currentFriend, shortKeyFingerprint(m.friendKeys[currentFriend]), input)
					m.msgInput.Reset()
					m.syncInputHeight()
					m.updateViewportContent()
					return m, cmdPushMessage(currentFriend, input, msgIdx)
				}
			}
			return m, nil
		}
	}
	switch m.focus {
	case focusInput:
		if keyMsg, ok := msg.(tea.KeyMsg); !ok || keyMsg.Type != tea.KeyTab {
			m.msgInput, taCmd = m.msgInput.Update(msg)
			m.syncInputHeight()
		}
	case focusAddFriend:
		if m.addFriendStepIdx == 0 {
			m.friendInput, fiCmd = m.friendInput.Update(msg)
		} else {
			m.friendKeyInput, fkiCmd = m.friendKeyInput.Update(msg)
		}
	case focusAddServer:
		m.serverInput, siCmd = m.serverInput.Update(msg)
	case focusServers:
		if _, isKey := msg.(tea.KeyMsg); !isKey {
			m.serverViewport, srvCmd = m.serverViewport.Update(msg)
		}
	case focusSendFile:
		prevVal := m.fileInput.Value()
		m.fileInput, fliCmd = m.fileInput.Update(msg)
		if m.fileInput.Value() != prevVal {
			m.fileErr = ""
			m.updateFileSuggestions()
		}
	case focusDebug:
		m.debugViewport, dvpCmd = m.debugViewport.Update(msg)
	case focusFriendKey:
		m.keyViewport, kvpCmd = m.keyViewport.Update(msg)
	case focusDownloads:
		if _, isKey := msg.(tea.KeyMsg); !isKey {
			m.dlViewport, dlVpCmd = m.dlViewport.Update(msg)
		}
	}
	if !m.isModalFocus() {
		if _, isKey := msg.(tea.KeyMsg); !isKey || m.focus == focusSidebar {
			m.viewport, vpCmd = m.viewport.Update(msg)
		}
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.recalcLayout()
		m.addLog("UI", m.tr("Размер терминала: %dx%d", "Terminal size: %dx%d"), msg.Width, msg.Height)
	case tea.MouseMsg:
		if m.width < minTermWidth || m.height < minTermHeight {
			return m, nil
		}
		// 0. Модальное окно состояния сервисов Hidden Lake
		if m.focus == focusServices {
			switch msg.Button {
			case tea.MouseButtonWheelUp:
				if len(m.hlServices) > 0 && m.serviceCursorIdx > 0 {
					m.serviceCursorIdx--
				}
				return m, nil
			case tea.MouseButtonWheelDown:
				if len(m.hlServices) > 0 && m.serviceCursorIdx < len(m.hlServices)-1 {
					m.serviceCursorIdx++
				}
				return m, nil
			}
			if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
				box := m.servicesModalBox()
				modalW := lipgloss.Width(box)
				modalH := lipgloss.Height(box)
				startX := (m.width - modalW) / 2
				startY := (m.height - modalH) / 2
				if msg.X < startX || msg.X >= startX+modalW || msg.Y < startY || msg.Y >= startY+modalH {
					m.closeServicesModal()
					return m, nil
				}
				relY := msg.Y - (startY + 4)
				if relY >= 0 && relY < len(m.hlServices) {
					m.serviceCursorIdx = relY
				}
			}
			return m, nil
		}
		// 1. Модальное окно процессов скачивания (HLS=filesharer)
		if m.focus == focusDownloads {
			switch msg.Button {
			case tea.MouseButtonWheelUp:
				if len(m.remoteProcs) > 0 && m.dlCursorIdx > 0 {
					m.dlCursorIdx--
					m.syncDownloadsViewport()
					m.ensureDownloadVisible()
				}
				return m, nil
			case tea.MouseButtonWheelDown:
				if len(m.remoteProcs) > 0 && m.dlCursorIdx < len(m.remoteProcs)-1 {
					m.dlCursorIdx++
					m.syncDownloadsViewport()
					m.ensureDownloadVisible()
				}
				return m, nil
			}
			if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
				box := m.downloadsModalBox()
				modalW := lipgloss.Width(box)
				modalH := lipgloss.Height(box)
				startX := (m.width - modalW) / 2
				startY := (m.height - modalH) / 2
				if msg.X < startX || msg.X >= startX+modalW || msg.Y < startY || msg.Y >= startY+modalH {
					m.closeDownloadsModal()
					return m, nil
				}
				if len(m.remoteProcs) > 0 {
					vpTopY := startY + 4
					vpBottomY := vpTopY + m.dlViewport.Height
					if msg.Y >= vpTopY && msg.Y < vpBottomY {
						contentLine := m.dlViewport.YOffset + (msg.Y - vpTopY)
						idx := contentLine / 3
						if idx >= 0 && idx < len(m.remoteProcs) {
							m.dlCursorIdx = idx
							m.syncDownloadsViewport()
						}
					}
				}
			}
			return m, nil
		}
		// 2. Модальное окно просмотра ключа собеседника
		if m.focus == focusFriendKey {
			switch msg.Button {
			case tea.MouseButtonWheelUp:
				m.keyViewport.LineUp(2)
			case tea.MouseButtonWheelDown:
				m.keyViewport.LineDown(2)
			}
			if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
				box := m.friendKeyModalBox()
				modalW := lipgloss.Width(box)
				modalH := lipgloss.Height(box)
				startX := (m.width - modalW) / 2
				startY := (m.height - modalH) / 2
				if msg.X < startX || msg.X >= startX+modalW || msg.Y < startY || msg.Y >= startY+modalH {
					m.closeFriendKeyModal()
					return m, nil
				}
				copyBtnPlain := m.tr("[ Копировать (C) ]", "[ Copy (C) ]")
				boxLines := strings.Split(box, "\n")
				btnRow := -1
				for i, line := range boxLines {
					if strings.Contains(stripANSI(line), copyBtnPlain) {
						btnRow = startY + i
						break
					}
				}
				if btnRow != -1 && msg.Y >= btnRow-1 && msg.Y <= btnRow+1 {
					btnStart := startX + 3
					btnEnd := btnStart + lipgloss.Width(copyBtnPlain) + 2
					if msg.X >= btnStart && msg.X <= btnEnd {
						m.copyCurrentFriendKey()
					}
				}
			}
			return m, nil
		}
		// 3. Модальное окно добавления друга
		if m.focus == focusAddFriend {
			if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
				modalW := 56
				modalH := 13
				startX := (m.width - modalW) / 2
				startY := (m.height - modalH) / 2
				if msg.X < startX || msg.X >= startX+modalW || msg.Y < startY || msg.Y >= startY+modalH {
					m.closeAddFriendModal()
					return m, nil
				}
				if msg.Y >= startY+3 && msg.Y <= startY+4 {
					m.setAddFriendStep(0)
					return m, textinput.Blink
				} else if msg.Y >= startY+5 && msg.Y <= startY+7 {
					m.setAddFriendStep(1)
					return m, textinput.Blink
				}
			}
			return m, nil
		}
		// 4. Модальное окно отправки файла
		if m.focus == focusSendFile {
			switch msg.Button {
			case tea.MouseButtonWheelUp:
				if len(m.fileSuggestions) > 0 && m.fileSuggestIdx > 0 {
					m.fileSuggestIdx--
					m.ensureFileSuggestionVisible()
				}
				return m, nil
			case tea.MouseButtonWheelDown:
				if len(m.fileSuggestions) > 0 && m.fileSuggestIdx < len(m.fileSuggestions)-1 {
					m.fileSuggestIdx++
					m.ensureFileSuggestionVisible()
				}
				return m, nil
			}
			if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
				box := m.renderFileModalBox()
				modalW := lipgloss.Width(box)
				modalH := lipgloss.Height(box)
				startX := (m.width - modalW) / 2
				startY := (m.height - modalH) / 2
				if msg.X < startX || msg.X >= startX+modalW || msg.Y < startY || msg.Y >= startY+modalH {
					m.closeFileModal()
					return m, nil
				}
				sugTopY := startY + 7
				maxVis := m.maxFileSuggestionsVisible()
				visibleCount := len(m.fileSuggestions) - m.fileSuggestScroll
				if visibleCount > maxVis {
					visibleCount = maxVis
				}
				if visibleCount > 0 && msg.Y >= sugTopY && msg.Y < sugTopY+visibleCount {
					m.fileSuggestIdx = m.fileSuggestScroll + (msg.Y - sugTopY)
					m.applySelectedFileSuggestion()
					return m, textinput.Blink
				}
			}
			return m, nil
		}
		// 5. Модальное окно подтверждения удаления
		if m.focus == focusConfirmDelete {
			if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
				modalW := 48
				modalH := 10
				startX := (m.width - modalW) / 2
				startY := (m.height - modalH) / 2
				if msg.X < startX || msg.X >= startX+modalW || msg.Y < startY || msg.Y >= startY+modalH {
					m.cancelDelete()
					return m, nil
				}
				if msg.Y == startY+7 || msg.Y == startY+6 {
					midX := startX + modalW/2
					if msg.X < midX {
						return m, m.executeConfirmedDelete()
					}
					m.cancelDelete()
				}
			}
			return m, nil
		}
		// 6. Модальное окно журнала событий
		if m.focus == focusDebug {
			switch msg.Button {
			case tea.MouseButtonWheelUp:
				m.debugViewport.LineUp(2)
			case tea.MouseButtonWheelDown:
				m.debugViewport.LineDown(2)
			}
			if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
				dw, dh := m.debugModalSize()
				startX := (m.width - dw) / 2
				startY := (m.height - dh) / 2
				if msg.X < startX || msg.X >= startX+dw || msg.Y < startY || msg.Y >= startY+dh {
					m.closeDebugModal()
				}
			}
			return m, nil
		}
		// 7. Модальное окно сети (соединения)
		if m.focus == focusServers || m.focus == focusAddServer {
			switch msg.Button {
			case tea.MouseButtonWheelUp:
				if len(m.servers) > 0 && m.serverCursorIdx > 0 {
					m.serverCursorIdx--
					m.serverErr = ""
					m.syncServerViewport()
					m.ensureServerVisible()
				}
				return m, nil
			case tea.MouseButtonWheelDown:
				if len(m.servers) > 0 && m.serverCursorIdx < len(m.servers)-1 {
					m.serverCursorIdx++
					m.serverErr = ""
					m.syncServerViewport()
					m.ensureServerVisible()
				}
				return m, nil
			}
			if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
				box := m.serverModalBox()
				modalW := lipgloss.Width(box)
				modalH := lipgloss.Height(box)
				startX := (m.width - modalW) / 2
				startY := (m.height - modalH) / 2
				if msg.X < startX || msg.X >= startX+modalW || msg.Y < startY || msg.Y >= startY+modalH {
					m.closeServerManager()
					return m, nil
				}
				vpTopY := startY + 4
				vpBottomY := vpTopY + m.serverViewport.Height
				addBtnY := vpBottomY + 1
				if len(m.servers) > 0 && msg.Y >= vpTopY && msg.Y < vpBottomY {
					idx := m.serverViewport.YOffset + (msg.Y - vpTopY)
					if idx >= 0 && idx < len(m.servers) {
						m.serverCursorIdx = idx
						m.serverErr = ""
						m.syncServerViewport()
					}
				} else if msg.Y == addBtnY && m.focus == focusServers {
					m.focus = focusAddServer
					m.serverErr = ""
					m.serverInput.Reset()
					m.serverInput.Focus()
					m.syncServerViewport()
					return m, textinput.Blink
				}
			}
			return m, nil
		}
		// 8. Основной экран
		if msg.X <= sidebarWidth+1 {
			switch msg.Button {
			case tea.MouseButtonWheelUp:
				if len(m.friends) > 0 && m.selectedIdx > 0 {
					return m, m.selectFriend(m.selectedIdx - 1)
				}
			case tea.MouseButtonWheelDown:
				if len(m.friends) > 0 && m.selectedIdx < len(m.friends)-1 {
					return m, m.selectFriend(m.selectedIdx + 1)
				}
			}
		} else {
			switch msg.Button {
			case tea.MouseButtonWheelUp:
				m.viewport.LineUp(3)
			case tea.MouseButtonWheelDown:
				m.viewport.LineDown(3)
			}
		}
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
			if msg.X <= sidebarWidth+1 {
				maxVis := m.maxVisibleFriends()
				visibleCount := len(m.friends) - m.sidebarOffset
				if visibleCount > maxVis {
					visibleCount = maxVis
				}
				clickedRow := msg.Y - 3
				addBtnY := 3 + maxVis + 1
				if len(m.friends) > 0 && clickedRow >= 0 && clickedRow < visibleCount {
					m.focus = focusSidebar
					m.msgInput.Blur()
					return m, m.selectFriend(m.sidebarOffset + clickedRow)
				} else if msg.Y == addBtnY {
					m.startAddingFriend()
					return m, textinput.Blink
				} else {
					m.focus = focusSidebar
					m.msgInput.Blur()
				}
			} else {
				if msg.Y == 1 {
					return m, m.handleHeaderClick(msg.X)
				}
				if m.isFileButtonClick(msg.X, msg.Y) {
					m.openFileModal()
					return m, textinput.Blink
				}
				if len(m.friends) > 0 {
					vpRow := msg.Y - 2
					if vpRow >= 0 && vpRow < m.viewport.Height {
						lineIdx := m.viewport.YOffset + vpRow
						if lineIdx >= 0 && lineIdx < len(m.renderedLines) {
							relX := msg.X - (sidebarWidth + 4)
							if cleanURL := getURLAtPosition(m.renderedLines[lineIdx], relX); cleanURL != "" {
								m.addLog("UI", m.tr("Открытие ссылки в браузере: %s", "Opening URL in browser: %s"), cleanURL)
								openBrowser(cleanURL)
								return m, nil
							}
							if lineIdx < len(m.renderedMsgIdx) {
								msgIdx := m.renderedMsgIdx[lineIdx]
								currentFriend := m.friends[m.selectedIdx]
								if msgIdx >= 0 && msgIdx < len(m.histories[currentFriend]) {
									clickedMsg := m.histories[currentFriend][msgIdx]
									if clickedMsg.isFile && clickedMsg.fileName != "" {
										return m, cmdDownloadFile(currentFriend, clickedMsg.fileName, clickedMsg.isOwn)
									}
								}
							}
						}
					}
					m.focus = focusInput
					m.msgInput.Focus()
				}
			}
		}
	case tea.KeyMsg:
		if m.focus == focusConfirmDelete {
			switch msg.Type {
			case tea.KeyCtrlC:
				return m, tea.Quit
			case tea.KeyEnter:
				return m, m.executeConfirmedDelete()
			case tea.KeyEsc:
				m.cancelDelete()
				return m, nil
			}
			switch strings.ToLower(msg.String()) {
			case "y", "н", "д":
				return m, m.executeConfirmedDelete()
			case "n", "т":
				m.cancelDelete()
			}
			return m, nil
		}
		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyCtrlL:
			m.toggleLanguage()
			return m, nil
		case tea.KeyCtrlH:
			if m.focus == focusServices {
				m.closeServicesModal()
			} else {
				m.openServicesModal()
			}
			return m, nil
		case tea.KeyCtrlG:
			if m.focus == focusDownloads {
				m.closeDownloadsModal()
				return m, nil
			}
			return m, m.openDownloadsModal()
		case tea.KeyCtrlK:
			if m.focus == focusFriendKey {
				m.closeFriendKeyModal()
			} else if !m.isModalFocus() && len(m.friends) > 0 {
				m.openFriendKeyModal()
			}
			return m, nil
		case tea.KeyCtrlF:
			if m.focus == focusSendFile {
				m.closeFileModal()
			} else if m.focus == focusInput || m.focus == focusSidebar {
				m.openFileModal()
				return m, textinput.Blink
			}
			return m, nil
		case tea.KeyCtrlD, tea.KeyF12:
			if m.focus == focusDebug {
				m.closeDebugModal()
			} else {
				m.openDebugModal()
			}
			return m, nil
		case tea.KeyCtrlN:
			if m.focus == focusServers || m.focus == focusAddServer {
				m.closeServerManager()
				return m, nil
			}
			return m, m.openServerManager()
		case tea.KeyEsc:
			if m.focus == focusServices {
				m.closeServicesModal()
				return m, nil
			}
			if m.focus == focusDownloads {
				m.closeDownloadsModal()
				return m, nil
			}
			if m.focus == focusFriendKey {
				m.closeFriendKeyModal()
				return m, nil
			}
			if m.focus == focusSendFile {
				m.closeFileModal()
				return m, nil
			}
			if m.focus == focusDebug {
				m.closeDebugModal()
				return m, nil
			}
			if m.focus == focusAddFriend {
				m.closeAddFriendModal()
				return m, nil
			}
			if m.focus == focusAddServer {
				m.serverInput.Blur()
				m.serverInput.Reset()
				m.serverErr = ""
				m.focus = focusServers
				m.syncServerViewport()
				m.ensureServerVisible()
				return m, nil
			}
			if m.focus == focusServers {
				m.closeServerManager()
				return m, nil
			}
		case tea.KeyUp:
			if m.focus == focusSendFile && len(m.fileSuggestions) > 0 {
				if m.fileSuggestIdx > 0 {
					m.fileSuggestIdx--
					m.ensureFileSuggestionVisible()
				}
				return m, nil
			}
			if m.focus == focusAddFriend && m.addFriendStepIdx == 1 {
				m.setAddFriendStep(0)
				return m, textinput.Blink
			}
		case tea.KeyDown:
			if m.focus == focusSendFile && len(m.fileSuggestions) > 0 {
				if m.fileSuggestIdx < len(m.fileSuggestions)-1 {
					m.fileSuggestIdx++
					m.ensureFileSuggestionVisible()
				}
				return m, nil
			}
			if m.focus == focusAddFriend && m.addFriendStepIdx == 0 {
				m.setAddFriendStep(1)
				return m, textinput.Blink
			}
		case tea.KeyPgUp:
			if m.focus == focusDownloads {
				m.dlViewport.ViewUp()
				return m, nil
			}
		case tea.KeyPgDown:
			if m.focus == focusDownloads {
				m.dlViewport.ViewDown()
				return m, nil
			}
		case tea.KeyTab:
			if m.focus == focusSendFile {
				if m.applySelectedFileSuggestion() {
					return m, textinput.Blink
				}
				return m, nil
			}
			if m.focus == focusAddFriend {
				if m.addFriendStepIdx == 0 {
					m.setAddFriendStep(1)
				} else {
					m.setAddFriendStep(0)
				}
				return m, textinput.Blink
			}
			if m.isModalFocus() {
				return m, nil
			}
			if m.focus == focusInput {
				m.focus = focusSidebar
				m.msgInput.Blur()
				m.addLog("UI", m.tr("Фокус: список друзей", "Focus: friends list"))
			} else if len(m.friends) > 0 {
				m.focus = focusInput
				m.msgInput.Focus()
				m.addLog("UI", m.tr("Фокус: ввод сообщения", "Focus: message input"))
			}
			return m, nil
		case tea.KeyDelete, tea.KeyBackspace:
			if m.focus == focusServers && len(m.servers) > 0 {
				m.askDeleteServer(m.serverCursorIdx)
				return m, nil
			}
			if m.focus == focusDownloads && len(m.remoteProcs) > 0 {
				m.askDeleteDownload(m.dlCursorIdx)
				return m, nil
			}
		case tea.KeyEnter:
			switch m.focus {
			case focusServices:
				m.closeServicesModal()
			case focusDownloads:
				m.closeDownloadsModal()
			case focusFriendKey:
				m.closeFriendKeyModal()
			case focusSidebar:
				if len(m.friends) > 0 {
					m.focus = focusInput
					m.msgInput.Focus()
				}
			case focusAddFriend:
				name := strings.TrimSpace(m.friendInput.Value())
				key := m.normalizeKey(m.friendKeyInput.Value())
				if m.addFriendStepIdx == 0 {
					if name == "" {
						m.addFriendErr = m.tr("Введите имя собеседника", "Enter contact name")
						return m, nil
					}
					m.setAddFriendStep(1)
					return m, textinput.Blink
				}
				if name == "" {
					m.setAddFriendStep(0)
					m.addFriendErr = m.tr("Введите имя собеседника", "Enter contact name")
					return m, textinput.Blink
				}
				if err := m.validateFriendKey(key); err != nil {
					m.addFriendErr = err.Error()
					return m, nil
				}
				return m, cmdAddFriend(name, key)
			case focusSendFile:
				rawPath := m.fileInput.Value()
				if strings.HasSuffix(strings.TrimSpace(rawPath), "/") && len(m.fileSuggestions) > 0 {
					m.applySelectedFileSuggestion()
					return m, textinput.Blink
				}
				absPath, info, err := m.resolveAndCheckFile(rawPath)
				if err != nil {
					if info == nil && len(m.fileSuggestions) == 1 && strings.HasSuffix(m.fileSuggestions[0], "/") {
						m.applySelectedFileSuggestion()
						return m, textinput.Blink
					}
					m.fileErr = err.Error()
					m.addLog("ERR", m.tr("Ошибка отправки файла (%q): %v", "File send error (%q): %v"), rawPath, err)
					return m, nil
				}
				currentFriend := m.friends[m.selectedIdx]
				fileName := filepath.Base(absPath)
				sizeStr := m.formatFileSize(info.Size())
				return m, cmdPutLocalFile(currentFriend, absPath, fileName, sizeStr)
			case focusServers:
				m.closeServerManager()
			case focusAddServer:
				addr := strings.TrimSpace(m.serverInput.Value())
				if addr == "" {
					m.serverInput.Blur()
					m.focus = focusServers
					m.syncServerViewport()
					m.ensureServerVisible()
					return m, nil
				}
				return m, cmdAddConnection(addr)
			}
			return m, nil
		}
		if m.focus == focusServices {
			switch strings.ToLower(msg.String()) {
			case "up", "w", "ц":
				if m.serviceCursorIdx > 0 {
					m.serviceCursorIdx--
				}
			case "down", "s", "ы":
				if m.serviceCursorIdx < len(m.hlServices)-1 {
					m.serviceCursorIdx++
				}
			}
		}
		if m.focus == focusDownloads {
			switch strings.ToLower(msg.String()) {
			case "up", "w", "ц":
				if m.dlCursorIdx > 0 {
					m.dlCursorIdx--
					m.syncDownloadsViewport()
					m.ensureDownloadVisible()
				}
			case "down", "s", "ы":
				if m.dlCursorIdx < len(m.remoteProcs)-1 {
					m.dlCursorIdx++
					m.syncDownloadsViewport()
					m.ensureDownloadVisible()
				}
			case "r", "к":
				return m, cmdLoadFilesharerProcs()
			case "d", "в", "-":
				if len(m.remoteProcs) > 0 {
					m.askDeleteDownload(m.dlCursorIdx)
				}
			}
		}
		if m.focus == focusFriendKey {
			switch strings.ToLower(msg.String()) {
			case "c", "с":
				m.copyCurrentFriendKey()
			case "up", "w", "ц":
				m.keyViewport.LineUp(1)
			case "down", "s", "ы":
				m.keyViewport.LineDown(1)
			}
		}
		if m.focus == focusDebug {
			switch strings.ToLower(msg.String()) {
			case "up", "w", "ц":
				m.debugViewport.LineUp(1)
			case "down", "s", "ы":
				m.debugViewport.LineDown(1)
			case "c", "с":
				m.debugLogs = make([]string, 0)
				m.addLog("INFO", m.tr("Журнал событий очищен", "Event log cleared"))
			}
		}
		if m.focus == focusSidebar {
			switch strings.ToLower(msg.String()) {
			case "up", "w", "ц":
				if m.selectedIdx > 0 {
					return m, m.selectFriend(m.selectedIdx - 1)
				}
			case "down", "s", "ы":
				if m.selectedIdx < len(m.friends)-1 {
					return m, m.selectFriend(m.selectedIdx + 1)
				}
			case "r", "к":
				return m, cmdGetFriends()
			case "a", "ф", "+":
				m.startAddingFriend()
				return m, textinput.Blink
			case "d", "в", "-":
				if len(m.friends) > 0 {
					m.askDeleteFriend(m.selectedIdx)
				}
			}
		}
		if m.focus == focusServers {
			switch strings.ToLower(msg.String()) {
			case "up", "w", "ц":
				if m.serverCursorIdx > 0 {
					m.serverCursorIdx--
					m.serverErr = ""
					m.syncServerViewport()
					m.ensureServerVisible()
				}
			case "down", "s", "ы":
				if m.serverCursorIdx < len(m.servers)-1 {
					m.serverCursorIdx++
					m.serverErr = ""
					m.syncServerViewport()
					m.ensureServerVisible()
				}
			case "r", "к":
				return m, cmdGetConnections()
			case "a", "ф", "+":
				m.focus = focusAddServer
				m.serverErr = ""
				m.serverInput.Reset()
				m.serverInput.Focus()
				m.syncServerViewport()
				return m, textinput.Blink
			case "d", "в", "-":
				if len(m.servers) > 0 {
					m.askDeleteServer(m.serverCursorIdx)
				}
			}
		}
	}
	return m, tea.Batch(taCmd, fiCmd, fkiCmd, siCmd, fliCmd, vpCmd, dvpCmd, kvpCmd, dlVpCmd, srvCmd)
}
func renderProgressBar(done, total, width int) string {
	if total <= 0 {
		total = 1
	}
	if done > total {
		done = total
	}
	filled := (done * width) / total
	if filled < 0 {
		filled = 0
	}
	if filled > width {
		filled = width
	}
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", width-filled) + "]"
}
func (m model) servicesModalBox() string {
	w := 56
	if m.width > 0 && w > m.width-4 {
		w = m.width - 4
	}
	if w < 44 {
		w = 44
	}
	innerW := w - 6
	title := lipgloss.NewStyle().Foreground(colorPureWhite).Bold(true).Underline(true).Render(
		m.tr("Локальные сервисы Hidden Lake", "Local Hidden Lake Services"),
	)
	var b strings.Builder
	b.WriteString(title + "\n\n")
	for i, svc := range m.hlServices {
		prefix := "  "
		if i == m.serviceCursorIdx {
			prefix = "▸ "
		}
		var statusStyled string
		var statusPlain string
		if svc.connected {
			statusPlain = "● connected"
			statusStyled = m.onlineDotStyle.Render(statusPlain)
		} else {
			statusPlain = "○ disconnected"
			statusStyled = m.offlineDotStyle.Render(statusPlain)
		}
		leftPlain := fmt.Sprintf("%s%-15s (%s)", prefix, svc.name, svc.endpoint)
		maxLeft := innerW - lipgloss.Width(statusPlain) - 1
		if maxLeft < 10 {
			maxLeft = 10
		}
		leftTrunc := truncateText(leftPlain, maxLeft)
		gap := innerW - lipgloss.Width(leftTrunc) - lipgloss.Width(statusPlain)
		if gap < 1 {
			gap = 1
		}
		var leftStyled string
		if i == m.serviceCursorIdx {
			leftStyled = m.selectedUserStyle.Render(leftTrunc)
		} else {
			leftStyled = m.normalUserStyle.Render(leftTrunc)
		}
		b.WriteString(leftStyled + strings.Repeat(" ", gap) + statusStyled + "\n")
	}
	footer := truncateText(
		m.tr("[↑↓/Колесико] выбор   [Esc / Enter / Ctrl+H] закрыть", "[↑↓/Wheel] select   [Esc / Enter / Ctrl+H] close"),
		innerW,
	)
	b.WriteString("\n" + lipgloss.NewStyle().Foreground(colorCharcoal).Render(footer))
	return m.servicesModalStyle.Width(w).Render(b.String())
}
func (m model) renderServicesModal() string {
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, m.servicesModalBox())
}
func (m model) downloadsModalBox() string {
	dw, _ := m.dlModalSize()
	percent := int(m.dlViewport.ScrollPercent() * 100)
	title := m.tr(
		fmt.Sprintf("Загрузки файлов (HLS=filesharer) — всего: %d | %d%%", len(m.remoteProcs), percent),
		fmt.Sprintf("File Downloads (HLS=filesharer) — total: %d | %d%%", len(m.remoteProcs), percent),
	)
	titleRendered := lipgloss.NewStyle().Foreground(colorPureWhite).Bold(true).Underline(true).Render(title)
	footer := lipgloss.NewStyle().Foreground(colorCharcoal).Render(
		m.tr(
			"[↑↓/Колесико] список  [R] обновить  [Del/D] отменить  [Esc] закрыть",
			"[↑↓/Wheel] scroll  [R] refresh  [Del/D] cancel  [Esc] close",
		),
	)
	content := fmt.Sprintf("%s\n\n%s\n\n%s", titleRendered, m.dlViewport.View(), footer)
	return m.dlModalStyle.Width(dw).Render(content)
}
func (m model) renderDownloadsModal() string {
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, m.downloadsModalBox())
}
func (m model) friendKeyModalBox() string {
	kw, _ := m.keyModalSize()
	name := ""
	keyLen := 0
	if len(m.friends) > 0 {
		name = m.friends[m.selectedIdx]
		keyLen = len(m.friendKeys[name])
	}
	percent := int(m.keyViewport.ScrollPercent() * 100)
	titleText := fmt.Sprintf(
		m.tr("Ключ: %s (%d симв. | %d%%)", "Key: %s (%d chars | %d%%)"),
		name,
		keyLen,
		percent,
	)
	title := lipgloss.NewStyle().Foreground(colorPureWhite).Bold(true).Underline(true).Render(titleText)
	copyBtn := lipgloss.NewStyle().Foreground(colorPureWhite).Bold(true).Underline(true).Render(
		m.tr("[ Копировать (C) ]", "[ Copy (C) ]"),
	)
	statusStr := ""
	if m.keyCopied {
		statusStr = "  " + lipgloss.NewStyle().Foreground(colorPureWhite).Bold(true).Render(
			m.tr("✓ Скопировано в буфер!", "✓ Copied to clipboard!"),
		)
	}
	footer := lipgloss.NewStyle().Foreground(colorCharcoal).Render(
		m.tr("[↑↓ / Колесико] прокрутка   [Esc / Enter] закрыть", "[↑↓ / Wheel] scroll   [Esc / Enter] close"),
	)
	content := fmt.Sprintf("%s\n\n%s\n\n%s%s\n%s", title, m.keyViewport.View(), copyBtn, statusStr, footer)
	return m.keyModalStyle.Width(kw).Render(content)
}
func (m model) renderFriendKeyModal() string {
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, m.friendKeyModalBox())
}
func (m model) renderAddFriendModal() string {
	modalTitle := m.tr("Новый собеседник", "New Contact")
	title := lipgloss.NewStyle().Foreground(colorPureWhite).Bold(true).Underline(true).Render(modalTitle)
	var body strings.Builder
	body.WriteString(title + "\n\n")
	body.WriteString(m.friendInput.View() + "\n\n")
	body.WriteString(m.friendKeyInput.View() + "\n")
	if m.addFriendErr != "" {
		errPrefix := m.tr("Ошибка: ", "Error: ")
		body.WriteString("\n" + m.errStyle.Render(errPrefix+m.addFriendErr))
	} else {
		body.WriteString("\n")
	}
	body.WriteString("\n\n" + lipgloss.NewStyle().Foreground(colorCharcoal).Render(
		m.tr("[Tab/↑↓] поле   [Enter] далее/ОК   [Esc] отмена", "[Tab/↑↓] field   [Enter] next/OK   [Esc] cancel"),
	))
	modalBox := m.addFriendModalStyle.Render(body.String())
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, modalBox)
}
func (m model) renderFileModalBox() string {
	recipient := ""
	if len(m.friends) > 0 {
		recipient = m.friends[m.selectedIdx]
	}
	title := lipgloss.NewStyle().Foreground(colorPureWhite).Bold(true).Underline(true).Render(
		fmt.Sprintf(m.tr("Отправка файла для: %s", "Send file to: %s"), recipient),
	)
	var body strings.Builder
	body.WriteString(title + "\n\n")
	body.WriteString(m.fileInput.View() + "\n")
	if m.fileErr != "" {
		errPrefix := m.tr("Ошибка: ", "Error: ")
		body.WriteString(m.errStyle.Render(errPrefix+m.fileErr) + "\n")
	} else {
		body.WriteString(lipgloss.NewStyle().Foreground(colorCharcoal).Render(
			m.tr("Поддерживаются ~/ и автодополнение при вводе", "Supports ~/ and live path autocomplete"),
		) + "\n")
	}
	if len(m.fileSuggestions) > 0 {
		body.WriteString("\n")
		maxVis := m.maxFileSuggestionsVisible()
		endIdx := m.fileSuggestScroll + maxVis
		if endIdx > len(m.fileSuggestions) {
			endIdx = len(m.fileSuggestions)
		}
		for i := m.fileSuggestScroll; i < endIdx; i++ {
			item := truncateText(m.fileSuggestions[i], 48)
			if i == m.fileSuggestIdx {
				body.WriteString(m.selectedUserStyle.Render("▸ "+item) + "\n")
			} else if strings.HasSuffix(m.fileSuggestions[i], "/") {
				body.WriteString(lipgloss.NewStyle().Foreground(colorSilver).Render("  "+item) + "\n")
			} else {
				body.WriteString(m.normalUserStyle.Render("  "+item) + "\n")
			}
		}
	}
	footerText := truncateText(
		m.tr("[Tab/Клик] выбрать  [↑↓] список  [Enter] отправить  [Esc] отмена", "[Tab/Click] pick  [↑↓] list  [Enter] send  [Esc] cancel"),
		50,
	)
	body.WriteString("\n" + lipgloss.NewStyle().Foreground(colorCharcoal).Render(footerText))
	return m.fileModalStyle.Render(body.String())
}
func (m model) renderFileModal() string {
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, m.renderFileModalBox())
}
func (m model) renderConfirmModal() string {
	title := lipgloss.NewStyle().Foreground(colorPureWhite).Bold(true).Underline(true).Render(
		m.tr("Подтверждение удаления", "Confirm Deletion"),
	)
	var question string
	switch m.delTarget {
	case deleteFriend:
		question = fmt.Sprintf(
			m.tr("Удалить друга %q и всю\nисторию переписки с ним?", "Remove friend %q and all\nchat history with them?"),
			m.delName,
		)
	case deleteServer:
		question = fmt.Sprintf(
			m.tr("Удалить соединение %s\nиз списка подключений?", "Remove connection %s\nfrom the connection list?"),
			m.delName,
		)
	case deleteDownload:
		question = fmt.Sprintf(
			m.tr("Отменить процесс скачивания\n%s?", "Cancel download process\n%s?"),
			m.delName,
		)
	}
	yesBtn := lipgloss.NewStyle().Foreground(colorPureWhite).Bold(true).Underline(true).Render(
		m.tr("[ Да, удалить (Y) ]", "[ Yes, delete (Y) ]"),
	)
	noBtn := lipgloss.NewStyle().Foreground(colorNeutralGray).Render(
		m.tr("[ Отмена (N) ]", "[ Cancel (N) ]"),
	)
	buttons := fmt.Sprintf("%s    %s", yesBtn, noBtn)
	content := fmt.Sprintf("%s\n\n%s\n\n%s", title, question, buttons)
	modalBox := m.confirmModalStyle.Render(content)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, modalBox)
}
func (m model) serverModalBox() string {
	sw, _ := m.serverModalSize()
	var b strings.Builder
	title := fmt.Sprintf("%s (%s)", m.tr("Сеть", "Network"), m.networkHeaderPlain())
	if len(m.servers) > m.serverViewport.Height {
		percent := int(m.serverViewport.ScrollPercent() * 100)
		title = fmt.Sprintf("%s | %d%%", title, percent)
	}
	b.WriteString(lipgloss.NewStyle().Foreground(colorLightGray).Bold(true).Underline(true).Render(truncateText(title, sw-6)) + "\n\n")
	b.WriteString(m.serverViewport.View() + "\n\n")
	if m.focus == focusAddServer {
		b.WriteString(m.serverInput.View() + "\n")
		if m.serverErr != "" {
			errPrefix := m.tr("Ошибка: ", "Error: ")
			b.WriteString(m.errStyle.Render(errPrefix+m.serverErr) + "\n")
		}
		b.WriteString(lipgloss.NewStyle().Foreground(colorCharcoal).Render(
			m.tr("[Enter] сохранить  [Esc] отмена", "[Enter] save  [Esc] cancel"),
		))
	} else {
		b.WriteString(m.addBtnStyle.Render(m.tr("[+ Добавить соединение]", "[+ Add connection]")) + "\n")
		if m.serverErr != "" {
			b.WriteString(m.errStyle.Render(m.serverErr) + "\n")
		}
		b.WriteString("\n" + lipgloss.NewStyle().Foreground(colorCharcoal).Render(
			m.tr(
				"[A/+] добавить   [Del/D] удалить\n[R] обновить     [Esc / Enter] закрыть",
				"[A/+] add        [Del/D] delete\n[R] refresh      [Esc / Enter] close",
			),
		))
	}
	return m.modalStyle.Width(sw).Render(b.String())
}
func (m model) renderServerModal() string {
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, m.serverModalBox())
}
func (m model) renderDebugModal() string {
	dw, _ := m.debugModalSize()
	title := lipgloss.NewStyle().Foreground(colorLightGray).Bold(true).Underline(true).Render(
		fmt.Sprintf(
			m.tr("Журнал событий (в памяти: %d / %d)", "Event Log (in memory: %d / %d)"),
			len(m.debugLogs),
			maxLogLines,
		),
	)
	footer := lipgloss.NewStyle().Foreground(colorCharcoal).Render(
		m.tr(
			"[↑↓ / Колесико] прокрутка   [C] очистить   [Esc / Ctrl+D] закрыть",
			"[↑↓ / Wheel] scroll   [C] clear   [Esc / Ctrl+D] close",
		),
	)
	content := fmt.Sprintf("%s\n\n%s\n\n%s", title, m.debugViewport.View(), footer)
	modalBox := m.debugModalStyle.Width(dw).Render(content)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, modalBox)
}
func (m model) View() string {
	if m.width == 0 {
		return m.tr("Загрузка...", "Loading...")
	}
	if m.width < minTermWidth || m.height < minTermHeight {
		msg := fmt.Sprintf(
			m.tr(
				"Окно терминала слишком маленькое (%dx%d).\nУвеличьте размер минимум до %dx%d.",
				"Terminal window is too small (%dx%d).\nPlease resize to at least %dx%d.",
			),
			m.width, m.height, minTermWidth, minTermHeight,
		)
		box := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorPureWhite).
			Foreground(colorLightGray).
			Padding(1, 2).
			Align(lipgloss.Center).
			Render(msg)
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box)
	}
	if m.focus == focusServices {
		return m.renderServicesModal()
	}
	if m.focus == focusDownloads {
		return m.renderDownloadsModal()
	}
	if m.focus == focusFriendKey {
		return m.renderFriendKeyModal()
	}
	if m.focus == focusAddFriend {
		return m.renderAddFriendModal()
	}
	if m.focus == focusSendFile {
		return m.renderFileModal()
	}
	if m.focus == focusConfirmDelete {
		return m.renderConfirmModal()
	}
	if m.focus == focusServers || m.focus == focusAddServer {
		return m.renderServerModal()
	}
	if m.focus == focusDebug {
		return m.renderDebugModal()
	}
	chatWidth := m.width - sidebarWidth - 6
	contentHeight := m.height - 2
	sbStyle := m.sidebarStyle.Width(sidebarWidth).Height(contentHeight)
	cbStyle := m.chatBoxStyle.Width(chatWidth).Height(contentHeight)
	if m.focus == focusSidebar {
		sbStyle = sbStyle.BorderForeground(colorPureWhite)
		cbStyle = cbStyle.BorderForeground(colorDarkBorder)
	} else {
		sbStyle = sbStyle.BorderForeground(colorDarkBorder)
		cbStyle = cbStyle.BorderForeground(colorPureWhite)
	}
	maxVis := m.maxVisibleFriends()
	endIdx := m.sidebarOffset + maxVis
	if endIdx > len(m.friends) {
		endIdx = len(m.friends)
	}
	headerText := m.tr("Друзья", "Friends")
	if m.sidebarOffset > 0 && endIdx < len(m.friends) {
		headerText += " ▲▼"
	} else if m.sidebarOffset > 0 {
		headerText += " ▲"
	} else if endIdx < len(m.friends) {
		headerText += " ▼"
	}
	var sidebarContent strings.Builder
	sidebarContent.WriteString(lipgloss.NewStyle().Foreground(colorLightGray).Bold(true).Underline(true).Render(headerText) + "\n\n")
	if len(m.friends) == 0 {
		sidebarContent.WriteString(lipgloss.NewStyle().Foreground(colorCharcoal).Render(m.tr("  (пусто)", "  (empty)")) + "\n")
		for row := 1; row < maxVis; row++ {
			sidebarContent.WriteString("\n")
		}
	} else {
		shown := 0
		for i := m.sidebarOffset; i < endIdx; i++ {
			friend := m.friends[i]
			displayFriend := truncateText(friend, sidebarWidth-6)
			dot := m.offlineDotStyle.Render("○")
			if m.friendOnline[friend] {
				dot = m.onlineDotStyle.Render("●")
			}
			if i == m.selectedIdx {
				sidebarContent.WriteString(m.selectedUserStyle.Render("▸ ") + dot + " " + m.selectedUserStyle.Render(displayFriend) + "\n")
			} else {
				sidebarContent.WriteString("  " + dot + " " + m.normalUserStyle.Render(displayFriend) + "\n")
			}
			shown++
		}
		for row := shown; row < maxVis; row++ {
			sidebarContent.WriteString("\n")
		}
	}
	sidebarContent.WriteString("\n")
	sidebarContent.WriteString(m.addBtnStyle.Render(m.tr("[+ Добавить друга]", "[+ Add friend]")) + "\n")
	if m.height >= 18 {
		sidebarContent.WriteString("\n" + lipgloss.NewStyle().Foreground(colorCharcoal).Render(
			m.tr(
				"[Tab] фокус\n[A/+] добавить\n[D/-] удалить\n[Ctrl+F] файл\n[Ctrl+G] загрузки\n[Ctrl+H] сервисы\n[Ctrl+N] сеть\n[Ctrl+D] журнал\n[Ctrl+L] язык: RU",
				"[Tab] focus\n[A/+] add\n[D/-] delete\n[Ctrl+F] file\n[Ctrl+G] downloads\n[Ctrl+H] services\n[Ctrl+N] network\n[Ctrl+D] logs\n[Ctrl+L] lang: EN",
			),
		))
	} else {
		sidebarContent.WriteString("\n" + lipgloss.NewStyle().Foreground(colorCharcoal).Render(
			m.tr("[Tab] фокус", "[Tab] focus"),
		))
	}
	header := m.buildChatHeader()
	fileBtn := m.fileBtnStyle.Render(m.tr("[Файл]", "[File]"))
	inputView := m.msgInput.View()
	inputGap := m.viewport.Width - lipgloss.Width(inputView) - lipgloss.Width(fileBtn)
	if inputGap < 1 {
		inputGap = 1
	}
	inputRow := lipgloss.JoinHorizontal(lipgloss.Bottom, inputView, strings.Repeat(" ", inputGap), fileBtn)
	chatContent := fmt.Sprintf("%s\n%s\n\n%s", header, m.viewport.View(), inputRow)
	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		sbStyle.Render(sidebarContent.String()),
		cbStyle.Render(chatContent),
	)
}
func main() {
	p := tea.NewProgram(
		initialModel(),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)
	if _, err := p.Run(); err != nil {
		fmt.Println("Startup error / Ошибка запуска:", err)
	}
}
