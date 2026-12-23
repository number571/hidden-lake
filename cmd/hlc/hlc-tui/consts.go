package main

import (
	"time"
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
	focusAbout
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
	statusReceived
	statusDelivered
)

const (
	appVersion = "v0.1.0"
)

const (
	sidebarWidth              = 24
	maxLogLines               = 500
	maxInputHeight            = 5
	minTermWidth              = 64
	minTermHeight             = 14
	maxVisibleFileSuggestions = 5
)

const (
	servicePingInterval    = 5 * time.Second
	friendPingInterval     = 3 * time.Minute
	listenRetryInterval    = 1 * time.Second
	filesharerPollInterval = 3 * time.Second
)

const (
	filesharerMsgPrefix = "hls-filesharer:"
	downloadsDir        = "hlc-tui.stg"
)
