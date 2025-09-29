package common

type KeyOperations interface {
	Generate() (string, error)
	Validate(key string) error
	VerifySignedString(signed string) error
	VerifyAccess(signed string) error
}
