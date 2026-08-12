package connection

import (
	"context"
	"errors"
	"fmt"
	"net/url"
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
	FindDocuments(ctx context.Context, database string, collection string, options FindOptions) ([]bson.Raw, error)
	ReplaceDocument(ctx context.Context, database string, collection string, filter any, replacement any) (int64, int64, error)
}

type Connector func(ctx context.Context, uri string) (Client, error)

type SaveConnectionInput struct {
	ID                     string `json:"id,omitempty"`
	Name                   string `json:"name"`
	URI                    string `json:"uri"`
	Username               string `json:"username,omitempty"`
	Password               string `json:"password,omitempty"`
	AuthenticationDatabase string `json:"authenticationDatabase,omitempty"`
}

type FindOptions struct {
	Filter     any
	Sort       any
	Projection any
	Skip       int64
	Limit      int64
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

	mu         sync.RWMutex
	profileMu  sync.Mutex
	repository Repository
	vault      vault.Store
	connector  Connector
	active     map[string]Client
}

func NewManager(secretStore vault.Store, connector Connector) *Manager {
	return NewManagerWithRepository(NewMemoryRepository(), secretStore, connector)
}

func NewManagerWithRepository(repository Repository, secretStore vault.Store, connector Connector) *Manager {
	if repository == nil {
		repository = NewMemoryRepository()
	}
	if secretStore == nil {
		secretStore = vault.NewMemory()
	}
	if connector == nil {
		connector = NewMongoClient
	}

	return &Manager{
		Timeout:    defaultTimeout,
		repository: repository,
		vault:      secretStore,
		connector:  connector,
		active:     make(map[string]Client),
	}
}

func (manager *Manager) SaveConnection(ctx context.Context, input SaveConnectionInput) (SavedConnection, error) {
	if strings.TrimSpace(input.Name) == "" {
		return SavedConnection{}, errors.New("connection name is required")
	}
	if strings.TrimSpace(input.URI) == "" {
		return SavedConnection{}, errors.New("connection uri is required")
	}

	resolvedURI, err := connectionURI(input)
	if err != nil {
		return SavedConnection{}, err
	}
	redactedURI, err := RedactConnectionURI(resolvedURI)
	if err != nil {
		return SavedConnection{}, err
	}

	manager.profileMu.Lock()
	defer manager.profileMu.Unlock()

	now := time.Now().UTC().Format(time.RFC3339Nano)
	id := strings.TrimSpace(input.ID)
	if id == "" {
		id = uuid.NewString()
	}

	existing, err := manager.repository.Get(ctx, id)
	isNew := errors.Is(err, ErrConnectionNotFound)
	if err != nil && !isNew {
		return SavedConnection{}, err
	}
	createdAt := existing.CreatedAt
	if createdAt == "" {
		createdAt = now
	}

	saved := SavedConnection{
		ID:          id,
		Name:        strings.TrimSpace(input.Name),
		RedactedURI: redactedURI,
		CreatedAt:   createdAt,
		UpdatedAt:   now,
	}

	var previousSecret string
	previousSecretExists := false
	if !isNew {
		previousSecret, err = manager.vault.Get(ctx, secretKey(id))
		if err == nil {
			previousSecretExists = true
		} else if !errors.Is(err, vault.ErrSecretNotFound) {
			return SavedConnection{}, err
		}
	}

	if err := manager.vault.Set(ctx, secretKey(id), resolvedURI); err != nil {
		return SavedConnection{}, err
	}

	if err := manager.repository.Save(ctx, saved); err != nil {
		var rollbackErr error
		if previousSecretExists {
			rollbackErr = manager.vault.Set(ctx, secretKey(id), previousSecret)
		} else {
			rollbackErr = manager.vault.Delete(ctx, secretKey(id))
		}
		if rollbackErr != nil {
			return SavedConnection{}, errors.Join(err, fmt.Errorf("restore connection secret: %w", rollbackErr))
		}
		return SavedConnection{}, err
	}

	return saved, nil
}

func (manager *Manager) ListConnections() []SavedConnection {
	connections, err := manager.repository.List(context.Background())
	if err != nil {
		return []SavedConnection{}
	}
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
	options FindOptions,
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

	return client.FindDocuments(timeoutCtx, database, collection, options)
}

func (manager *Manager) ReplaceDocument(
	ctx context.Context,
	id string,
	database string,
	collection string,
	filter any,
	replacement any,
) (int64, int64, error) {
	if strings.TrimSpace(database) == "" {
		return 0, 0, errors.New("database is required")
	}
	if strings.TrimSpace(collection) == "" {
		return 0, 0, errors.New("collection is required")
	}

	client, err := manager.activeClient(id)
	if err != nil {
		return 0, 0, err
	}

	timeoutCtx, cancel := manager.timeoutContext(ctx)
	defer cancel()

	return client.ReplaceDocument(timeoutCtx, database, collection, filter, replacement)
}

func connectionURI(input SaveConnectionInput) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(input.URI))
	if err != nil {
		return "", fmt.Errorf("parse connection uri: %w", err)
	}
	if parsed.Scheme != "mongodb" && parsed.Scheme != "mongodb+srv" {
		return "", fmt.Errorf("unsupported connection scheme %q", parsed.Scheme)
	}

	username := strings.TrimSpace(input.Username)
	if username == "" && input.Password != "" {
		return "", errors.New("username is required when password is provided")
	}
	if username != "" {
		parsed.User = url.UserPassword(username, input.Password)
	}

	authenticationDatabase := strings.TrimSpace(input.AuthenticationDatabase)
	if authenticationDatabase != "" {
		query := parsed.Query()
		query.Set("authSource", authenticationDatabase)
		parsed.RawQuery = query.Encode()
	}

	return parsed.String(), nil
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
	return manager.repository.Get(context.Background(), id)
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
