package vault

import (
	"context"
	"errors"
	"testing"

	keyring "github.com/zalando/go-keyring"
)

func TestKeyringStoresAndRetrievesSecret(t *testing.T) {
	t.Parallel()

	backend := &fakeKeyringBackend{secrets: make(map[string]string)}
	store := NewKeyringWithBackend("BSON Desk Test", backend)
	if err := store.Set(context.Background(), "connection:local:password", "secret"); err != nil {
		t.Fatalf("set secret: %v", err)
	}

	secret, err := store.Get(context.Background(), "connection:local:password")
	if err != nil {
		t.Fatalf("get secret: %v", err)
	}
	if secret != "secret" {
		t.Fatalf("secret = %q, want secret", secret)
	}
	if backend.lastService != "BSON Desk Test" || backend.lastUser != "connection:local:password" {
		t.Fatalf("unexpected keyring target: service=%q user=%q", backend.lastService, backend.lastUser)
	}
}

func TestKeyringMapsMissingEntry(t *testing.T) {
	t.Parallel()

	store := NewKeyringWithBackend("BSON Desk Test", &fakeKeyringBackend{getErr: keyring.ErrNotFound})
	_, err := store.Get(context.Background(), "connection:missing:password")
	if !errors.Is(err, ErrSecretNotFound) {
		t.Fatalf("expected ErrSecretNotFound, got %v", err)
	}
}

func TestKeyringDeleteIsIdempotent(t *testing.T) {
	t.Parallel()

	store := NewKeyringWithBackend("BSON Desk Test", &fakeKeyringBackend{deleteErr: keyring.ErrNotFound})
	if err := store.Delete(context.Background(), "connection:missing:password"); err != nil {
		t.Fatalf("delete missing secret: %v", err)
	}
}

type fakeKeyringBackend struct {
	secrets     map[string]string
	getErr      error
	deleteErr   error
	lastService string
	lastUser    string
}

func (backend *fakeKeyringBackend) Set(service string, user string, password string) error {
	backend.lastService = service
	backend.lastUser = user
	if backend.secrets == nil {
		backend.secrets = make(map[string]string)
	}
	backend.secrets[service+"\x00"+user] = password
	return nil
}

func (backend *fakeKeyringBackend) Get(service string, user string) (string, error) {
	backend.lastService = service
	backend.lastUser = user
	if backend.getErr != nil {
		return "", backend.getErr
	}
	secret, ok := backend.secrets[service+"\x00"+user]
	if !ok {
		return "", keyring.ErrNotFound
	}
	return secret, nil
}

func (backend *fakeKeyringBackend) Delete(service string, user string) error {
	backend.lastService = service
	backend.lastUser = user
	if backend.deleteErr != nil {
		return backend.deleteErr
	}
	delete(backend.secrets, service+"\x00"+user)
	return nil
}
