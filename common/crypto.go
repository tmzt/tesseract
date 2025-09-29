package common

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	_ KeyOperations = (*StandardKeyOperations)(nil)
)

type StandardKeyOperations struct {
	securityConfig *SecurityConfig
}

func NewStandardKeyOperations(securityConfig *SecurityConfig) *StandardKeyOperations {
	return &StandardKeyOperations{securityConfig: securityConfig}
}

func GenerateKey() (string, error) {
	// Generate a new EC private key
	privKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", err
	}
	// Marshal the private key to PEM format
	privKeyBytes, err := x509.MarshalECPrivateKey(privKey)
	if err != nil {
		return "", err
	}
	privKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "EC PRIVATE KEY",
		Bytes: privKeyBytes,
	})
	return string(privKeyPEM), nil
}

func (ko *StandardKeyOperations) GenerateKey() (string, error) {
	return GenerateKey()
}

func (ko *StandardKeyOperations) ValidateKey(key string) error {
	_, err := parseECPrivateKey(key)
	return err
}

func (ko *StandardKeyOperations) GenerateToken() (string, error) {
	// Generate a JWT signed with the EC private key
	privKey, err := parseECPrivateKey(ko.securityConfig.PrivateECKey)
	if err != nil {
		return "", err
	}

	claims := jwt.MapClaims{
		"exp": time.Now().Add(ko.securityConfig.TokenExpiration).Unix(),
		"iat": time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	signed, err := token.SignedString(privKey)
	if err != nil {
		return "", err
	}
	return signed, nil
}

var ErrInvalidECKey = fmt.Errorf("invalid EC key")
var ErrInvalidToken = fmt.Errorf("invalid token")

func (ko *StandardKeyOperations) verifyToken(signed string) (jwt.MapClaims, error) {
	pubKey, err := getECPublicKeyFromPrivate(ko.securityConfig.PrivateECKey)
	if err != nil {
		return nil, ErrInvalidECKey
	}
	token, err := jwt.Parse(signed, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodECDSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return pubKey, nil
	})
	if err != nil {
		return nil, ErrInvalidToken
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, ErrInvalidToken
}

var ErrAccessDenied = fmt.Errorf("access denied")

func (ko *StandardKeyOperations) VerifyToken(signed string) error {
	claims, err := ko.verifyToken(signed)
	if err != nil {
		return err
	}
	exp, ok := claims["exp"].(float64)
	if !ok {
		return ErrAccessDenied
	}
	if int64(exp) < time.Now().Unix() {
		return ErrAccessDenied
	}
	return nil
}

// parseECPrivateKey parses a PEM encoded EC private key
func parseECPrivateKey(pemStr string) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, errors.New("failed to parse PEM block containing the key")
	}
	key, err := x509.ParseECPrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	return key, nil
}

// getECPublicKeyFromPrivate extracts the public key from a PEM encoded EC private key
func getECPublicKeyFromPrivate(pemStr string) (*ecdsa.PublicKey, error) {
	priv, err := parseECPrivateKey(pemStr)
	if err != nil {
		return nil, err
	}
	return &priv.PublicKey, nil
}
