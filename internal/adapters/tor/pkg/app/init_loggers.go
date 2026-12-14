package app

import (
	"github.com/number571/hidden-lake/internal/adapters"
	hla_tor_settings "github.com/number571/hidden-lake/internal/adapters/tor/pkg/settings"
)

func (p *sApp) initLoggers() {
	p.fIntAdapter.WithLogger(hla_tor_settings.GetAppShortNameFMT(adapters.CAdapterInternalSuffix), p.fAnonLogger)
	p.fExtAdapter.WithLogger(hla_tor_settings.GetAppShortNameFMT(), p.fAnonLogger)
}
