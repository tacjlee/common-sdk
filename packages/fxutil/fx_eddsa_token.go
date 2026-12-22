package fxutil

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt"
)

// EdDSA (Ed25519) token functions — the siblings of the RSA CreateToken / ValidateToken in fxtoken.go.
// They take the same single-line base64-of-PEM keys (the convention cmsx uses for keys carried in
// environment variables) and produce the same {sub, exp, iat, nbf} claim shape, so a caller switches
// algorithms by calling the EdDSA function instead of the RSA one. The RSA functions are left untouched.

// CreateTokenEdDSA signs an EdDSA JWT whose "sub" claim is payload, with exp/iat/nbf derived from ttl.
// privateKey is a base64-encoded PKCS#8 PEM Ed25519 private key. Sibling of fxutil.CreateToken.
func CreateTokenEdDSA(ttl time.Duration, payload any, privateKey string) (string, error) {
	return createTokenEdDSA(ttl, payload, privateKey, nil)
}

// CreateTokenEdDSAWithClaims is CreateTokenEdDSA plus caller-supplied extra top-level claims, merged
// alongside the standard sub/exp/iat/nbf — e.g. map[string]any{"roles": []string{"customer"},
// "email": "x@y.z"}. It is a generic escape hatch: the caller decides the claim keys and values. The
// standard claims stay authoritative, so an extra claim named sub/exp/iat/nbf is ignored. A nil or
// empty map makes this identical to CreateTokenEdDSA.
func CreateTokenEdDSAWithClaims(ttl time.Duration, payload any, privateKey string, extraClaims map[string]any) (string, error) {
	return createTokenEdDSA(ttl, payload, privateKey, extraClaims)
}

func createTokenEdDSA(ttl time.Duration, payload any, privateKey string, extraClaims map[string]any) (string, error) {
	decodedPrivateKey, err := base64.StdEncoding.DecodeString(privateKey)
	if err != nil {
		return "", fmt.Errorf("could not decode key: %w", err)
	}
	key, err := parseEd25519PrivateKeyPEM(decodedPrivateKey)
	if err != nil {
		return "", fmt.Errorf("create: parse key: %w", err)
	}

	// Caller-supplied claims go in first; the standard claims below overwrite any collisions so they
	// always reflect this call's payload and ttl.
	claims := make(jwt.MapClaims, len(extraClaims)+4)
	for k, v := range extraClaims {
		claims[k] = v
	}

	now := time.Now().UTC()
	claims["sub"] = payload
	claims["exp"] = now.Add(ttl).Unix()
	claims["iat"] = now.Unix()
	claims["nbf"] = now.Unix()

	token, err := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims).SignedString(key)
	if err != nil {
		return "", fmt.Errorf("create: sign token: %w", err)
	}

	return token, nil
}

// ValidateTokenEdDSA verifies an EdDSA JWT against a base64-encoded PKIX PEM Ed25519 public key and
// returns its "sub" claim. Sibling of fxutil.ValidateToken — same (any, error) shape.
func ValidateTokenEdDSA(token string, publicKey string) (any, error) {
	decodedPublicKey, err := base64.StdEncoding.DecodeString(publicKey)
	if err != nil {
		return nil, fmt.Errorf("could not decode: %w", err)
	}

	key, err := parseEd25519PublicKeyPEM(decodedPublicKey)
	if err != nil {
		return "", fmt.Errorf("validate: parse key: %w", err)
	}

	parsedToken, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodEd25519); !ok {
			return nil, fmt.Errorf("unexpected method: %s", t.Header["alg"])
		}
		return key, nil
	})

	if err != nil {
		return nil, fmt.Errorf("validate: %w", err)
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok || !parsedToken.Valid {
		return nil, fmt.Errorf("validate: invalid token")
	}

	return claims["sub"], nil
}

// parseEd25519PrivateKeyPEM parses PKCS#8 PEM bytes into an Ed25519 private key — the EdDSA counterpart
// to jwt.ParseRSAPrivateKeyFromPEM.
func parseEd25519PrivateKeyPEM(pemBytes []byte) (ed25519.PrivateKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, fmt.Errorf("not a PEM block")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	key, ok := parsed.(ed25519.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("not an Ed25519 private key")
	}
	return key, nil
}

// parseEd25519PublicKeyPEM parses PKIX PEM bytes into an Ed25519 public key — the EdDSA counterpart to
// jwt.ParseRSAPublicKeyFromPEM.
func parseEd25519PublicKeyPEM(pemBytes []byte) (ed25519.PublicKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, fmt.Errorf("not a PEM block")
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	key, ok := parsed.(ed25519.PublicKey)
	if !ok {
		return nil, fmt.Errorf("not an Ed25519 public key")
	}
	return key, nil
}
