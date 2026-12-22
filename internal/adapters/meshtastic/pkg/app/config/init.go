package config

import (
	"errors"
	"os"

	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/hidden-lake/build"
	hla_settings "github.com/number571/hidden-lake/internal/adapters"
	hla_meshtastic_settings "github.com/number571/hidden-lake/internal/adapters/meshtastic/pkg/settings"
	hlk_settings "github.com/number571/hidden-lake/internal/kernel/pkg/settings"
	logger "github.com/number571/hidden-lake/internal/utils/logger/std"
	"github.com/number571/hidden-lake/pkg/network/adapters/meshtastic"
)

func InitConfig(cfgPath string, initCfg *SConfig, useNetwork string) (IConfig, error) {
	if _, err := os.Stat(cfgPath); !os.IsNotExist(err) {
		cfg, err := LoadConfig(cfgPath)
		if err != nil {
			return nil, errors.Join(ErrLoadConfig, err)
		}
		return rebuildConfig(cfg, useNetwork)
	}
	if initCfg == nil {
		initCfg = initConfig()
	}
	cfg, err := BuildConfig(cfgPath, initCfg)
	if err != nil {
		return nil, errors.Join(ErrBuildConfig, err)
	}
	return rebuildConfig(cfg, useNetwork)
}

func initConfig() *SConfig {
	return &SConfig{
		FSettings: &SConfigSettings{
			FMessageSizeBytes: meshtastic.CLimitMessageSizeBytes,
		},
		FLogging: []string{logger.CLogInfo, logger.CLogWarn, logger.CLogErro},
		FAddress: &SAddress{
			FExternal: hla_meshtastic_settings.GetExternalAddress(),
			FInternal: hla_settings.CDefaultInternalAddress,
		},
		FEndpoints: []string{
			hlk_settings.CDefaultExternalAddress,
		},
	}
}

func rebuildConfig(pCfg IConfig, pUseNetwork string) (IConfig, error) {
	if pUseNetwork == "" {
		return validateConfig(pCfg)
	}

	cfg := pCfg.(*SConfig)
	network, ok := build.GetNetwork(pUseNetwork)
	if !ok {
		return nil, errors.Join(ErrRebuildConfig, ErrNetworkNotFound)
	}

	cfg.FSettings.FNetworkKey = pUseNetwork
	cfg.FSettings.FMessageSizeBytes = network.FMessageSizeBytes
	cfg.FSettings.FWorkSizeBits = network.FWorkSizeBits

	d, _ := encoding.SerializeYAML(cfg)
	if err := os.WriteFile(cfg.fFilepath, d, 0600); err != nil {
		return nil, errors.Join(ErrRebuildConfig, ErrWriteConfig, err)
	}

	rCfg, err := LoadConfig(cfg.fFilepath)
	if err != nil {
		return nil, errors.Join(ErrRebuildConfig, ErrLoadConfig, err)
	}
	return validateConfig(rCfg)
}

// Post-validate config
func validateConfig(pCfg IConfig) (IConfig, error) {
	switch {
	// Meshtastic/LoRa has limit packet size = 200B
	case pCfg.GetSettings().GetMessageSizeBytes() > meshtastic.CLimitMessageSizeBytes:
		return nil, ErrInvalidConfig
	// HLA=meshtastic allow only work_size_bits=0
	case pCfg.GetSettings().GetWorkSizeBits() != 0:
		return nil, ErrInvalidConfig
	}
	return pCfg, nil
}
