package connection

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"bson-desk/internal/vault"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
)

const defaultTimeout = 5 * time.Second

var (
	ErrConnectionNotFound = errors.New("connection not found")
	ErrNotConnected       = errors.New("connection is not active")
)

type Client interface {
	Ping(ctx context.Context) error
	Disconnect(ctx context.Context) error
	ListDatabaseNames(ctx context.Context) ([]string, error)
	ListCollectionNames(ctx context.Context, database string) ([]string, error)
	FindDocuments(ctx context.Context, database string, collection string, filter any, limit int64) ([]bson.Raw, error)
}

type Connector func(ctx context.Context, uri string) (Client, error)

type SaveConnectionInput struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
	URI  string `json:"uri"`
}

type SavedConnection struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	RedactedURI string `json:"redactedUri"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

type Manager struct {
	Timeout time.Duration

	mu          sync.RWMutex
	vault       vault.Store
	connector   Connector
	connections map[string]SavedConnection
	active      map[string]Client
}

func NewManager(secretStore vault.Store, connector Connector) *Manager {
	if secretStore == nil {
		secretStore = vault.NewMemory()
	}
	if connector == nil {
		connector = NewMongoClient
	}

	return &Manager{
		Timeout:     defaultTimeout,
		vault:       secretStore,
		connector:   connector,
		connections: make(map[string]SavedConnection),
		active:      make(map[string]Client),
	}
}

func (manager *Manager) SaveConnection(ctx context.Context, input SaveConnectionInput) (SavedConnection, error) {
	if strings.TrimSpace(input.Name) == "" {
		return SavedConnection{}, errors.New("connection name is required")
	}
	if strings.TrimSpace(input.URI) == "" {
		return SavedConnection{}, errors.New("connection uri is required")
	}

	redactedURI, err := RedactConnectionURI(input.URI)
	if err != nil {
		return SavedConnection{}, err
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	id := strings.TrimSpace(input.ID)
	if id == "" {
		id = uuid.NewString()
	}

	manager.mu.Lock()
	defer manager.mu.Unlock()

	existing := manager.connections[id]
	if existing.CreatedAt == "" {
		existing.CreatedAt = now
	}

	saved := SavedConnection{
		ID:          id,
		Name:        strings.TrimSpace(input.Name),
		RedactedURI: redactedURI,
		CreatedAt:   existing.CreatedAt,
		UpdatedAt:   now,
	}

	if err := manager.vault.Set(ctx, secretKey(id), input.URI); err != nil {
		return SavedConnection{}, err
	}

	manager.connections[id] = saved
	return saved, nil
}

func (manager *Manager) ListConnections() []SavedConnection {
	manager.mu.RLock()
	defer manager.mu.RUnlock()

	connections := make([]SavedConnection, 0, len(manager.connections))
	for _, connection := range manager.connections {
		connections = append(connections, connection)
	}

	sort.Slice(connections, func(left, right int) bool {
		return connections[left].Name < connections[right].Name
	})

	return connections
}

func (manager *Manager) Connect(ctx context.Context, id string) error {
	if _, err := manager.connection(id); err != nil {
		return err
	}

	uri, err := manager.vault.Get(ctx, secretKey(id))
	if err != nil {
		return err
	}

	timeoutCtx, cancel := manager.timeoutContext(ctx)
	defer cancel()

	client, err := manager.connector(timeoutCtx, uri)
	if err != nil {
		return err
	}
	if err := client.Ping(timeoutCtx); err != nil {
		_ = client.Disconnect(context.Background())
		return err
	}

	manager.mu.Lock()
	manager.active[id] = client
	manager.mu.Unlock()

	return nil
}

func (manager *Manager) Disconnect(ctx context.Context, id string) error {
	manager.mu.Lock()
	client, ok := manager.active[id]
	if ok {
		delete(manager.active, id)
	}
	manager.mu.Unlock()

	if !ok {
		return ErrNotConnected
	}

	timeoutCtx, cancel := manager.timeoutContext(ctx)
	defer cancel()

	return client.Disconnect(timeoutCtx)
}

func (manager *Manager) Ping(ctx context.Context, id string) error {
	client, err := manager.activeClient(id)
	if err != nil {
		return err
	}

	timeoutCtx, cancel := manager.timeoutContext(ctx)
	defer cancel()

	return client.Ping(timeoutCtx)
}

func (manager *Manager) ListDatabases(ctx context.Context, id string) ([]string, error) {
	client, err := manager.activeClient(id)
	if err != nil {
		return nil, err
	}

	timeoutCtx, cancel := manager.timeoutContext(ctx)
	defer cancel()

	return client.ListDatabaseNames(timeoutCtx)
}

func (manager *Manager) ListCollections(ctx context.Context, id string, database string) ([]string, error) {
	if strings.TrimSpace(database) == "" {
		return nil, errors.New("database is required")
	}

	client, err := manager.activeClient(id)
	if err != nil {
		return nil, err
	}

	timeoutCtx, cancel := manager.timeoutContext(ctx)
	defer cancel()

	return client.ListCollectionNames(timeoutCtx, database)
}

func (manager *Manager) FindDocuments(
	ctx context.Context,
	id string,
	database string,
	collection string,
	filter any,
	limit int64,
) ([]bson.Raw, error) {
	if strings.TrimSpace(database) == "" {
		return nil, errors.New("database is required")
	}
	if strings.TrimSpace(collection) == "" {
		return nil, errors.New("collection is required")
	}

	client, err := manager.activeClient(id)
	if err != nil {
		return nil, err
	}

	timeoutCtx, cancel := manager.timeoutContext(ctx)
	defer cancel()

	return client.FindDocuments(timeoutCtx, database, collection, filter, limit)
}

func RedactConnectionURI(rawURI string) (string, error) {
	parsed, err := url.Parse(rawURI)
	if err != nil {
		return "", fmt.Errorf("parse connection uri: %w", err)
	}
	if parsed.Scheme != "mongodb" && parsed.Scheme != "mongodb+srv" {
		return "", fmt.Errorf("unsupported connection scheme %q", parsed.Scheme)
	}
	if parsed.User == nil {
		return rawURI, nil
	}

	parsed.User = nil
	redacted := parsed.String()
	prefix := parsed.Scheme + "://"
	return prefix + "<credentials>@" + strings.TrimPrefix(redacted, prefix), nil
}

func (manager *Manager) connection(id string) (SavedConnection, error) {
	manager.mu.RLock()
	defer manager.mu.RUnlock()

	connection, ok := manager.connections[id]
	if !ok {
		return SavedConnection{}, ErrConnectionNotFound
	}

	return connection, nil
}

func (manager *Manager) activeClient(id string) (Client, error) {
	manager.mu.RLock()
	defer manager.mu.RUnlock()

	client, ok := manager.active[id]
	if !ok {
		return nil, ErrNotConnected
	}

	return client, nil
}

func (manager *Manager) timeoutContext(ctx context.Context) (context.Context, context.CancelFunc) {
	timeout := manager.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}

	return context.WithTimeout(ctx, timeout)
}

func secretKey(id string) string {
	return "connection:" + id + ":uri"
}
