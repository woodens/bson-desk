package vault

import (
	"context"
	"errors"
	"fmt"

	keyring "github.com/zalando/go-keyring"
)

const keyringService = "BSON Desk"

type KeyringBackend interface {
	Set(service string, user string, password string) error
	Get(service string, user string) (string, error)
	Delete(service string, user string) error
}

type Keyring struct {
	service string
	backend KeyringBackend
}

func NewKeyring() Store {
	return NewKeyringWithBackend(keyringService, systemKeyring{})
}

func NewKeyringWithBackend(service string, backend KeyringBackend) Store {
	return &Keyring{service: service, backend: backend}
}

func (store *Keyring) Set(_ context.Context, key string, value string) error {
	if err := store.backend.Set(store.service, key, value); err != nil {
		return fmt.Errorf("store secret in system credential manager: %w", err)
	}
	return nil
}

func (store *Keyring) Get(_ context.Context, key string) (string, error) {
	value, err := store.backend.Get(store.service, key)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrSecretNotFound
	}
	if err != nil {
		return "", fmt.Errorf("read secret from system credential manager: %w", err)
	}
	return value, nil
}

func (store *Keyring) Delete(_ context.Context, key string) error {
	err := store.backend.Delete(store.service, key)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("delete secret from system credential manager: %w", err)
	}
	return nil
}

type systemKeyring struct{}

func (systemKeyring) Set(service string, user string, password string) error {
	return keyring.Set(service, user, password)
}

func (systemKeyring) Get(service string, user string) (string, error) {
	return keyring.Get(service, user)
}

func (systemKeyring) Delete(service string, user string) error {
	return keyring.Delete(service, user)
}
