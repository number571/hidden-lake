package config

import (
	"github.com/number571/hidden-lake/internal/adapters/udpbt/pkg/app/config"
)

func GetConfigSettings(pCfg config.IConfig) SConfigSettings {
	cfgSettings := pCfg.GetSettings()
	return SConfigSettings{
		SConfigSettings: config.SConfigSettings{
			FMessageSizeBytes: cfgSettings.GetMessageSizeBytes(),
			FWorkSizeBits:     cfgSettings.GetWorkSizeBits(),
			FNetworkKey:       cfgSettings.GetNetworkKey(),
			FDatabaseEnabled:  cfgSettings.GetDatabaseEnabled(),
		},
	}
}
