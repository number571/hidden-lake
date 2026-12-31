package tor

import (
	"time"

	"github.com/number571/hidden-lake/pkg/network/adapters"
)

var (
	_ ISettings = &sSettings{}
)

const (
	CDefaultChannelSize   = 64
	CDefaultConnNumLimit  = 256
	CDefaultReadTimeout   = 15 * time.Second
	CDefaultHandleTimeout = 30 * time.Second
)

type SSettings sSettings
type sSettings struct {
	FAdapterSettings adapters.ISettings
	FServeSettings   *SServeSettings
}

type SServeSettings struct {
	FDebugEnabled     bool
	FTorExePath       string
	FTorrcPath        string
	FDataDir          string
	FSubscribeID      string
	FDataBrokerParams [2]uint64
	FReadTimeout      time.Duration
	FHandleTimeout    time.Duration
}

func NewSettings(pSett *SSettings) ISettings {
	if pSett == nil {
		pSett = &SSettings{
			FAdapterSettings: adapters.NewSettings(nil),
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
	if p.FServeSettings.FDataDir == "" {
		p.FServeSettings.FDataDir = "."
	}
	if p.FServeSettings.FDataBrokerParams[0] == 0 {
		p.FServeSettings.FDataBrokerParams[0] = CDefaultChannelSize
	}
	if p.FServeSettings.FDataBrokerParams[1] == 0 {
		p.FServeSettings.FDataBrokerParams[1] = CDefaultConnNumLimit
	}
	if p.FServeSettings.FReadTimeout == 0 {
		p.FServeSettings.FReadTimeout = CDefaultReadTimeout
	}
	if p.FServeSettings.FHandleTimeout == 0 {
		p.FServeSettings.FHandleTimeout = CDefaultHandleTimeout
	}
	return p
}

func (p *sSettings) GetAdapterSettings() adapters.ISettings {
	return p.FAdapterSettings
}

func (p *sSettings) GetDataBrokerParams() [2]uint64 {
	return p.FServeSettings.FDataBrokerParams
}

func (p *sSettings) GetDebugEnabled() bool {
	return p.FServeSettings.FDebugEnabled
}

func (p *sSettings) GetTorExePath() string {
	return p.FServeSettings.FTorExePath
}

func (p *sSettings) GetTorrcPath() string {
	return p.FServeSettings.FTorrcPath
}

func (p *sSettings) GetDataDir() string {
	return p.FServeSettings.FDataDir
}

func (p *sSettings) GetSubscribeID() string {
	return p.FServeSettings.FSubscribeID
}

func (p *sSettings) GetReadTimeout() time.Duration {
	return p.FServeSettings.FReadTimeout
}

func (p *sSettings) GetHandleTimeout() time.Duration {
	return p.FServeSettings.FHandleTimeout
}
