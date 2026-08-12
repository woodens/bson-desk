package history

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestMemoryRepositoryKeepsNewestFiftyEntries(t *testing.T) {
	t.Parallel()

	repository := NewMemoryRepository()
	for index := 0; index < 51; index++ {
		if err := repository.Append(context.Background(), Entry{ID: strconv.Itoa(index)}); err != nil {
			t.Fatalf("append entry: %v", err)
		}
	}
	entries, err := repository.List(context.Background())
	if err != nil {
		t.Fatalf("list entries: %v", err)
	}
	if len(entries) != 50 || entries[0].ID != "50" || entries[49].ID != "1" {
		t.Fatalf("unexpected bounded history: %#v", entries)
	}
	entries[0].Filter = "changed"
	again, _ := repository.List(context.Background())
	if again[0].Filter == "changed" {
		t.Fatal("history list returned mutable repository state")
	}
}

func TestFileRepositoryPersistsHistoryWithoutSecrets(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "profile", "query-history.json")
	repository, err := NewFileRepository(path)
	if err != nil {
		t.Fatalf("create history repository: %v", err)
	}
	entry := Entry{
		ID: "query-1", ConnectionID: "local", Database: "db", Collection: "items",
		Filter: `{"active":true}`, Sort: `{"createdAt":-1}`, Projection: `{"name":1}`,
		Skip: 0, Limit: 25, ExecutedAt: "2026-08-12T12:00:00Z", DurationMilliseconds: 18, ResultCount: 25, Total: 73,
	}
	if err := repository.Append(context.Background(), entry); err != nil {
		t.Fatalf("append history: %v", err)
	}
	fresh, err := NewFileRepository(path)
	if err != nil {
		t.Fatalf("reload history: %v", err)
	}
	entries, err := fresh.List(context.Background())
	if err != nil || len(entries) != 1 || entries[0] != entry {
		t.Fatalf("entries=%#v err=%v", entries, err)
	}
	payload, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read history file: %v", err)
	}
	for _, forbidden := range []string{"mongodb://", "password", "secret"} {
		if strings.Contains(strings.ToLower(string(payload)), forbidden) {
			t.Fatalf("history contains forbidden value %q: %s", forbidden, payload)
		}
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("history mode=%v err=%v", info.Mode().Perm(), err)
	}
	entriesInDirectory, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatalf("read history directory: %v", err)
	}
	for _, item := range entriesInDirectory {
		if strings.HasSuffix(item.Name(), ".tmp") {
			t.Fatalf("temporary history file remains: %s", item.Name())
		}
	}
}

func TestFileRepositoryPreservesCorruptHistory(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "query-history.json")
	const corrupt = "{not-json"
	if err := os.WriteFile(path, []byte(corrupt), 0o600); err != nil {
		t.Fatalf("write corrupt history: %v", err)
	}
	if _, err := NewFileRepository(path); err == nil {
		t.Fatal("expected corrupt history error")
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != corrupt {
		t.Fatalf("corrupt history changed: %q, %v", after, err)
	}
}

func TestHistoryClearPersistsEmptyState(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "query-history.json")
	repository, _ := NewFileRepository(path)
	_ = repository.Append(context.Background(), Entry{ID: "query-1"})
	if err := repository.Clear(context.Background()); err != nil {
		t.Fatalf("clear history: %v", err)
	}
	fresh, err := NewFileRepository(path)
	if err != nil {
		t.Fatalf("reload history: %v", err)
	}
	entries, _ := fresh.List(context.Background())
	if len(entries) != 0 {
		t.Fatalf("history was not cleared: %#v", entries)
	}
}
