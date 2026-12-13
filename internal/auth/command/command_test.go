package command

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/ExperimentalCoder-linux/TGSearch/internal/auth"
)

type memoryStore struct {
	key string
	err error
}

func (m *memoryStore) SaveGeminiKey(key string) error {
	if m.err != nil {
		return m.err
	}
	m.key = key
	return nil
}
func (m *memoryStore) GetGeminiKey() (string, error) {
	if m.err != nil {
		return "", m.err
	}
	if m.key == "" {
		return "", auth.ErrCredentialNotFound
	}
	return m.key, nil
}
func (m *memoryStore) DeleteGeminiKey() error {
	if m.err != nil {
		return m.err
	}
	m.key = ""
	return nil
}

func TestSetStoresKeyWithoutPrintingIt(t *testing.T) {
	store := &memoryStore{}
	var output bytes.Buffer
	secret := []byte("private-test-key")

	err := Run([]string{"set"}, store, &output, func() ([]byte, error) {
		return secret, nil
	})
	if err != nil {
		t.Fatalf("Run set: %v", err)
	}
	if store.key != "private-test-key" {
		t.Fatalf("key was not saved: %q", store.key)
	}
	if strings.Contains(output.String(), "private-test-key") {
		t.Fatal("command output leaked the API key")
	}
	for _, value := range secret {
		if value != 0 {
			t.Fatal("input buffer was not wiped")
		}
	}
}

func TestStatusDoesNotRevealSavedKey(t *testing.T) {
	store := &memoryStore{key: "private-test-key"}
	var output bytes.Buffer
	if err := Run([]string{"status"}, store, &output, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "saved in Secret Service") {
		t.Fatalf("unexpected status: %q", output.String())
	}
	if strings.Contains(output.String(), store.key) {
		t.Fatal("status output leaked the API key")
	}
}

func TestRemoveDeletesCredential(t *testing.T) {
	store := &memoryStore{key: "private-test-key"}
	var output bytes.Buffer
	if err := Run([]string{"remove"}, store, &output, nil); err != nil {
		t.Fatal(err)
	}
	if store.key != "" {
		t.Fatal("expected stored key to be removed")
	}
}

func TestStatusHandlesMissingCredential(t *testing.T) {
	var output bytes.Buffer
	err := Run([]string{"status"}, &memoryStore{}, &output, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "No Gemini API key") {
		t.Fatalf("unexpected status: %q", output.String())
	}
}

func TestSetRequiresSecretReader(t *testing.T) {
	err := Run([]string{"set"}, &memoryStore{}, &bytes.Buffer{}, nil)
	if err == nil {
		t.Fatal("expected missing reader error")
	}
}

func TestStoreFailureIsReturned(t *testing.T) {
	store := &memoryStore{err: errors.New("keyring unavailable")}
	err := Run([]string{"set"}, store, &bytes.Buffer{}, func() ([]byte, error) {
		return []byte("private-test-key"), nil
	})
	if err == nil || !strings.Contains(err.Error(), "keyring unavailable") {
		t.Fatalf("expected backend error, got %v", err)
	}
}
