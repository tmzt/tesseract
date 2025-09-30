package common

import "time"

type SecretsConfig struct {
	TokenExpiration time.Duration `json:"token_expiration" yaml:"token_expiration"`
	PrivateECKey    string        `json:"private_ec_key" yaml:"private_ec_key"`
}
