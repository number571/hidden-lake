package meshtastic

import (
	"time"

	"github.com/number571/hidden-lake/pkg/network/adapters"
)

var (
	_ ISettings = &sSettings{}
)

const (
	CLimitMessageSizeBytes = 200
	CDefaultWatchDuration  = time.Second
	CDefaultReadTimeout    = 5 * time.Second
	CDefaultWriteTimeout   = 5 * time.Second
	CDefaultMaxDelayTime   = 2 * time.Minute
)

type SSettings sSettings
type sSettings struct {
	FAdapterSettings adapters.ISettings
	FServeSettings   *SServeSettings
}

type SServeSettings struct {
	FConnection   string
	FMaxDelayTime time.Duration
}

func NewSettings(pSett *SSettings) ISettings {
	if pSett == nil {
		pSett = &SSettings{
			FAdapterSettings: adapters.NewSettings(&adapters.SSettings{
				FMessageSizeBytes: CLimitMessageSizeBytes,
			}),
		}
	}
	return (&sSettings{
		FAdapterSettings: pSett.FAdapterSettings,
		FServeSettings:   pSett.FServeSettings,
	}).initDefault()
}

func (p *sSettings) initDefault() *sSettings {
	if p.FServeSettings == nil {
		p.FServeSettings = &SServeSettings{}
	}
	if p.FServeSettings.FMaxDelayTime == 0 {
		p.FServeSettings.FMaxDelayTime = CDefaultMaxDelayTime
	}
	return p
}

func (p *sSettings) GetAdapterSettings() adapters.ISettings {
	return p.FAdapterSettings
}

func (p *sSettings) GetConnection() string {
	return p.FServeSettings.FConnection
}

func (p *sSettings) GetMaxDelayTime() time.Duration {
	return p.FServeSettings.FMaxDelayTime
}
