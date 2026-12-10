package udpbt

import (
	"time"

	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/hidden-lake/pkg/network/adapters"
)

type IUDPBTAdapter interface {
	adapters.IRunnerAdapter

	WithLogger(string, logger.ILogger) IUDPBTAdapter

	GetOnlines() []string
	DelOnline(string) bool
}

type ISettings interface {
	ISrvSettings

	GetAdapterSettings() adapters.ISettings
}

type ISrvSettings interface {
	GetAddress() string

	GetNoSecurityEnabled() bool
	GetBootstrapAddrsEnabled() bool
	GetBootstrapAddrs() []string

	GetRegisterPeriod() time.Duration
	GetFinderPeriod() time.Duration
	GetCleanerPeriod() time.Duration
}
