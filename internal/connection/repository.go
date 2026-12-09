package connection

import (
	"context"
	"sort"
	"sync"
)

type Repository interface {
	List(context.Context) ([]SavedConnection, error)
	Get(context.Context, string) (SavedConnection, error)
	Save(context.Context, SavedConnection) error
	Delete(context.Context, string) error
}

type MemoryRepository struct {
	mu          sync.RWMutex
	connections map[string]SavedConnection
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		connections: make(map[string]SavedConnection),
	}
}

func (repository *MemoryRepository) List(context.Context) ([]SavedConnection, error) {
	repository.mu.RLock()
	defer repository.mu.RUnlock()

	return sortedConnectionCopies(repository.connections), nil
}

func (repository *MemoryRepository) Get(_ context.Context, id string) (SavedConnection, error) {
	repository.mu.RLock()
	defer repository.mu.RUnlock()

	connection, ok := repository.connections[id]
	if !ok {
		return SavedConnection{}, ErrConnectionNotFound
	}

	return connection, nil
}

func (repository *MemoryRepository) Save(_ context.Context, connection SavedConnection) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()

	repository.connections[connection.ID] = connection
	return nil
}

func (repository *MemoryRepository) Delete(_ context.Context, id string) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()

	delete(repository.connections, id)
	return nil
}

func sortedConnectionCopies(connections map[string]SavedConnection) []SavedConnection {
	sorted := make([]SavedConnection, 0, len(connections))
	for _, connection := range connections {
		sorted = append(sorted, connection)
	}
	sort.Slice(sorted, func(left, right int) bool {
		if sorted[left].Name == sorted[right].Name {
			return sorted[left].ID < sorted[right].ID
		}
		return sorted[left].Name < sorted[right].Name
	})

	return sorted
}
