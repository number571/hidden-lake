package scheme

import (
	"fmt"
	"strings"

	"github.com/number571/go-peer/pkg/crypto/asymmetric"
	"github.com/number571/go-peer/pkg/crypto/keybuilder"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer2"
	"github.com/number571/go-peer/pkg/crypto/symmetric"
	"github.com/number571/go-peer/pkg/encoding"

	hlk_settings "github.com/number571/hidden-lake/internal/kernel/pkg/settings"
)

var (
	_ IParticipantKey = &sParticipantKey{}
)

type sParticipantKey struct {
	fSchemeType     ISchemeType
	fParticipantKey layer2.IParticipantKey
}

func NewParticipantKey(pSchemeType ISchemeType, pParticipantKey layer2.IParticipantKey) IParticipantKey {
	if pSchemeType == CSymmetricScheme && len(pParticipantKey.ToBytes()) != symmetric.CCipherKeySize {
		return nil
	}
	return &sParticipantKey{
		fSchemeType:     pSchemeType,
		fParticipantKey: pParticipantKey,
	}
}

func LoadParticipantKey(pSchemeType ISchemeType, pFriendKey string) IParticipantKey {
	var k layer2.IParticipantKey
	switch pSchemeType {
	case CHybridScheme:
		k = asymmetric.LoadPubKey(pFriendKey)
	case CSymmetricScheme:
		sk, ok := parseSymmetricKey(pFriendKey)
		if !ok {
			break
		}
		k = symmetric.NewCipher(sk)
	}
	if k == nil {
		return nil
	}
	return NewParticipantKey(pSchemeType, k)
}

func (p *sParticipantKey) GetOriginal() layer2.IParticipantKey {
	return p.fParticipantKey
}

func (p *sParticipantKey) GetSchemeType() ISchemeType {
	return p.fSchemeType
}

func (p *sParticipantKey) ToBytes() []byte {
	return p.fParticipantKey.ToBytes()
}

func (p *sParticipantKey) ToString() string {
	if p.fSchemeType == CHybridScheme {
		return p.fParticipantKey.ToString()
	}
	return fmt.Sprintf("SymKey{%X}", p.fParticipantKey.ToBytes())
}

func parseSymmetricKey(pFriendKey string) ([]byte, bool) {
	friendKey := strings.TrimSpace(pFriendKey)

	if strings.HasPrefix(friendKey, "SymKey{") {
		if !strings.HasSuffix(friendKey, "}") {
			return nil, false
		}
		friendKey = strings.TrimPrefix(friendKey, "SymKey{")
		friendKey = strings.TrimSuffix(friendKey, "}")
		key := encoding.HexDecode(friendKey)
		return key, len(key) == symmetric.CCipherKeySize
	}

	keyBuilder := keybuilder.NewKeyBuilder(keybuilder.PBKDF2).
		WithIters(1 << 20).
		WithSalt([]byte(hlk_settings.CAppFullName))

	return keyBuilder.Build([]byte(friendKey), symmetric.CCipherKeySize), true
}
