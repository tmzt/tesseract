package common

type KeyOperations interface {
	GenerateKey() (string, error)
	GenerateToken() (string, error)
	ValidateKey(key string) error
	VerifyToken(signed string) error
}
