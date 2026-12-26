package config

import (
	"errors"
	"os"

	"github.com/number571/go-peer/pkg/encoding"
	logger "github.com/number571/hidden-lake/internal/utils/logger/std"
)

var (
	_ IConfigSettings = &SConfigSettings{}
	_ IConfig         = &SConfig{}
	_ IAddress        = &SAddress{}
)

type SConfigSettings struct {
	FPagesLimit uint64 `json:"pages_limit" yaml:"pages_limit"`
	FPageOffset uint64 `json:"page_offset" yaml:"page_offset"`
	FRetryNum   uint64 `json:"retry_num,omitempty" yaml:"retry_num,omitempty"`
}

type SConfig struct {
	fFilepath string
	fLogging  logger.ILogging

	FSettings   *SConfigSettings `yaml:"settings"`
	FLogging    []string         `yaml:"logging,omitempty"`
	FAddress    *SAddress        `yaml:"address,omitempty"`
	FConnection string           `yaml:"connection"`
}

type SAddress struct {
	FInternal string `yaml:"internal,omitempty"`
	FExternal string `yaml:"external,omitempty"`
}

func BuildConfig(pFilepath string, pCfg *SConfig) (IConfig, error) {
	if _, err := os.Stat(pFilepath); !os.IsNotExist(err) {
		return nil, errors.Join(ErrConfigAlreadyExist, err)
	}

	pCfg.fFilepath = pFilepath
	if err := pCfg.initConfig(); err != nil {
		return nil, errors.Join(ErrInitConfig, err)
	}

	d, _ := encoding.SerializeYAML(pCfg)
	if err := os.WriteFile(pFilepath, d, 0600); err != nil {
		return nil, errors.Join(ErrWriteConfig, err)
	}

	return pCfg, nil
}

func LoadConfig(pFilepath string) (IConfig, error) {
	if _, err := os.Stat(pFilepath); os.IsNotExist(err) {
		return nil, errors.Join(ErrConfigNotExist, err)
	}

	bytes, err := os.ReadFile(pFilepath) //nolint:gosec
	if err != nil {
		return nil, errors.Join(ErrReadConfig, err)
	}

	cfg := new(SConfig)
	if err := encoding.DeserializeYAML(bytes, cfg); err != nil {
		return nil, errors.Join(ErrDeserializeConfig, err)
	}

	cfg.fFilepath = pFilepath
	if err := cfg.initConfig(); err != nil {
		return nil, errors.Join(ErrInitConfig, err)
	}

	return cfg, nil
}

func (p *SConfig) GetSettings() IConfigSettings {
	return p.FSettings
}

func (p *SConfigSettings) GetRetryNum() uint64 {
	return p.FRetryNum
}

func (p *SConfigSettings) GetPageOffset() uint64 {
	return p.FPageOffset
}

func (p *SConfigSettings) GetPagesLimit() uint64 {
	return p.FPagesLimit
}

func (p *SConfig) isValid() bool {
	return true &&
		p.FConnection != "" &&
		p.FSettings.FPageOffset != 0 &&
		p.FSettings.FPagesLimit != 0
}

func (p *SConfig) initConfig() error {
	if p.FSettings == nil {
		p.FSettings = new(SConfigSettings)
	}

	if p.FAddress == nil {
		p.FAddress = new(SAddress)
	}

	if !p.isValid() {
		return ErrInvalidConfig
	}

	if err := p.loadLogging(); err != nil {
		return errors.Join(ErrLoadLogging, err)
	}

	return nil
}

func (p *SConfig) loadLogging() error {
	result, err := logger.LoadLogging(p.FLogging)
	if err != nil {
		return errors.Join(ErrInvalidLogging, err)
	}
	p.fLogging = result
	return nil
}

func (p *SConfig) GetAddress() IAddress {
	return p.FAddress
}

func (p *SConfig) GetConnection() string {
	return p.FConnection
}

func (p *SAddress) GetInternal() string {
	return p.FInternal
}

func (p *SAddress) GetExternal() string {
	return p.FExternal
}

func (p *SConfig) GetLogging() logger.ILogging {
	return p.fLogging
}
