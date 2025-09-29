package config

import (
	"log"
	"tesseract/common"
	"time"
)

type SecurityConfigOperations struct{}

// func NewSecurityConfigOperations(keyOps common.KeyOperations) *SecurityConfigOperations {
// 	return &SecurityConfigOperations{
// 		keyOps: keyOps,
// 	}
// }

func (sco *SecurityConfigOperations) Validate(config *common.SecurityConfig) error {
	// if config.TokenExpiration <= 0 {
	// 	return fmt.Errorf("token_expiration must be positive, got %d", config.TokenExpiration)
	// }
	return nil
}

func (sco *SecurityConfigOperations) NewDefaultConfig() *common.SecurityConfig {
	res := &common.SecurityConfig{
		TokenExpiration: 3600 * time.Second,
	}

	key, err := common.GenerateKey()
	if err != nil {
		log.Fatalf("Failed to generate default EC key: %v", err)
	}

	res.PrivateECKey = key

	return res
}
