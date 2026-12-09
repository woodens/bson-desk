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
	ErrDocumentNotFound   = errors.New("document not found")
)

type Client interface {
	Ping(ctx context.Context) error
	Disconnect(ctx context.Context) error
	ListDatabaseNames(ctx context.Context) ([]string, error)
	ListCollectionNames(ctx context.Context, database string) ([]string, error)
	FindDocuments(ctx context.Context, database string, collection string, options FindOptions) ([]bson.Raw, error)
	CountDocuments(ctx context.Context, database string, collection string, filter any) (int64, error)
	FindOneDocument(ctx context.Context, database string, collection string, filter any) (bson.Raw, error)
	InsertDocument(ctx context.Context, database string, collection string, document any) (any, error)
	ReplaceDocument(ctx context.Context, database string, collection string, filter any, replacement any) (int64, int64, error)
	DeleteDocument(ctx context.Context, database string, collection string, filter any) (int64, error)
	ListIndexes(ctx context.Context, database string, collection string) ([]IndexInfo, error)
}

type Connector func(ctx context.Context, uri string) (Client, error)

type SaveConnectionInput struct {
	ID                     string `json:"id,omitempty"`
	Name                   string `json:"name"`
	URI                    string `json:"uri"`
	Username               string `json:"username,omitempty"`
	Password               string `json:"password,omitempty"`
	AuthenticationDatabase string `json:"authenticationDatabase,omitempty"`
	ClearPassword          bool   `json:"clearPassword,omitempty"`
}

type FindOptions struct {
	Filter     any
	Sort       any
	Projection any
	Skip       int64
	Limit      int64
}

type IndexInfo struct {
	Name               string `json:"name"`
	Keys               string `json:"keys"`
	Unique             bool   `json:"unique"`
	Sparse             bool   `json:"sparse"`
	ExpireAfterSeconds *int64 `json:"expireAfterSeconds,omitempty"`
}

type SavedConnection struct {
	ID                     string `json:"id"`
	Name                   string `json:"name"`
	URI                    string `json:"uri"`
	Username               string `json:"username,omitempty"`
	AuthenticationDatabase string `json:"authenticationDatabase,omitempty"`
	HasPassword            bool   `json:"hasPassword"`
	CreatedAt              string `json:"createdAt"`
	UpdatedAt              string `json:"updatedAt"`
}

type Manager struct {
	Timeout time.Duration

	mu         sync.RWMutex
	profileMu  sync.Mutex
	repository Repository
	vault      vault.Store
	connector  Connector
	active     map[string]Client
	pending    map[string]*connectionAttempt // guarded by profileMu
}

type connectionAttempt struct {
	cancel context.CancelFunc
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
		pending:    make(map[string]*connectionAttempt),
	}
}

func (manager *Manager) SaveConnection(ctx context.Context, input SaveConnectionInput) (SavedConnection, error) {
	if strings.TrimSpace(input.Name) == "" {
		return SavedConnection{}, errors.New("connection name is required")
	}
	if strings.TrimSpace(input.URI) == "" {
		return SavedConnection{}, errors.New("connection uri is required")
	}

	normalized, err := normalizeConnectionInput(input)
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

	previousPassword, previousPasswordExists, err := manager.readPassword(ctx, id)
	if err != nil {
		return SavedConnection{}, err
	}
	desiredPassword := previousPassword
	desiredPasswordExists := previousPasswordExists
	secretChanged := false
	if normalized.Password != "" {
		desiredPassword = normalized.Password
		desiredPasswordExists = true
		secretChanged = true
	} else if input.ClearPassword {
		desiredPassword = ""
		desiredPasswordExists = false
		secretChanged = previousPasswordExists
	} else if isNew {
		desiredPassword = ""
		desiredPasswordExists = false
		secretChanged = previousPasswordExists
	}

	saved := SavedConnection{
		ID:                     id,
		Name:                   strings.TrimSpace(input.Name),
		URI:                    normalized.URI,
		Username:               normalized.Username,
		AuthenticationDatabase: normalized.AuthenticationDatabase,
		HasPassword:            desiredPasswordExists,
		CreatedAt:              createdAt,
		UpdatedAt:              now,
	}

	if secretChanged {
		if desiredPasswordExists {
			err = manager.vault.Set(ctx, secretKey(id), desiredPassword)
		} else {
			err = manager.vault.Delete(ctx, secretKey(id))
		}
		if err != nil {
			return SavedConnection{}, err
		}
	}

	if err := manager.repository.Save(ctx, saved); err != nil {
		if secretChanged {
			rollbackErr := manager.restorePassword(ctx, id, previousPassword, previousPasswordExists)
			if rollbackErr != nil {
				return SavedConnection{}, errors.Join(err, fmt.Errorf("restore connection password: %w", rollbackErr))
			}
		}
		return SavedConnection{}, err
	}

	if !isNew && (existing.URI != saved.URI || existing.Username != saved.Username ||
		existing.AuthenticationDatabase != saved.AuthenticationDatabase ||
		previousPasswordExists != desiredPasswordExists || previousPassword != desiredPassword) {
		manager.cancelConnectionAttempt(id)
		manager.closeClient(manager.takeActiveClient(id))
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

func (manager *Manager) TestConnection(ctx context.Context, input SaveConnectionInput) error {
	if strings.TrimSpace(input.URI) == "" {
		return errors.New("connection uri is required")
	}
	normalized, err := normalizeConnectionInput(input)
	if err != nil {
		return err
	}

	password := normalized.Password
	hasPassword := password != ""
	if password == "" && !input.ClearPassword && strings.TrimSpace(input.ID) != "" {
		manager.profileMu.Lock()
		_, profileErr := manager.repository.Get(ctx, strings.TrimSpace(input.ID))
		if profileErr == nil {
			password, hasPassword, err = manager.readPassword(ctx, strings.TrimSpace(input.ID))
		}
		manager.profileMu.Unlock()
		if profileErr != nil {
			return profileErr
		}
		if err != nil {
			return err
		}
	}

	uri, err := resolvedConnectionURI(SavedConnection{
		URI:                    normalized.URI,
		Username:               normalized.Username,
		AuthenticationDatabase: normalized.AuthenticationDatabase,
		HasPassword:            hasPassword,
	}, password)
	if err != nil {
		return err
	}

	timeoutCtx, cancel := manager.timeoutContext(ctx)
	defer cancel()
	client, err := manager.connector(timeoutCtx, uri)
	if err != nil {
		return err
	}
	defer func() {
		disconnectCtx, disconnectCancel := context.WithTimeout(context.Background(), manager.effectiveTimeout())
		defer disconnectCancel()
		_ = client.Disconnect(disconnectCtx)
	}()
	return client.Ping(timeoutCtx)
}

func (manager *Manager) DuplicateConnection(ctx context.Context, id string) (SavedConnection, error) {
	manager.profileMu.Lock()
	defer manager.profileMu.Unlock()

	original, err := manager.repository.Get(ctx, strings.TrimSpace(id))
	if err != nil {
		return SavedConnection{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	duplicate := SavedConnection{
		ID:                     uuid.NewString(),
		Name:                   original.Name + " Copy",
		URI:                    original.URI,
		Username:               original.Username,
		AuthenticationDatabase: original.AuthenticationDatabase,
		HasPassword:            false,
		CreatedAt:              now,
		UpdatedAt:              now,
	}
	if err := manager.repository.Save(ctx, duplicate); err != nil {
		return SavedConnection{}, err
	}
	return duplicate, nil
}

func (manager *Manager) DeleteConnection(ctx context.Context, id string) error {
	manager.profileMu.Lock()
	defer manager.profileMu.Unlock()
	if _, err := manager.repository.Get(ctx, id); err != nil {
		return err
	}
	password, passwordExists, err := manager.readPassword(ctx, id)
	if err != nil {
		return err
	}

	manager.cancelConnectionAttempt(id)
	client := manager.takeActiveClient(id)

	var disconnectErr error
	if client != nil {
		disconnectCtx, cancel := manager.timeoutContext(ctx)
		disconnectErr = client.Disconnect(disconnectCtx)
		cancel()
	}
	if passwordExists {
		if err := manager.vault.Delete(ctx, secretKey(id)); err != nil {
			return errors.Join(disconnectErr, err)
		}
	}
	if err := manager.repository.Delete(ctx, id); err != nil {
		var rollbackErr error
		if passwordExists {
			rollbackErr = manager.vault.Set(ctx, secretKey(id), password)
		}
		return errors.Join(disconnectErr, err, rollbackErr)
	}
	return disconnectErr
}

func (manager *Manager) IsConnected(id string) bool {
	manager.mu.RLock()
	defer manager.mu.RUnlock()
	_, ok := manager.active[id]
	return ok
}

func (manager *Manager) Connect(ctx context.Context, id string) error {
	timeoutCtx, cancel := manager.timeoutContext(ctx)
	defer cancel()
	attempt := &connectionAttempt{cancel: cancel}
	uri, err := manager.beginConnection(ctx, id, attempt)
	if err != nil {
		return err
	}
	defer func() {
		manager.profileMu.Lock()
		if manager.pending[id] == attempt {
			delete(manager.pending, id)
		}
		manager.profileMu.Unlock()
	}()

	client, err := manager.connector(timeoutCtx, uri)
	if err != nil {
		return err
	}
	if err := client.Ping(timeoutCtx); err != nil {
		manager.closeClient(client)
		return err
	}

	manager.profileMu.Lock()
	if manager.pending[id] != attempt || timeoutCtx.Err() != nil {
		manager.profileMu.Unlock()
		manager.closeClient(client)
		return errors.New("connection attempt expired or was cancelled")
	}
	manager.mu.Lock()
	previous := manager.active[id]
	manager.active[id] = client
	manager.mu.Unlock()
	delete(manager.pending, id)
	manager.profileMu.Unlock()
	manager.closeClient(previous)
	return nil
}

func (manager *Manager) beginConnection(ctx context.Context, id string, attempt *connectionAttempt) (string, error) {
	manager.profileMu.Lock()
	defer manager.profileMu.Unlock()

	saved, err := manager.repository.Get(ctx, id)
	if err != nil {
		return "", err
	}

	password := ""
	if saved.HasPassword {
		password, err = manager.vault.Get(ctx, secretKey(id))
		if err != nil {
			return "", err
		}
	}
	uri, err := resolvedConnectionURI(saved, password)
	if err != nil {
		return "", err
	}
	manager.cancelConnectionAttempt(id)
	manager.pending[id] = attempt
	return uri, nil
}

func (manager *Manager) cancelConnectionAttempt(id string) bool {
	if attempt := manager.pending[id]; attempt != nil {
		delete(manager.pending, id)
		attempt.cancel()
		return true
	}
	return false
}

func (manager *Manager) takeActiveClient(id string) Client {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	client := manager.active[id]
	delete(manager.active, id)
	return client
}

func (manager *Manager) closeClient(client Client) {
	if client == nil {
		return
	}
	ctx, cancel := manager.timeoutContext(context.Background())
	defer cancel()
	_ = client.Disconnect(ctx)
}

func (manager *Manager) Disconnect(ctx context.Context, id string) error {
	manager.profileMu.Lock()
	cancelled := manager.cancelConnectionAttempt(id)
	client := manager.takeActiveClient(id)
	manager.profileMu.Unlock()

	if client == nil {
		if cancelled {
			return nil
		}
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

func (manager *Manager) CountDocuments(ctx context.Context, id string, database string, collection string, filter any) (int64, error) {
	client, err := manager.documentClient(id, database, collection)
	if err != nil {
		return 0, err
	}
	timeoutCtx, cancel := manager.timeoutContext(ctx)
	defer cancel()
	return client.CountDocuments(timeoutCtx, database, collection, filter)
}

func (manager *Manager) FindOneDocument(ctx context.Context, id string, database string, collection string, filter any) (bson.Raw, error) {
	client, err := manager.documentClient(id, database, collection)
	if err != nil {
		return nil, err
	}
	timeoutCtx, cancel := manager.timeoutContext(ctx)
	defer cancel()
	return client.FindOneDocument(timeoutCtx, database, collection, filter)
}

func (manager *Manager) InsertDocument(ctx context.Context, id string, database string, collection string, document any) (any, error) {
	client, err := manager.documentClient(id, database, collection)
	if err != nil {
		return nil, err
	}
	timeoutCtx, cancel := manager.timeoutContext(ctx)
	defer cancel()
	return client.InsertDocument(timeoutCtx, database, collection, document)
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

func (manager *Manager) DeleteDocument(ctx context.Context, id string, database string, collection string, filter any) (int64, error) {
	client, err := manager.documentClient(id, database, collection)
	if err != nil {
		return 0, err
	}
	timeoutCtx, cancel := manager.timeoutContext(ctx)
	defer cancel()
	return client.DeleteDocument(timeoutCtx, database, collection, filter)
}

func (manager *Manager) ListIndexes(ctx context.Context, id string, database string, collection string) ([]IndexInfo, error) {
	client, err := manager.documentClient(id, database, collection)
	if err != nil {
		return nil, err
	}
	timeoutCtx, cancel := manager.timeoutContext(ctx)
	defer cancel()
	return client.ListIndexes(timeoutCtx, database, collection)
}

type normalizedConnection struct {
	URI                    string
	Username               string
	Password               string
	AuthenticationDatabase string
}

func normalizeConnectionInput(input SaveConnectionInput) (normalizedConnection, error) {
	parsed, err := url.Parse(strings.TrimSpace(input.URI))
	if err != nil {
		return normalizedConnection{}, errors.New("invalid MongoDB connection URI")
	}
	if parsed.Scheme != "mongodb" && parsed.Scheme != "mongodb+srv" {
		return normalizedConnection{}, fmt.Errorf("unsupported connection scheme %q", parsed.Scheme)
	}

	username := strings.TrimSpace(input.Username)
	password := input.Password
	if parsed.User != nil {
		if username != "" || password != "" {
			return normalizedConnection{}, errors.New("connection URI credentials cannot be combined with username or password fields")
		}
		username = parsed.User.Username()
		password, _ = parsed.User.Password()
		parsed.User = nil
	}
	if username == "" && password != "" {
		return normalizedConnection{}, errors.New("username is required when password is provided")
	}
	if input.ClearPassword && password != "" {
		return normalizedConnection{}, errors.New("password cannot be provided when clear password is selected")
	}

	authenticationDatabase := strings.TrimSpace(input.AuthenticationDatabase)
	query, err := connectionQuery(parsed)
	if err != nil {
		return normalizedConnection{}, err
	}
	uriAuthenticationDatabase := ""
	for key, values := range query {
		if !strings.EqualFold(key, "authSource") {
			continue
		}
		for _, value := range values {
			value = strings.TrimSpace(value)
			if uriAuthenticationDatabase != "" && value != "" && uriAuthenticationDatabase != value {
				return normalizedConnection{}, errors.New("conflicting authSource options in connection URI")
			}
			if value != "" {
				uriAuthenticationDatabase = value
			}
		}
		query.Del(key)
	}
	if authenticationDatabase != "" && uriAuthenticationDatabase != "" && authenticationDatabase != uriAuthenticationDatabase {
		return normalizedConnection{}, errors.New("authentication database conflicts with authSource in connection URI")
	}
	if authenticationDatabase == "" {
		authenticationDatabase = uriAuthenticationDatabase
	}
	parsed.RawQuery = query.Encode()

	return normalizedConnection{
		URI:                    parsed.String(),
		Username:               username,
		Password:               password,
		AuthenticationDatabase: authenticationDatabase,
	}, nil
}

func connectionQuery(parsed *url.URL) (url.Values, error) {
	query, err := url.ParseQuery(strings.ReplaceAll(parsed.RawQuery, ";", "&"))
	if err != nil {
		return nil, errors.New("invalid MongoDB connection URI options")
	}
	for key, values := range query {
		switch strings.ToLower(key) {
		case "tlscertificatekeyfilepassword", "sslclientcertificatekeypassword":
			return nil, errors.New("certificate passwords are not supported in saved connection URIs")
		case "authmechanismproperties":
			for _, value := range values {
				for _, property := range strings.Split(value, ",") {
					name, _, _ := strings.Cut(property, ":")
					if strings.EqualFold(strings.TrimSpace(name), "AWS_SESSION_TOKEN") {
						return nil, errors.New("AWS session tokens are not supported in saved connection URIs")
					}
				}
			}
		}
	}
	return query, nil
}

func resolvedConnectionURI(saved SavedConnection, password string) (string, error) {
	parsed, err := url.Parse(saved.URI)
	if err != nil {
		return "", errors.New("invalid saved MongoDB connection URI")
	}
	if parsed.Scheme != "mongodb" && parsed.Scheme != "mongodb+srv" {
		return "", fmt.Errorf("unsupported connection scheme %q", parsed.Scheme)
	}
	query, err := connectionQuery(parsed)
	if err != nil {
		return "", err
	}
	if saved.Username != "" {
		if saved.HasPassword {
			parsed.User = url.UserPassword(saved.Username, password)
		} else {
			parsed.User = url.User(saved.Username)
		}
	}
	if saved.AuthenticationDatabase != "" {
		query.Set("authSource", saved.AuthenticationDatabase)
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

func (manager *Manager) activeClient(id string) (Client, error) {
	manager.mu.RLock()
	defer manager.mu.RUnlock()

	client, ok := manager.active[id]
	if !ok {
		return nil, ErrNotConnected
	}

	return client, nil
}

func (manager *Manager) documentClient(id string, database string, collection string) (Client, error) {
	if strings.TrimSpace(database) == "" {
		return nil, errors.New("database is required")
	}
	if strings.TrimSpace(collection) == "" {
		return nil, errors.New("collection is required")
	}
	return manager.activeClient(id)
}

func (manager *Manager) timeoutContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, manager.effectiveTimeout())
}

func (manager *Manager) effectiveTimeout() time.Duration {
	if manager.Timeout <= 0 {
		return defaultTimeout
	}
	return manager.Timeout
}

func (manager *Manager) readPassword(ctx context.Context, id string) (string, bool, error) {
	password, err := manager.vault.Get(ctx, secretKey(id))
	if errors.Is(err, vault.ErrSecretNotFound) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return password, true, nil
}

func (manager *Manager) restorePassword(ctx context.Context, id string, password string, exists bool) error {
	if exists {
		return manager.vault.Set(ctx, secretKey(id), password)
	}
	return manager.vault.Delete(ctx, secretKey(id))
}

func secretKey(id string) string {
	return "connection:" + id + ":password"
}
