package config

import (
	"log"
	"tesseract/configs"
	"tesseract/crypto"
	"time"
)

type SecurityConfigOperations struct{}

// func NewSecurityConfigOperations(keyOps common.KeyOperations) *SecurityConfigOperations {
// 	return &SecurityConfigOperations{
// 		keyOps: keyOps,
// 	}
// }

func (sco *SecurityConfigOperations) Validate(config *configs.SecurityConfig) error {
	// if config.TokenExpiration <= 0 {
	// 	return fmt.Errorf("token_expiration must be positive, got %d", config.TokenExpiration)
	// }
	return nil
}

func (sco *SecurityConfigOperations) NewDefaultConfig() *configs.SecurityConfig {
	res := &configs.SecurityConfig{
		TokenExpiration: 3600 * time.Second,
	}

	key, err := crypto.GenerateKey()
	if err != nil {
		log.Fatalf("Failed to generate default EC key: %v", err)
	}

	res.PrivateECKey = key

	return res
}
