package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer2"
	"github.com/number571/hidden-lake/pkg/api/kernel/client/scheme"
	"github.com/number571/hidden-lake/pkg/api/services/publisher/client/dto"
)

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

type clipboardCopiedMsg struct {
	name string
	len  int
	err  error
}

func cmdCopyToClipboard(name, text string) tea.Cmd {
	return func() tea.Msg {
		err := copyToClipboard(text)
		return clipboardCopiedMsg{
			name: name,
			len:  len(text),
			err:  err,
		}
	}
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

		// 1. Валидация исходного и очищенного имени файла
		if !isValidFileName(fileName) {
			return filesharerDownloadResultMsg{
				alias:    alias,
				fileName: fileName,
				isOwn:    isOwn,
				err:      errors.New("invalid file name"),
			}
		}

		cleanName := stripRandomSuffix(fileName)
		if !isValidFileName(cleanName) {
			return filesharerDownloadResultMsg{
				alias:    alias,
				fileName: fileName,
				isOwn:    isOwn,
				err:      errors.New("invalid sanitized file name"),
			}
		}

		// 2. Проверка, что итоговый путь не выходит за пределы downloadsDir
		absDir, err := filepath.Abs(downloadsDir)
		if err != nil {
			return filesharerDownloadResultMsg{
				alias:    alias,
				fileName: fileName,
				isOwn:    isOwn,
				err:      err,
			}
		}

		outPath := filepath.Join(absDir, cleanName)
		rel, err := filepath.Rel(absDir, outPath)
		if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || strings.ContainsAny(rel, `/\`) {
			return filesharerDownloadResultMsg{
				alias:    alias,
				fileName: fileName,
				isOwn:    isOwn,
				err:      errors.New("path traversal detected"),
			}
		}

		// 3. Создание директории и скачивание во временный файл
		if err := os.MkdirAll(absDir, 0o755); err != nil {
			return filesharerDownloadResultMsg{
				alias:    alias,
				fileName: fileName,
				isOwn:    isOwn,
				err:      err,
			}
		}

		tmpFile, err := os.CreateTemp(absDir, ".dl-*.tmp")
		if err != nil {
			return filesharerDownloadResultMsg{
				alias:    alias,
				fileName: fileName,
				isOwn:    isOwn,
				err:      err,
			}
		}
		tmpPath := tmpFile.Name()
		cleanupTmp := func() {
			_ = tmpFile.Close()
			_ = os.Remove(tmpPath)
		}

		if isOwn {
			err := hlsFilesharerClient.GetLocalFile(tmpFile, ctx, alias, fileName)
			if err != nil {
				cleanupTmp()
				return filesharerDownloadResultMsg{
					alias:    alias,
					fileName: fileName,
					isOwn:    true,
					err:      err,
				}
			}
		} else {
			downloading, err := hlsFilesharerClient.GetRemoteFile(tmpFile, ctx, alias, fileName)
			if err != nil {
				cleanupTmp()
				return filesharerDownloadResultMsg{
					alias:    alias,
					fileName: fileName,
					isOwn:    false,
					err:      err,
				}
			}
			if downloading {
				cleanupTmp()
				return filesharerDownloadResultMsg{
					alias:       alias,
					fileName:    fileName,
					downloading: true,
					isOwn:       false,
				}
			}
		}

		if err := tmpFile.Close(); err != nil {
			_ = os.Remove(tmpPath)
			return filesharerDownloadResultMsg{
				alias:    alias,
				fileName: fileName,
				isOwn:    isOwn,
				err:      err,
			}
		}

		if err := os.Rename(tmpPath, outPath); err != nil {
			_ = os.Remove(tmpPath)
			return filesharerDownloadResultMsg{
				alias:    alias,
				fileName: fileName,
				isOwn:    isOwn,
				err:      err,
			}
		}

		return filesharerDownloadResultMsg{
			alias:     alias,
			fileName:  fileName,
			savedPath: filepath.Join(downloadsDir, cleanName),
			isOwn:     isOwn,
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

// cmdLoadFriendHistory вычитывает последние 256 сообщений из локальной БД HLS=publisher (аналогично loadMessages)
func cmdLoadFriendHistory(alias string) tea.Cmd {
	const loadLimit = 256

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

func cmdPingServices(services []hlServiceItem) tea.Cmd {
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
