package config

import (
	"errors"
	"net/url"
	"os"
	"slices"
	"strings"

	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/hidden-lake/build"
	"github.com/number571/hidden-lake/internal/adapters"
	hla_http_settings "github.com/number571/hidden-lake/internal/adapters/http/pkg/settings"
	hla_https_settings "github.com/number571/hidden-lake/internal/adapters/https/pkg/settings"
	hla_meshtastic_settings "github.com/number571/hidden-lake/internal/adapters/meshtastic/pkg/settings"
	hla_tcp_settings "github.com/number571/hidden-lake/internal/adapters/tcp/pkg/settings"
	hla_tor_settings "github.com/number571/hidden-lake/internal/adapters/tor/pkg/settings"
	hla_udpdht_settings "github.com/number571/hidden-lake/internal/adapters/udpdht/pkg/settings"
	hlk_settings "github.com/number571/hidden-lake/internal/kernel/pkg/settings"
	hls_filesharer_settings "github.com/number571/hidden-lake/internal/services/filesharer/pkg/settings"
	hls_notifier_settings "github.com/number571/hidden-lake/internal/services/notifier/pkg/settings"
	hls_publisher_settings "github.com/number571/hidden-lake/internal/services/publisher/pkg/settings"
	logger "github.com/number571/hidden-lake/internal/utils/logger/std"
)

var mapInitConfig = map[string]string{
	// Adapters
	hla_tcp_settings.CAppAdapterName:        hla_tcp_settings.CAppShortName,
	hla_tor_settings.CAppAdapterName:        hla_tor_settings.CAppShortName,
	hla_udpdht_settings.CAppAdapterName:     hla_udpdht_settings.CAppShortName,
	hla_http_settings.CAppAdapterName:       hla_http_settings.CAppShortName,
	hla_https_settings.CAppAdapterName:      hla_https_settings.CAppShortName,
	hla_meshtastic_settings.CAppAdapterName: hla_meshtastic_settings.CAppShortName,
}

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
		FLogging: []string{logger.CLogInfo, logger.CLogWarn, logger.CLogErro},
		FApplications: []string{
			hlk_settings.CAppShortName,
			hls_publisher_settings.CAppShortName,
			hls_notifier_settings.CAppShortName,
			hls_filesharer_settings.CAppShortName,
		},
	}
}

func rebuildConfig(pCfg IConfig, pUseNetwork string) (IConfig, error) {
	if pUseNetwork == "" {
		return pCfg, nil
	}

	cfg := pCfg.(*SConfig)
	network, ok := build.GetNetwork(pUseNetwork)
	if !ok {
		return nil, errors.Join(ErrRebuildConfig, ErrNetworkNotFound)
	}

	// clear all adapters by current config
	cfg.FApplications = slices.DeleteFunc(cfg.FApplications, func(v string) bool {
		return strings.HasPrefix(v, adapters.CAdapterShortName+"-")
	})

	// set adapters from network
	mapUsed := make(map[string]struct{}, 16)
	for _, c := range network.FConnections {
		u, err := url.Parse(c)
		if err != nil {
			return nil, errors.Join(ErrRebuildConfig, ErrParseConnection)
		}

		scheme := u.Scheme
		if _, ok := mapUsed[scheme]; ok {
			continue
		}
		mapUsed[scheme] = struct{}{}

		adapterName, ok := mapInitConfig[scheme]
		if !ok {
			return nil, errors.Join(ErrRebuildConfig, ErrAdapterNotFound)
		}

		cfg.FApplications = append(cfg.FApplications, adapterName)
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
