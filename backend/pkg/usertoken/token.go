package usertoken

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const issuer = "parity-identity"

type Claims struct {
	jwt.RegisteredClaims
	AgeVerified bool `json:"age_verified"`
}

type Signer struct {
	key ed25519.PrivateKey
	ttl time.Duration
}

type Verifier struct {
	pub ed25519.PublicKey
}

func LoadSigner(path string, ttl time.Duration) (*Signer, error) {
	key, err := loadPrivateKey(path)
	if err != nil {
		return nil, err
	}
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return &Signer{key: key, ttl: ttl}, nil
}

func LoadVerifier(path string) (*Verifier, error) {
	pub, err := loadPublicKey(path)
	if err != nil {
		return nil, err
	}
	return &Verifier{pub: pub}, nil
}

func LoadVerifierFromPrivate(path string) (*Verifier, error) {
	key, err := loadPrivateKey(path)
	if err != nil {
		return nil, err
	}
	return &Verifier{pub: key.Public().(ed25519.PublicKey)}, nil
}

func (s *Signer) Mint(userID string, ageVerified bool) (string, time.Time, error) {
	exp := time.Now().Add(s.ttl)
	claims := Claims{
		AgeVerified: ageVerified,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   userID,
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	raw, err := tok.SignedString(s.key)
	return raw, exp, err
}

func (v *Verifier) Parse(accessToken string) (userID string, ageVerified bool, err error) {
	parsed, err := jwt.ParseWithClaims(accessToken, &Claims{}, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodEdDSA {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return v.pub, nil
	})
	if err != nil {
		return "", false, err
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid {
		return "", false, fmt.Errorf("invalid token")
	}
	if claims.Issuer != issuer {
		return "", false, fmt.Errorf("invalid issuer")
	}
	return claims.Subject, claims.AgeVerified, nil
}

func loadPrivateKey(path string) (ed25519.PrivateKey, error) {
	if path == "" {
		return nil, fmt.Errorf("empty key path")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("invalid PEM")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	ed, ok := key.(ed25519.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("expected ed25519 private key")
	}
	return ed, nil
}

func loadPublicKey(path string) (ed25519.PublicKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("invalid PEM")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	ed, ok := pub.(ed25519.PublicKey)
	if !ok {
		return nil, fmt.Errorf("expected ed25519 public key")
	}
	return ed, nil
}
