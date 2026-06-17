package vault

import (
	"context"
	"errors"
	"testing"
)

func TestMemoryVaultStoresGetsAndDeletesSecret(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store := NewMemory()

	if err := store.Set(ctx, "connection:local:uri", "mongodb://user:secret@localhost:27017"); err != nil {
		t.Fatalf("set secret: %v", err)
	}

	secret, err := store.Get(ctx, "connection:local:uri")
	if err != nil {
		t.Fatalf("get secret: %v", err)
	}

	if secret != "mongodb://user:secret@localhost:27017" {
		t.Fatalf("unexpected secret %q", secret)
	}

	if err := store.Delete(ctx, "connection:local:uri"); err != nil {
		t.Fatalf("delete secret: %v", err)
	}

	if _, err := store.Get(ctx, "connection:local:uri"); !errors.Is(err, ErrSecretNotFound) {
		t.Fatalf("expected ErrSecretNotFound after delete, got %v", err)
	}
}

func TestMemoryVaultMissingSecretReturnsTypedError(t *testing.T) {
	t.Parallel()

	_, err := NewMemory().Get(context.Background(), "missing")
	if !errors.Is(err, ErrSecretNotFound) {
		t.Fatalf("expected ErrSecretNotFound, got %v", err)
	}
}

func TestRedactSecretNeverReturnsSecretValue(t *testing.T) {
	t.Parallel()

	redacted := RedactSecret("mongodb://user:secret@localhost:27017")
	if redacted == "mongodb://user:secret@localhost:27017" {
		t.Fatal("redacted secret matched original")
	}

	if redacted != SecretPlaceholder {
		t.Fatalf("unexpected redacted value %q", redacted)
	}
}
