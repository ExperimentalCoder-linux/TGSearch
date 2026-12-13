package secretservice

import (
	"errors"
	"testing"

	keyring "github.com/zalando/go-keyring"

	"github.com/ExperimentalCoder-linux/TGSearch/internal/auth"
)

type memoryBackend struct {
	values map[string]string
	err    error
}

func newMemoryBackend() *memoryBackend {
	return &memoryBackend{values: make(map[string]string)}
}

func (m *memoryBackend) Set(service, account, secret string) error {
	if m.err != nil {
		return m.err
	}
	m.values[service+"/"+account] = secret
	return nil
}

func (m *memoryBackend) Get(service, account string) (string, error) {
	if m.err != nil {
		return "", m.err
	}
	value, ok := m.values[service+"/"+account]
	if !ok {
		return "", keyring.ErrNotFound
	}
	return value, nil
}

func (m *memoryBackend) Delete(service, account string) error {
	if m.err != nil {
		return m.err
	}
	key := service + "/" + account
	if _, ok := m.values[key]; !ok {
		return keyring.ErrNotFound
	}
	delete(m.values, key)
	return nil
}

func TestStoreSavesAndRetrievesGeminiKey(t *testing.T) {
	backend := newMemoryBackend()
	store := NewWithBackend(backend)

	if err := store.SaveGeminiKey("  test-key  "); err != nil {
		t.Fatalf("SaveGeminiKey: %v", err)
	}
	got, err := store.GetGeminiKey()
	if err != nil {
		t.Fatalf("GetGeminiKey: %v", err)
	}
	if got != "test-key" {
		t.Fatalf("expected trimmed key, got %q", got)
	}
	if len(backend.values) != 1 {
		t.Fatalf("expected one stored secret, got %d", len(backend.values))
	}
}

func TestStoreReportsMissingKey(t *testing.T) {
	store := NewWithBackend(newMemoryBackend())
	_, err := store.GetGeminiKey()
	if !errors.Is(err, auth.ErrCredentialNotFound) {
		t.Fatalf("expected ErrCredentialNotFound, got %v", err)
	}
}

func TestStoreRejectsEmptyKey(t *testing.T) {
	store := NewWithBackend(newMemoryBackend())
	if err := store.SaveGeminiKey("  "); err == nil {
		t.Fatal("expected empty key to be rejected")
	}
}

func TestStoreDeleteIsIdempotent(t *testing.T) {
	store := NewWithBackend(newMemoryBackend())
	if err := store.DeleteGeminiKey(); err != nil {
		t.Fatalf("deleting absent key should succeed: %v", err)
	}
	if err := store.SaveGeminiKey("test-key"); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteGeminiKey(); err != nil {
		t.Fatal(err)
	}
	_, err := store.GetGeminiKey()
	if !errors.Is(err, auth.ErrCredentialNotFound) {
		t.Fatalf("expected key to be absent, got %v", err)
	}
}

func TestStoreDoesNotHideBackendFailure(t *testing.T) {
	backend := newMemoryBackend()
	backend.err = errors.New("backend unavailable")
	store := NewWithBackend(backend)

	if err := store.SaveGeminiKey("test-key"); err == nil {
		t.Fatal("expected backend failure to propagate")
	}
}
