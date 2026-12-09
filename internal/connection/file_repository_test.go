package connection

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMemoryRepositoryReturnsSortedDefensiveCopies(t *testing.T) {
	t.Parallel()

	repository := NewMemoryRepository()
	connections := []SavedConnection{
		{ID: "beta", Name: "Beta"},
		{ID: "alpha-2", Name: "Alpha"},
		{ID: "alpha-1", Name: "Alpha"},
	}
	for _, connection := range connections {
		if err := repository.Save(context.Background(), connection); err != nil {
			t.Fatalf("save connection: %v", err)
		}
	}

	listed, err := repository.List(context.Background())
	if err != nil {
		t.Fatalf("list connections: %v", err)
	}
	if len(listed) != 3 || listed[0].ID != "alpha-1" || listed[1].ID != "alpha-2" || listed[2].ID != "beta" {
		t.Fatalf("connections are not sorted by name and id: %#v", listed)
	}

	listed[0].Name = "Changed"
	stored, err := repository.Get(context.Background(), "alpha-1")
	if err != nil {
		t.Fatalf("get connection: %v", err)
	}
	if stored.Name != "Alpha" {
		t.Fatalf("repository returned mutable state: %#v", stored)
	}

	if err := repository.Delete(context.Background(), "alpha-1"); err != nil {
		t.Fatalf("delete connection: %v", err)
	}
	if err := repository.Delete(context.Background(), "alpha-1"); err != nil {
		t.Fatalf("delete missing connection: %v", err)
	}
	if _, err := repository.Get(context.Background(), "alpha-1"); !errors.Is(err, ErrConnectionNotFound) {
		t.Fatalf("expected ErrConnectionNotFound, got %v", err)
	}
}

func TestFileRepositoryPersistsAcrossInstances(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "private", "connections.json")
	repository, err := NewFileRepository(path)
	if err != nil {
		t.Fatalf("create repository: %v", err)
	}

	connections := []SavedConnection{
		{ID: "beta", Name: "Beta", CreatedAt: "created-beta", UpdatedAt: "updated-beta"},
		{ID: "alpha-2", Name: "Alpha", CreatedAt: "created-alpha-2", UpdatedAt: "updated-alpha-2"},
		{ID: "alpha-1", Name: "Alpha", CreatedAt: "created-alpha-1", UpdatedAt: "updated-alpha-1"},
	}
	for _, connection := range connections {
		if err := repository.Save(context.Background(), connection); err != nil {
			t.Fatalf("save connection: %v", err)
		}
	}

	fresh, err := NewFileRepository(path)
	if err != nil {
		t.Fatalf("reload repository: %v", err)
	}
	listed, err := fresh.List(context.Background())
	if err != nil {
		t.Fatalf("list reloaded connections: %v", err)
	}
	if len(listed) != 3 || listed[0].ID != "alpha-1" || listed[1].ID != "alpha-2" || listed[2].ID != "beta" {
		t.Fatalf("unexpected reloaded connections: %#v", listed)
	}
	if listed[0].CreatedAt != "created-alpha-1" || listed[0].UpdatedAt != "updated-alpha-1" {
		t.Fatalf("timestamps were not persisted: %#v", listed[0])
	}

	if err := fresh.Delete(context.Background(), "alpha-1"); err != nil {
		t.Fatalf("delete connection: %v", err)
	}
	afterDelete, err := NewFileRepository(path)
	if err != nil {
		t.Fatalf("reload repository after delete: %v", err)
	}
	if _, err := afterDelete.Get(context.Background(), "alpha-1"); !errors.Is(err, ErrConnectionNotFound) {
		t.Fatalf("deleted connection was persisted: %v", err)
	}

	directoryInfo, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatalf("stat repository directory: %v", err)
	}
	if directoryInfo.Mode().Perm() != 0o700 {
		t.Fatalf("repository directory mode = %o, want 700", directoryInfo.Mode().Perm())
	}
	fileInfo, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat repository file: %v", err)
	}
	if fileInfo.Mode().Perm() != 0o600 {
		t.Fatalf("repository file mode = %o, want 600", fileInfo.Mode().Perm())
	}

	assertNoTemporaryFile(t, path)
}

func TestFileRepositoryRejectsCorruptMetadataWithoutChangingIt(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "connections.json")
	original := []byte("{not valid json\x00\n")
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatalf("write corrupt metadata: %v", err)
	}

	if _, err := NewFileRepository(path); err == nil || !strings.Contains(err.Error(), "load connection metadata") {
		t.Fatalf("expected metadata load error, got %v", err)
	}

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read corrupt metadata: %v", err)
	}
	if !bytes.Equal(after, original) {
		t.Fatalf("corrupt metadata changed: got %q, want %q", after, original)
	}
	assertNoTemporaryFile(t, path)
}

func assertNoTemporaryFile(t *testing.T, path string) {
	t.Helper()

	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatalf("read repository directory: %v", err)
	}
	for _, entry := range entries {
		if strings.Contains(entry.Name(), ".tmp") {
			t.Fatalf("temporary file was left behind: %s", entry.Name())
		}
	}
}
