package app

import (
	stded25519 "crypto/ed25519"
	"crypto/x509"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/go-peer/pkg/types"
	build "github.com/number571/hidden-lake/build/environment"
	"github.com/number571/hidden-lake/internal/adapters/tor/pkg/app/config"
	hla_tor_settings "github.com/number571/hidden-lake/internal/adapters/tor/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/env"
	"github.com/number571/hidden-lake/internal/utils/flag"
	std_logger "github.com/number571/hidden-lake/internal/utils/logger/std"

	"github.com/cretz/bine/torutil"
	"github.com/cretz/bine/torutil/ed25519"
)

func InitApp(pArgs []string, pFlags flag.IFlags) (types.IRunner, error) {
	inputPath := strings.TrimSuffix(pFlags.Get("-p").GetStringValue(pArgs), "/")
	if err := os.MkdirAll(inputPath, 0700); err != nil {
		return nil, errors.Join(ErrMkdirPath, err)
	}

	okLoaded, err := build.SetBuildByPath(inputPath)
	if err != nil {
		return nil, errors.Join(ErrSetBuild, err)
	}

	envPath := filepath.Join(inputPath, ".env")
	if _, err := env.LoadEnv(envPath); err != nil {
		return nil, errors.Join(ErrLoadEnv, err)
	}

	cfgPath := filepath.Join(inputPath, hla_tor_settings.CPathYML)
	cfg, err := config.InitConfig(cfgPath, nil, pFlags.Get("-n").GetStringValue(pArgs))
	if err != nil {
		return nil, errors.Join(ErrInitConfig, err)
	}

	stdfLogger := std_logger.NewStdLogger(cfg.GetLogging(), std_logger.GetLogFunc())
	build.LogLoadedBuildFiles(hla_tor_settings.GetAppShortNameFMT(), stdfLogger, okLoaded)

	privKey, err := loadOrGenerateKey(
		filepath.Join(inputPath, hla_tor_settings.CPathKey),
		filepath.Join(inputPath, hla_tor_settings.CPathKeyID),
	)
	if err != nil {
		return nil, errors.Join(ErrLoadPrivateKey, err)
	}

	return NewApp(cfg, inputPath, privKey), nil
}

func loadOrGenerateKey(privKeyPath, pubKeyPath string) (ed25519.PrivateKey, error) {
	data, err := os.ReadFile(privKeyPath) //nolint:gosec
	if err == nil {
		decData := encoding.HexDecode(string(data))
		parsed, err := x509.ParsePKCS8PrivateKey(decData)
		if err != nil {
			return nil, err
		}
		stdPriv, ok := parsed.(stded25519.PrivateKey)
		if !ok {
			return nil, ErrInvalidPrivateKey
		}
		keyPair := ed25519.FromCryptoPrivateKey(stdPriv)
		onionID := torutil.OnionServiceIDFromPrivateKey(keyPair)
		if err := os.WriteFile(pubKeyPath, []byte(onionID), 0600); err != nil {
			return nil, err
		}
		return keyPair.PrivateKey(), nil
	}

	if os.IsNotExist(err) {
		key, err := ed25519.GenerateKey(nil)
		if err != nil {
			return nil, err
		}
		sk := stded25519.PrivateKey(key.PrivateKey())
		data, err := x509.MarshalPKCS8PrivateKey(sk)
		if err != nil {
			return nil, err
		}
		encData := encoding.HexEncode(data)
		if err := os.WriteFile(privKeyPath, []byte(encData), 0600); err != nil {
			return nil, err
		}
		onionID := torutil.OnionServiceIDFromPrivateKey(key)
		if err := os.WriteFile(pubKeyPath, []byte(onionID), 0600); err != nil {
			return nil, err
		}
		return key.PrivateKey(), nil
	}

	return nil, err
}
