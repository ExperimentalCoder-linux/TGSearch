package auth

import "errors"

// ErrCredentialNotFound is returned when no Gemini key is saved locally.
var ErrCredentialNotFound = errors.New("Gemini API key is not stored")

// Store persists provider credentials in an operating-system credential vault.
type Store interface {
	SaveGeminiKey(key string) error
	GetGeminiKey() (string, error)
	DeleteGeminiKey() error
}
