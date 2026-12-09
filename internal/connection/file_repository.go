package connection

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
	mu          sync.RWMutex
	path        string
	connections map[string]SavedConnection
}

func NewFileRepository(path string) (*FileRepository, error) {
	repository := &FileRepository{
		path:        path,
		connections: make(map[string]SavedConnection),
	}

	payload, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return repository, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load connection metadata: %w", err)
	}

	var connections []SavedConnection
	if err := json.Unmarshal(payload, &connections); err != nil {
		return nil, fmt.Errorf("load connection metadata: parse JSON: %w", err)
	}
	for _, connection := range connections {
		repository.connections[connection.ID] = connection
	}

	return repository, nil
}

func (repository *FileRepository) List(context.Context) ([]SavedConnection, error) {
	repository.mu.RLock()
	defer repository.mu.RUnlock()

	return sortedConnectionCopies(repository.connections), nil
}

func (repository *FileRepository) Get(_ context.Context, id string) (SavedConnection, error) {
	repository.mu.RLock()
	defer repository.mu.RUnlock()

	connection, ok := repository.connections[id]
	if !ok {
		return SavedConnection{}, ErrConnectionNotFound
	}

	return connection, nil
}

func (repository *FileRepository) Save(_ context.Context, connection SavedConnection) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()

	connections := copyConnections(repository.connections)
	connections[connection.ID] = connection
	if err := repository.write(connections); err != nil {
		return err
	}

	repository.connections = connections
	return nil
}

func (repository *FileRepository) Delete(_ context.Context, id string) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()

	connections := copyConnections(repository.connections)
	delete(connections, id)
	if err := repository.write(connections); err != nil {
		return err
	}

	repository.connections = connections
	return nil
}

func (repository *FileRepository) write(connections map[string]SavedConnection) error {
	directory := filepath.Dir(repository.path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return fmt.Errorf("create connection metadata directory: %w", err)
	}

	payload, err := json.MarshalIndent(sortedConnectionCopies(connections), "", "  ")
	if err != nil {
		return fmt.Errorf("marshal connection metadata: %w", err)
	}
	payload = append(payload, '\n')

	temporary, err := os.CreateTemp(directory, "."+filepath.Base(repository.path)+".*.tmp")
	if err != nil {
		return fmt.Errorf("create connection metadata temporary file: %w", err)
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
		return fmt.Errorf("set connection metadata permissions: %w", err)
	}
	if _, err := temporary.Write(payload); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("write connection metadata: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("sync connection metadata: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close connection metadata: %w", err)
	}
	if err := os.Rename(temporaryPath, repository.path); err != nil {
		return fmt.Errorf("replace connection metadata: %w", err)
	}

	removeTemporary = false
	return nil
}

func copyConnections(connections map[string]SavedConnection) map[string]SavedConnection {
	copied := make(map[string]SavedConnection, len(connections))
	for id, connection := range connections {
		copied[id] = connection
	}
	return copied
}
