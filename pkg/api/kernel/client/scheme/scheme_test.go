package scheme

import (
	"bytes"
	"strings"
	"testing"

	"github.com/number571/go-peer/pkg/crypto/asymmetric"
	"github.com/number571/go-peer/pkg/crypto/symmetric"
)

func TestSchemeType(t *testing.T) {
	t.Parallel()

	if GetCryptoSchemeType("") != CSymmetricScheme {
		t.Fatal("expected CSymmetricScheme for empty string")
	}
	if GetCryptoSchemeType("hybrid") != CHybridScheme {
		t.Fatal("expected CHybridScheme for 'hybrid'")
	}
	if GetCryptoSchemeType("symmetric") != CSymmetricScheme {
		t.Fatal("expected CSymmetricScheme for 'symmetric'")
	}
	if GetCryptoSchemeType("unknown") != CUnknownScheme {
		t.Fatal("expected CUnknownScheme for 'unknown'")
	}

	if CHybridScheme.String() != "hybrid" { //nolint:goconst
		t.Fatal("CHybridScheme.String() != 'hybrid'")
	}
	if CSymmetricScheme.String() != "symmetric" { //nolint:goconst
		t.Fatal("CSymmetricScheme.String() != 'symmetric'")
	}
	if CUnknownScheme.String() != "<nil>" {
		t.Fatal("CUnknownScheme.String() != '<nil>'")
	}
}

func TestHybridParticipantKey(t *testing.T) {
	t.Parallel()

	pubKey := asymmetric.NewPrivKey().GetPubKey()
	pKey := LoadParticipantKey(CHybridScheme, pubKey.ToString())
	if pKey == nil {
		t.Fatal("failed to load valid hybrid participant key")
	}

	if pKey.GetSchemeType() != CHybridScheme {
		t.Fatal("scheme type != CHybridScheme")
	}
	if pKey.GetOriginal().ToString() != pubKey.ToString() {
		t.Fatal("original key mismatch")
	}
	if !bytes.Equal(pKey.ToBytes(), pubKey.ToBytes()) {
		t.Fatal("bytes mismatch")
	}
	if pKey.ToString() != pubKey.ToString() {
		t.Fatal("string mismatch")
	}

	if LoadParticipantKey(CHybridScheme, "invalid-pub-key") != nil {
		t.Fatal("expected nil for invalid hybrid key")
	}
	if LoadParticipantKey(CUnknownScheme, pubKey.ToString()) != nil {
		t.Fatal("expected nil for unknown scheme")
	}
}

func TestSymmetricParticipantKey(t *testing.T) {
	t.Parallel()

	// 1. Загрузка из парольной фразы (через keybuilder)
	pKeyFromPass := LoadParticipantKey(CSymmetricScheme, "secret-passphrase")
	if pKeyFromPass == nil {
		t.Fatal("failed to load symmetric key from passphrase")
	}
	if pKeyFromPass.GetSchemeType() != CSymmetricScheme {
		t.Fatal("scheme type != CSymmetricScheme")
	}
	if len(pKeyFromPass.ToBytes()) != symmetric.CCipherKeySize {
		t.Fatal("invalid symmetric key size")
	}

	strKey := pKeyFromPass.ToString()
	if !strings.HasPrefix(strKey, "SymKey{") || !strings.HasSuffix(strKey, "}") {
		t.Fatalf("unexpected symmetric key string format: %s", strKey)
	}

	// 2. Загрузка из валидного формата SymKey{HEX}
	pKeyFromHex := LoadParticipantKey(CSymmetricScheme, strKey)
	if pKeyFromHex == nil {
		t.Fatal("failed to load symmetric key from SymKey{...}")
	}
	if !bytes.Equal(pKeyFromPass.ToBytes(), pKeyFromHex.ToBytes()) {
		t.Fatal("keys loaded from passphrase and SymKey{...} do not match")
	}

	// 3. Ошибки валидации SymKey{...}
	if LoadParticipantKey(CSymmetricScheme, "SymKey{001122") != nil {
		t.Fatal("expected nil when closing brace is missing")
	}
	if LoadParticipantKey(CSymmetricScheme, "SymKey{001122}") != nil {
		t.Fatal("expected nil for invalid hex key length")
	}
	if LoadParticipantKey(CSymmetricScheme, "SymKey{ZZZZ}") != nil {
		t.Fatal("expected nil for non-hex characters")
	}

	// 4. Прямой вызов NewParticipantKey для CSymmetricScheme с не-nil ключом неверной длины
	wrongLenKey := asymmetric.NewPrivKey().GetPubKey()
	if NewParticipantKey(CSymmetricScheme, wrongLenKey) != nil {
		t.Fatal("expected nil from NewParticipantKey with invalid symmetric key length")
	}
}
