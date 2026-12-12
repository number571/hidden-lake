package config

import (
	"github.com/number571/hidden-lake/internal/adapters/udpdht/pkg/app/config"
)

func GetConfigSettings(pCfg config.IConfig) SConfigSettings {
	cfgSettings := pCfg.GetSettings()
	return SConfigSettings{
		SConfigSettings: config.SConfigSettings{
			FMessageSizeBytes:      cfgSettings.GetMessageSizeBytes(),
			FWorkSizeBits:          cfgSettings.GetWorkSizeBits(),
			FNetworkKey:            cfgSettings.GetNetworkKey(),
			FDatabaseEnabled:       cfgSettings.GetDatabaseEnabled(),
			FBootstrapAddrsEnabled: cfgSettings.GetBootstrapAddrsEnabled(),
			FRegisterPeriodMS:      uint64(cfgSettings.GetRegisterPeriod().Milliseconds()),  //nolint:gosec
			FFinderPeriodMS:        uint64(cfgSettings.GetFinderPeriod().Milliseconds()),    //nolint:gosec
			FCleanerPeriodMS:       uint64(cfgSettings.GetCleanerPeriod().Milliseconds()),   //nolint:gosec
			FKeepAlivePeriod:       uint64(cfgSettings.GetKeepAlivePeriod().Milliseconds()), //nolint:gosec
		},
	}
}
