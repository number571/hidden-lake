package config

import (
	"time"

	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	logger "github.com/number571/hidden-lake/internal/utils/logger/std"
)

type IWrapper interface {
	GetConfig() IConfig
	GetEditor() IEditor
}

type IEditor interface {
	UpdateConnections([]string) error
}

type IConfig interface {
	GetLogging() logger.ILogging
	GetSettings() IConfigSettings

	GetAddress() IAddress
	GetEndpoints() []string
	GetConnections() []string
}

type IConfigSettings interface {
	layer1.ISettings

	GetMessageSizeBytes() uint64
	GetDatabaseEnabled() bool
	GetReadTimeout() time.Duration
	GetHandleTimeout() time.Duration

	GetDebugEnabled() bool
	GetTorrcPath() string
	GetTorExePath() string
}

type IAddress interface {
	GetInternal() string
}
