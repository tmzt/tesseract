package config

type SecurityConfig struct {
	PrivateKeyPath   *string  `json:"private_key_path," yaml:"private_key_path"`
	PublicKeyPath    *string  `json:"public_key_path," yaml:"public_key_path"`
	TokenExpiration  int      `json:"token_expiration," yaml:"token_expiration"` // seconds
	RequireSignature bool     `json:"require_signature," yaml:"require_signature"`
	AllowedOrigins   []string `json:"allowed_origins," yaml:"allowed_origins"`
}
