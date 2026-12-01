package config

import (
	"time"

	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	logger "github.com/number571/hidden-lake/internal/utils/logger/std"
)

type IConfig interface {
	GetLogging() logger.ILogging
	GetSettings() IConfigSettings

	GetAddress() IAddress
	GetEndpoints() []string
}

type IConfigSettings interface {
	layer1.ISettings

	GetMessageSizeBytes() uint64
	GetDatabaseEnabled() bool

	GetMaxDelayTime() time.Duration
}

type IAddress interface {
	GetExternal() string
	GetInternal() string
}
