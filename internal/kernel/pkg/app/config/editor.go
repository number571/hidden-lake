package config

import (
	"errors"
	"os"
	"sync"

	"github.com/number571/go-peer/pkg/crypto/scheme/layer2"
	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/hidden-lake/pkg/api/kernel/client/scheme"
)

var (
	_ IEditor = &sEditor{}
)

type sEditor struct {
	fMutex  sync.Mutex
	fConfig *SConfig
}

func newEditor(pCfg IConfig) IEditor {
	if pCfg == nil {
		panic("cfg = nil")
	}
	v, ok := pCfg.(*SConfig)
	if !ok {
		panic("cfg is invalid")
	}
	return &sEditor{
		fConfig: v,
	}
}

func (p *sEditor) UpdateFriends(pFriends map[string]layer2.IParticipantKey) error {
	p.fMutex.Lock()
	defer p.fMutex.Unlock()

	filepath := p.fConfig.fFilepath
	icfg, err := LoadConfig(filepath)
	if err != nil {
		return errors.Join(ErrLoadConfig, err)
	}

	if hasDuplicateParticipantKeys(pFriends) {
		return ErrDuplicateParticipantKey
	}

	cfg := icfg.(*SConfig)
	cfg.fFriends = pFriends

	schemeType := icfg.GetSettings().GetCryptoSchemeType()
	cfg.FFriends = formatFriendsKeys(schemeType, pFriends)

	d, _ := encoding.SerializeYAML(cfg)
	if err := os.WriteFile(filepath, d, 0600); err != nil {
		return errors.Join(ErrWriteConfig, err)
	}

	p.fConfig.fMutex.Lock()
	defer p.fConfig.fMutex.Unlock()

	p.fConfig.fFriends = cfg.fFriends
	p.fConfig.FFriends = cfg.FFriends
	return nil
}

func hasDuplicateParticipantKeys(pFriends map[string]layer2.IParticipantKey) bool {
	mapping := make(map[string]struct{}, len(pFriends))
	for _, pKey := range pFriends {
		pStr := pKey.ToString()
		if _, ok := mapping[pStr]; ok {
			return true
		}
		mapping[pStr] = struct{}{}
	}
	return false
}

func formatFriendsKeys(
	pSchemeType scheme.ISchemeType,
	pFriends map[string]layer2.IParticipantKey,
) map[string]string {
	result := make(map[string]string, len(pFriends))
	for name, pKey := range pFriends {
		if pSchemeType == scheme.CSymmetricScheme {
			result[name] = scheme.FormatSymmetricKey(pKey)
			continue
		}
		result[name] = pKey.ToString()
	}
	return result
}
