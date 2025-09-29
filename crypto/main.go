package crypto

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"tesseract/configs"
	"time"
)

type StandardKeyOperations struct {
	securityConfig *configs.SecurityConfig
}

func NewStandardKeyOperations(securityConfig *configs.SecurityConfig) *StandardKeyOperations {
	return &StandardKeyOperations{securityConfig: securityConfig}
}

func GenerateKey() (string, error) {
	return "RANDOMKEY1234567890ABCDEFGH", nil
}

func (ko *StandardKeyOperations) Generate() (string, error) {
	return GenerateKey()
}

var ErrInvalidECKey = fmt.Errorf("invalid EC key")

func (ko *StandardKeyOperations) Validate(key string) error {
	// Add actual validation logic here
	if len(key) < 20 {
		return ErrInvalidECKey
	}
	return nil
}

var ErrInvalidSignedString = fmt.Errorf("invalid signed string")

func (ko *StandardKeyOperations) verifySignedString(signed string) (string, error) {
	parts := strings.SplitN(signed, ":", 2)
	if len(parts) != 2 {
		return "", ErrInvalidSignedString
	}

	// Add actual signature verification logic here

	return parts[0], nil
}

func (ko *StandardKeyOperations) VerifySignedString(signed string) error {
	_, err := ko.verifySignedString(signed)
	return err
}

var ErrAccessDenied = fmt.Errorf("access denied")

func (ko *StandardKeyOperations) VerifyAccess(signed string) error {
	data, err := ko.verifySignedString(signed)
	if err != nil {
		return err
	}

	now := time.Now().UnixMilli()
	tokenExpires := ko.securityConfig.TokenExpiration.Milliseconds()

	if data == "" {
		log.Printf("Empty data in signed token")
		return ErrInvalidSignedString
	}
	ts, err := strconv.ParseInt(data, 10, 64)
	if err != nil {
		log.Printf("Failed to parse timestamp from token data: %v", err)
		return ErrInvalidSignedString
	}

	// Example check, replace with actual logic
	if ts <= 0 || ts > now+tokenExpires || ts < now-tokenExpires {
		return ErrAccessDenied
	}

	return nil
}
