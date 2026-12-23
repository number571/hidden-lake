package config

import (
	"errors"
	"os"

	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/hidden-lake/build"
	hla_settings "github.com/number571/hidden-lake/internal/adapters"
	hlk_settings "github.com/number571/hidden-lake/internal/kernel/pkg/settings"
	hls_filesharer_settings "github.com/number571/hidden-lake/internal/services/filesharer/pkg/settings"
	hls_notifier_settings "github.com/number571/hidden-lake/internal/services/notifier/pkg/settings"
	hls_publisher_settings "github.com/number571/hidden-lake/internal/services/publisher/pkg/settings"
	logger "github.com/number571/hidden-lake/internal/utils/logger/std"
	"github.com/number571/hidden-lake/pkg/api/kernel/client/scheme"
)

func InitConfig(cfgPath string, initCfg *SConfig, useNetwork string) (IConfig, error) {
	if _, err := os.Stat(cfgPath); !os.IsNotExist(err) {
		cfg, err := LoadConfig(cfgPath)
		if err != nil && !errors.Is(err, ErrInvalidParticipantKey) {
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

func rebuildConfig(pCfg IConfig, pUseNetwork string) (IConfig, error) {
	cfg := pCfg.(*SConfig)

	if pUseNetwork != "" {
		network, ok := build.GetNetwork(pUseNetwork)
		if !ok {
			return nil, errors.Join(ErrRebuildConfig, ErrNetworkNotFound)
		}

		cfg.FSettings.FNetworkKey = pUseNetwork
		cfg.FSettings.FCryptoSchemeType = network.FCryptoSchemeType
		cfg.FSettings.FAnonymityAlgType = network.FAnonymityAlgType
		cfg.FSettings.FMessageSizeBytes = network.FMessageSizeBytes
		cfg.FSettings.FWorkSizeBits = network.FWorkSizeBits
		cfg.FSettings.FFetchTimeoutMS = network.FFetchTimeoutMS
		cfg.FSettings.FQueuePeriodMS = network.FQueuePeriodMS
	}

	schemeType := cfg.FSettings.GetCryptoSchemeType()
	for k, v := range cfg.FFriends {
		pk, ok := scheme.LoadParticipantKey(schemeType, v)
		if !ok {
			return nil, errors.Join(ErrRebuildConfig, ErrInvalidParticipantKey)
		}
		cfg.FFriends[k], _ = scheme.FormatParticipantKey(schemeType, pk)
	}

	d, _ := encoding.SerializeYAML(cfg)
	if err := os.WriteFile(cfg.fFilepath, d, 0600); err != nil {
		return nil, errors.Join(ErrRebuildConfig, ErrWriteConfig, err)
	}

	rCfg, err := LoadConfig(cfg.fFilepath)
	if err != nil {
		return nil, errors.Join(ErrRebuildConfig, ErrLoadConfig, err)
	}

	return rCfg, nil
}

func initConfig() *SConfig {
	return &SConfig{
		FLogging: []string{logger.CLogInfo, logger.CLogWarn, logger.CLogErro},
		FAddress: &SAddress{
			FExternal: hlk_settings.CDefaultExternalAddress,
			FInternal: hlk_settings.CDefaultInternalAddress,
		},
		FServices: map[string]string{
			hls_publisher_settings.CAppShortName:  hls_publisher_settings.CDefaultExternalAddress,
			hls_notifier_settings.CAppShortName:   hls_notifier_settings.CDefaultExternalAddress,
			hls_filesharer_settings.CAppShortName: hls_filesharer_settings.CDefaultExternalAddress,
		},
		FEndpoints: []string{
			hla_settings.CDefaultInternalAddress,
		},
	}
}
