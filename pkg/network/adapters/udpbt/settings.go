package udpbt

import (
	"time"

	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	"github.com/number571/hidden-lake/pkg/network/adapters"
)

var (
	_ ISettings = &sSettings{}
)

const (
	cLimitUDPPacketSize    = 508                                               // without packet fragmentation
	CLimitMessageSizeBytes = cLimitUDPPacketSize - layer1.CMessageHeadSize - 1 // = 435B (1 byte : p2pMagicByte)
)

const (
	CDefaultRegisterPeriod = 15 * time.Minute
	CDefaultFinderPeriod   = 5 * time.Minute
	CDefaultCleanerPeriod  = 1 * time.Minute
)

type SSettings sSettings
type sSettings struct {
	FAdapterSettings adapters.ISettings
	FServeSettings   *SServeSettings
}

type SServeSettings struct {
	FAddress               string
	FNoSecurityEnabled     bool
	FBootstrapAddrsEnabled bool
	FBootstrapAddrs        []string
	FRegisterPeriod        time.Duration
	FFinderPeriod          time.Duration
	FCleanerPeriod         time.Duration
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
	if p.FServeSettings.FAddress == "" {
		p.FServeSettings.FAddress = "0.0.0.0:0"
	}
	if p.FServeSettings.FRegisterPeriod == 0 {
		p.FServeSettings.FRegisterPeriod = CDefaultRegisterPeriod
	}
	if p.FServeSettings.FFinderPeriod == 0 {
		p.FServeSettings.FFinderPeriod = CDefaultFinderPeriod
	}
	if p.FServeSettings.FCleanerPeriod == 0 {
		p.FServeSettings.FCleanerPeriod = CDefaultCleanerPeriod
	}
	return p
}

func (p *sSettings) GetAdapterSettings() adapters.ISettings {
	return p.FAdapterSettings
}

func (p *sSettings) GetAddress() string {
	return p.FServeSettings.FAddress
}

func (p *sSettings) GetNoSecurityEnabled() bool {
	return p.FServeSettings.FNoSecurityEnabled
}

func (p *sSettings) GetBootstrapAddrsEnabled() bool {
	return p.FServeSettings.FBootstrapAddrsEnabled
}

func (p *sSettings) GetBootstrapAddrs() []string {
	return p.FServeSettings.FBootstrapAddrs
}

func (p *sSettings) GetRegisterPeriod() time.Duration {
	return p.FServeSettings.FRegisterPeriod
}

func (p *sSettings) GetFinderPeriod() time.Duration {
	return p.FServeSettings.FFinderPeriod
}

func (p *sSettings) GetCleanerPeriod() time.Duration {
	return p.FServeSettings.FCleanerPeriod
}
