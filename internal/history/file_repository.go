package history

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type FileRepository struct {
	mu      sync.RWMutex
	path    string
	entries []Entry
	loadErr error
}

func NewFileRepository(path string) (*FileRepository, error) {
	repository := &FileRepository{path: path}
	payload, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return repository, nil
	}
	if err != nil {
		repository.loadErr = fmt.Errorf("load query history: %w", err)
		return repository, repository.loadErr
	}
	if err := json.Unmarshal(payload, &repository.entries); err != nil {
		repository.loadErr = fmt.Errorf("load query history: parse JSON: %w", err)
		return repository, repository.loadErr
	}
	if len(repository.entries) > MaxEntries {
		repository.entries = repository.entries[:MaxEntries]
	}
	return repository, nil
}

func (repository *FileRepository) List(context.Context) ([]Entry, error) {
	repository.mu.RLock()
	defer repository.mu.RUnlock()
	if repository.loadErr != nil {
		return nil, repository.loadErr
	}
	return append([]Entry(nil), repository.entries...), nil
}

func (repository *FileRepository) Append(_ context.Context, entry Entry) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	if repository.loadErr != nil {
		return repository.loadErr
	}
	entries := make([]Entry, 0, min(MaxEntries, len(repository.entries)+1))
	entries = append(entries, entry)
	entries = append(entries, repository.entries...)
	if len(entries) > MaxEntries {
		entries = entries[:MaxEntries]
	}
	if err := repository.write(entries); err != nil {
		return err
	}
	repository.entries = entries
	return nil
}

func (repository *FileRepository) Clear(context.Context) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	if err := repository.write([]Entry{}); err != nil {
		return err
	}
	repository.entries = nil
	repository.loadErr = nil
	return nil
}

func (repository *FileRepository) write(entries []Entry) error {
	directory := filepath.Dir(repository.path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return fmt.Errorf("create query history directory: %w", err)
	}
	payload, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal query history: %w", err)
	}
	payload = append(payload, '\n')
	temporary, err := os.CreateTemp(directory, "."+filepath.Base(repository.path)+".*.tmp")
	if err != nil {
		return fmt.Errorf("create query history temporary file: %w", err)
	}
	temporaryPath := temporary.Name()
	removeTemporary := true
	defer func() {
		if removeTemporary {
			_ = os.Remove(temporaryPath)
		}
	}()
	if err := temporary.Chmod(0o600); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("set query history permissions: %w", err)
	}
	if _, err := temporary.Write(payload); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("write query history: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("sync query history: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close query history: %w", err)
	}
	if err := os.Rename(temporaryPath, repository.path); err != nil {
		return fmt.Errorf("replace query history: %w", err)
	}
	removeTemporary = false
	return nil
}
