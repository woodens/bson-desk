package history

import (
	"context"
	"sync"
)

const MaxEntries = 50

type Entry struct {
	ID                   string `json:"id"`
	ConnectionID         string `json:"connectionId"`
	Database             string `json:"database"`
	Collection           string `json:"collection"`
	Filter               string `json:"filter"`
	Sort                 string `json:"sort"`
	Projection           string `json:"projection"`
	Skip                 int64  `json:"skip"`
	Limit                int64  `json:"limit"`
	ExecutedAt           string `json:"executedAt"`
	DurationMilliseconds int64  `json:"durationMilliseconds"`
	ResultCount          int    `json:"resultCount"`
	Total                int64  `json:"total"`
}

type Repository interface {
	List(context.Context) ([]Entry, error)
	Append(context.Context, Entry) error
	Clear(context.Context) error
}

type MemoryRepository struct {
	mu      sync.RWMutex
	entries []Entry
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{}
}

func (repository *MemoryRepository) List(context.Context) ([]Entry, error) {
	repository.mu.RLock()
	defer repository.mu.RUnlock()
	return append([]Entry(nil), repository.entries...), nil
}

func (repository *MemoryRepository) Append(_ context.Context, entry Entry) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	entries := make([]Entry, 0, min(MaxEntries, len(repository.entries)+1))
	entries = append(entries, entry)
	entries = append(entries, repository.entries...)
	if len(entries) > MaxEntries {
		entries = entries[:MaxEntries]
	}
	repository.entries = entries
	return nil
}

func (repository *MemoryRepository) Clear(context.Context) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()
	repository.entries = nil
	return nil
}
