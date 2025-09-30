package config

import (
	"log"
	"tesseract/common"
	"time"
)

type SecretsConfigOperations struct{}

// func NewSecretsConfigOperations(keyOps common.KeyOperations) *SecretsConfigOperations {
// 	return &SecretsConfigOperations{
// 		keyOps: keyOps,
// 	}
// }

func (sco *SecretsConfigOperations) Validate(config *common.SecretsConfig) error {
	// if config.TokenExpiration <= 0 {
	// 	return fmt.Errorf("token_expiration must be positive, got %d", config.TokenExpiration)
	// }
	return nil
}

func (sco *SecretsConfigOperations) NewDefaultConfig() *common.SecretsConfig {
	res := &common.SecretsConfig{
		TokenExpiration: 3600 * time.Second,
	}

	key, err := common.GenerateKey()
	if err != nil {
		log.Fatalf("Failed to generate default EC key: %v", err)
	}

	res.PrivateECKey = key

	return res
}
