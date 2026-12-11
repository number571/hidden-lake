package app

import (
	"github.com/number571/hidden-lake/internal/adapters"
	hla_udpdht_settings "github.com/number571/hidden-lake/internal/adapters/udpdht/pkg/settings"
)

func (p *sApp) initLoggers() {
	p.fIntAdapter.WithLogger(hla_udpdht_settings.GetAppShortNameFMT(adapters.CAdapterInternalSuffix), p.fAnonLogger)
	p.fExtAdapter.WithLogger(hla_udpdht_settings.GetAppShortNameFMT(), p.fAnonLogger)
}
