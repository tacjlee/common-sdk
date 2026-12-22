package fxutil

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"testing"
	"time"
)

// base64OfPEM wraps DER bytes as PEM of the given type, then base64-encodes the PEM — the
// single-line base64-of-PEM env convention CreateTokenEdDSA / ValidateTokenEdDSA expect.
func base64OfPEM(t *testing.T, pemType string, der []byte) string {
	t.Helper()
	block := pem.EncodeToMemory(&pem.Block{Type: pemType, Bytes: der})
	return base64.StdEncoding.EncodeToString(block)
}

func ed25519KeysB64(t *testing.T) (privB64, pubB64 string) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	privDER, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatalf("marshal pkcs8: %v", err)
	}
	pubDER, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatalf("marshal pkix: %v", err)
	}
	return base64OfPEM(t, "PRIVATE KEY", privDER), base64OfPEM(t, "PUBLIC KEY", pubDER)
}

func TestEdDSATokenRoundTrip(t *testing.T) {
	privB64, pubB64 := ed25519KeysB64(t)

	token, err := CreateTokenEdDSA(time.Hour, "user-123", privB64)
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	sub, err := ValidateTokenEdDSA(token, pubB64)
	if err != nil {
		t.Fatalf("validate token: %v", err)
	}
	if sub != "user-123" {
		t.Fatalf("sub = %v, want user-123", sub)
	}
}

func TestValidateEdDSARejectsWrongKey(t *testing.T) {
	privB64, _ := ed25519KeysB64(t)
	_, otherPubB64 := ed25519KeysB64(t)

	token, err := CreateTokenEdDSA(time.Hour, "user-123", privB64)
	if err != nil {
		t.Fatalf("create token: %v", err)
	}
	if _, err := ValidateTokenEdDSA(token, otherPubB64); err == nil {
		t.Fatal("expected validation to fail against the wrong public key")
	}
}
