package secretservice

import (
	"errors"
	"strings"

	keyring "github.com/zalando/go-keyring"

	"github.com/ExperimentalCoder-linux/TGSearch/internal/auth"
)

const (
	serviceName = "com.experimentalcoder.TGSearch"
	accountName = "gemini-api-key"
)

// Backend is the minimal keyring API needed by Store.
type Backend interface {
	Set(service, account, secret string) error
	Get(service, account string) (string, error)
	Delete(service, account string) error
}

// Store stores the Gemini API key in the user's Secret Service collection.
type Store struct {
	backend Backend
}

// New uses the operating system keyring backend. On Linux this is Secret
// Service over the user's session D-Bus.
func New() *Store {
	return NewWithBackend(systemBackend{})
}

// NewWithBackend allows tests to inject an in-memory keyring implementation.
func NewWithBackend(backend Backend) *Store {
	return &Store{backend: backend}
}

func (s *Store) SaveGeminiKey(key string) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return errors.New("Gemini API key cannot be empty")
	}
	return s.backend.Set(serviceName, accountName, key)
}

func (s *Store) GetGeminiKey() (string, error) {
	key, err := s.backend.Get(serviceName, accountName)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", auth.ErrCredentialNotFound
	}
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(key) == "" {
		return "", auth.ErrCredentialNotFound
	}
	return key, nil
}

// DeleteGeminiKey is idempotent: deleting an already absent key succeeds.
func (s *Store) DeleteGeminiKey() error {
	err := s.backend.Delete(serviceName, accountName)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

type systemBackend struct{}

func (systemBackend) Set(service, account, secret string) error {
	return keyring.Set(service, account, secret)
}

func (systemBackend) Get(service, account string) (string, error) {
	return keyring.Get(service, account)
}

func (systemBackend) Delete(service, account string) error {
	return keyring.Delete(service, account)
}
