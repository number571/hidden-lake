package app

import (
	"github.com/number571/hidden-lake/internal/adapters"
	hla_udpbt_settings "github.com/number571/hidden-lake/internal/adapters/udpbt/pkg/settings"
)

func (p *sApp) initLoggers() {
	p.fIntAdapter.WithLogger(hla_udpbt_settings.GetAppShortNameFMT(adapters.CAdapterInternalSuffix), p.fAnonLogger)
	p.fExtAdapter.WithLogger(hla_udpbt_settings.GetAppShortNameFMT(), p.fAnonLogger)
}
