package config

import (
	"github.com/number571/hidden-lake/internal/services/filesharer/pkg/app/config"
)

func GetConfigSettings(pCfg config.IConfig) SConfigSettings {
	sett := pCfg.GetSettings()
	return SConfigSettings{
		SConfigSettings: config.SConfigSettings{
			FPagesLimit: sett.GetPagesLimit(),
			FPageOffset: sett.GetPageOffset(),
			FRetryNum:   sett.GetRetryNum(),
		},
	}
}
