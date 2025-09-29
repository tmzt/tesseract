package config

import (
	"time"
)

type SecurityConfig struct {
	// PrivateKeyPath   *string  `json:"private_key_path," yaml:"private_key_path"`
	// PublicKeyPath    *string  `json:"public_key_path," yaml:"public_key_path"`
	// TokenExpiration  int      `json:"token_expiration," yaml:"token_expiration"` // seconds
	// RequireSignature bool     `json:"require_signature," yaml:"require_signature"`
	// AllowedOrigins   []string `json:"allowed_origins," yaml:"allowed_origins"`
	TokenExpiration time.Duration `json:"token_expiration," yaml:"token_expiration"` // seconds
	PrivateECKey    string        `json:"private_ec_key," yaml:"private_ec_key"`
}

type SecurityConfigOperations struct{}

func (sco *SecurityConfigOperations) Validate(config *SecurityConfig) error {
	// if config.TokenExpiration <= 0 {
	// 	return fmt.Errorf("token_expiration must be positive, got %d", config.TokenExpiration)
	// }
	return nil
}

func (sco *SecurityConfigOperations) NewDefaultConfig() *SecurityConfig {
	return &SecurityConfig{
		TokenExpiration: 3600,
		PrivateECKey:    "ABCD1234EFGH5678IJKL9012MNOP3456QRST7890UVWX",
		// RequireSignature: true,
		// AllowedOrigins:   []string{"*"},
	}
}
