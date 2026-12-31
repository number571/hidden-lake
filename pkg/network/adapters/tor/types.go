package tor

import (
	"time"

	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/hidden-lake/pkg/network/adapters"
)

type ITorAdapter interface {
	adapters.IRunnerAdapter

	WithLogger(string, logger.ILogger) ITorAdapter
	GetOnlines() []string
}

type ISettings interface {
	ISrvSettings

	GetAdapterSettings() adapters.ISettings
}

type ISrvSettings interface {
	GetDebugEnabled() bool
	GetDataDir() string
	GetTorrcPath() string
	GetTorExePath() string
	GetSubscribeID() string
	GetDataBrokerParams() [2]uint64
	GetReadTimeout() time.Duration
	GetHandleTimeout() time.Duration
}
