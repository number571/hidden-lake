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

func LoadParticipantKey(pSchemeType ISchemeType, pFriendKey string) (layer2.IParticipantKey, bool) {
	var k layer2.IParticipantKey
	switch pSchemeType {
	case CHybridScheme:
		k = asymmetric.LoadPubKey(pFriendKey)
	case CSymmetricScheme:
		sk, ok := parseSymmetricKey(pFriendKey)
		if !ok {
			return k, false
		}
		k = symmetric.NewCipherGCM(sk)
	}
	return k, k != nil
}

func FormatParticipantKey(pSchemeType ISchemeType, pFriendKey layer2.IParticipantKey) (string, bool) {
	switch pSchemeType {
	case CHybridScheme:
		return pFriendKey.ToString(), true
	case CSymmetricScheme:
		return fmt.Sprintf("SymKey{%X}", pFriendKey.ToBytes()), true
	}
	return "", false
}

func parseSymmetricKey(pFriendKey string) ([]byte, bool) {
	friendKey := strings.TrimSpace(pFriendKey)
	if strings.HasPrefix(friendKey, "PubKey{") {
		return nil, false // not allowed
	}

	if strings.HasPrefix(friendKey, "SymKey{") {
		if !strings.HasSuffix(friendKey, "}") {
			return nil, false
		}
		friendKey = strings.TrimPrefix(friendKey, "SymKey{")
		friendKey = strings.TrimSuffix(friendKey, "}")
		key := encoding.HexDecode(friendKey)
		return key, key != nil
	}

	keyBuilder := keybuilder.NewKeyBuilder(0, []byte(hlk_settings.CAppFullName))
	return keyBuilder.Build(friendKey, symmetric.CCipherKeySize), true
}
