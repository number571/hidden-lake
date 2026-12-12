package udpdht

import (
	"time"

	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/hidden-lake/pkg/network/adapters"
)

type IUDPDHTAdapter interface {
	adapters.IRunnerAdapter

	WithLogger(string, logger.ILogger) IUDPDHTAdapter

	GetOnlines() []string
	DelOnline(string) bool
}

type ISettings interface {
	ISrvSettings

	GetAdapterSettings() adapters.ISettings
}

type ISrvSettings interface {
	GetAddress() string

	GetBootstrapAddrsEnabled() bool
	GetBootstrapAddrs() []string

	GetRegisterPeriod() time.Duration
	GetFinderPeriod() time.Duration
	GetCleanerPeriod() time.Duration
	GetKeepAlivePeriod() time.Duration
}
