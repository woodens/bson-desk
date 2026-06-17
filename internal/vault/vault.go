package vault

import (
	"context"
	"errors"
	"sync"
)

const SecretPlaceholder = "<secret>"

var ErrSecretNotFound = errors.New("secret not found")

type Store interface {
	Set(ctx context.Context, key string, value string) error
	Get(ctx context.Context, key string) (string, error)
	Delete(ctx context.Context, key string) error
}

type Memory struct {
	mu      sync.RWMutex
	secrets map[string]string
}

func NewMemory() *Memory {
	return &Memory{
		secrets: make(map[string]string),
	}
}

func (store *Memory) Set(_ context.Context, key string, value string) error {
	store.mu.Lock()
	defer store.mu.Unlock()

	store.secrets[key] = value
	return nil
}

func (store *Memory) Get(_ context.Context, key string) (string, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()

	value, ok := store.secrets[key]
	if !ok {
		return "", ErrSecretNotFound
	}

	return value, nil
}

func (store *Memory) Delete(_ context.Context, key string) error {
	store.mu.Lock()
	defer store.mu.Unlock()

	delete(store.secrets, key)
	return nil
}

func RedactSecret(value string) string {
	if value == "" {
		return ""
	}

	return SecretPlaceholder
}
