package connection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"bson-desk/internal/vault"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type fakeClient struct {
	disconnected  bool
	pings         int
	pingErr       error
	databases     []string
	collections   map[string][]string
	documents     []bson.Raw
	findOptions   FindOptions
	replaceFilter any
	replacement   any
	matched       int64
	modified      int64
	indexes       []IndexInfo
}

func (client *fakeClient) ListIndexes(context.Context, string, string) ([]IndexInfo, error) {
	return client.indexes, nil
}

func (client *fakeClient) CountDocuments(context.Context, string, string, any) (int64, error) {
	return int64(len(client.documents)), nil
}

func (client *fakeClient) FindOneDocument(context.Context, string, string, any) (bson.Raw, error) {
	if len(client.documents) == 0 {
		return nil, ErrDocumentNotFound
	}
	return client.documents[0], nil
}

func (client *fakeClient) InsertDocument(context.Context, string, string, any) (any, error) {
	return "inserted", nil
}

func (client *fakeClient) DeleteDocument(context.Context, string, string, any) (int64, error) {
	return 1, nil
}

func (client *fakeClient) Ping(context.Context) error {
	client.pings++
	return client.pingErr
}

func (client *fakeClient) Disconnect(context.Context) error {
	client.disconnected = true
	return nil
}

func (client *fakeClient) ListDatabaseNames(context.Context) ([]string, error) {
	return client.databases, nil
}

func (client *fakeClient) ListCollectionNames(_ context.Context, database string) ([]string, error) {
	return client.collections[database], nil
}

func (client *fakeClient) FindDocuments(
	_ context.Context,
	_ string,
	_ string,
	options FindOptions,
) ([]bson.Raw, error) {
	client.findOptions = options
	return client.documents, nil
}

func (client *fakeClient) ReplaceDocument(
	_ context.Context,
	_ string,
	_ string,
	filter any,
	replacement any,
) (int64, int64, error) {
	client.replaceFilter = filter
	client.replacement = replacement
	return client.matched, client.modified, nil
}

func TestChangingConnectionAddressInvalidatesActiveClient(t *testing.T) {
	ctx := context.Background()
	original := &fakeClient{}
	manager := NewManager(vault.NewMemory(), func(context.Context, string) (Client, error) {
		return original, nil
	})
	input := SaveConnectionInput{Name: "Local", URI: "mongodb://localhost:27017"}
	saved, err := manager.SaveConnection(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.Connect(ctx, saved.ID); err != nil {
		t.Fatal(err)
	}
	input.ID = saved.ID
	input.Name = "Renamed"
	if _, err := manager.SaveConnection(ctx, input); err != nil {
		t.Fatal(err)
	}
	if !manager.IsConnected(saved.ID) {
		t.Fatal("renaming a profile should preserve its connection")
	}
	input.URI = "mongodb://localhost:27018"
	if _, err := manager.SaveConnection(ctx, input); err != nil {
		t.Fatal(err)
	}
	if !original.disconnected || manager.IsConnected(saved.ID) {
		t.Fatal("edited profile can still use the previous server")
	}
}

func TestDeleteCancelsAnInFlightConnection(t *testing.T) {
	ctx := context.Background()
	client := &fakeClient{}
	started := make(chan struct{})
	release := make(chan struct{})
	manager := NewManager(vault.NewMemory(), func(context.Context, string) (Client, error) {
		close(started)
		<-release
		return client, nil
	})
	saved, err := manager.SaveConnection(ctx, SaveConnectionInput{Name: "Local", URI: "mongodb://localhost:27017"})
	if err != nil {
		t.Fatal(err)
	}
	connected := make(chan error, 1)
	go func() { connected <- manager.Connect(ctx, saved.ID) }()
	<-started
	err = manager.DeleteConnection(ctx, saved.ID)
	close(release)
	connectErr := <-connected
	if err != nil {
		t.Fatal(err)
	}
	if connectErr == nil || manager.IsConnected(saved.ID) || !client.disconnected {
		t.Fatalf("deleted profile retained a connection: %v", connectErr)
	}
}

func TestSavedProfilesRejectSecretsInURIOptions(t *testing.T) {
	manager := NewManager(vault.NewMemory(), nil)
	for _, options := range []string{
		"authMechanismProperties=AWS_SESSION_TOKEN%3Afixture",
		"tls=true;TLSCertificateKeyFilePassword=fixture",
		"sslClientCertificateKeyPassword=fixture",
	} {
		_, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
			Name: "Local", URI: "mongodb://localhost/?" + options,
		})
		if err == nil || strings.Contains(err.Error(), "fixture") {
			t.Errorf("secret option should be rejected with a redacted error, got %v", err)
		}
	}
	if len(manager.ListConnections()) != 0 {
		t.Fatal("a profile with a URI secret was saved")
	}
}

func TestRedactConnectionURIRemovesCredentials(t *testing.T) {
	t.Parallel()

	redacted, err := RedactConnectionURI("mongodb://user:secret@localhost:27017/app?authSource=admin")
	if err != nil {
		t.Fatalf("redact uri: %v", err)
	}

	if redacted != "mongodb://<credentials>@localhost:27017/app?authSource=admin" {
		t.Fatalf("unexpected redacted URI %q", redacted)
	}

	if redacted == "mongodb://user:secret@localhost:27017/app?authSource=admin" || containsAny(redacted, "user", "secret") {
		t.Fatalf("redacted URI leaked credentials: %q", redacted)
	}
}

func TestSaveConnectionStoresMetadataWithoutPassword(t *testing.T) {
	t.Parallel()

	manager := NewManager(vault.NewMemory(), nil)
	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Local",
		URI:  "mongodb://user:secret@localhost:27017/app",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}

	if saved.ID == "" {
		t.Fatal("expected generated id")
	}

	listed := manager.ListConnections()
	payload, err := json.Marshal(listed)
	if err != nil {
		t.Fatalf("marshal metadata: %v", err)
	}

	if containsAny(string(payload), "secret") {
		t.Fatalf("metadata leaked password: %s", payload)
	}
	if saved.URI != "mongodb://localhost:27017/app" || saved.Username != "user" || !saved.HasPassword {
		t.Fatalf("unexpected normalized metadata: %#v", saved)
	}
}

func TestSaveConnectionAppliesSeparateCredentials(t *testing.T) {
	t.Parallel()

	client := &fakeClient{}
	var connectedURI string
	manager := NewManager(vault.NewMemory(), func(_ context.Context, uri string) (Client, error) {
		connectedURI = uri
		return client, nil
	})

	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name:                   "Authenticated",
		URI:                    "mongodb://localhost:27017/app?replicaSet=rs0",
		Username:               "app user",
		Password:               "s@cret:/",
		AuthenticationDatabase: "admin",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if containsAny(saved.URI, "app user", "s@cret") {
		t.Fatalf("normalized URI leaked credentials: %q", saved.URI)
	}
	if err := manager.Connect(context.Background(), saved.ID); err != nil {
		t.Fatalf("connect: %v", err)
	}

	parsed, err := url.Parse(connectedURI)
	if err != nil {
		t.Fatalf("parse connected uri: %v", err)
	}
	password, hasPassword := parsed.User.Password()
	if parsed.User.Username() != "app user" || !hasPassword || password != "s@cret:/" {
		t.Fatalf("credentials were not preserved safely: %q", connectedURI)
	}
	if parsed.Query().Get("authSource") != "admin" || parsed.Query().Get("replicaSet") != "rs0" {
		t.Fatalf("query options were not preserved: %q", connectedURI)
	}
}

func TestSaveConnectionNormalizesEmbeddedCredentials(t *testing.T) {
	t.Parallel()

	secretStore := vault.NewMemory()
	manager := NewManager(secretStore, nil)
	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Embedded",
		URI:  "mongodb://uri-user:uri-secret@localhost:27017/app?authSource=admin&replicaSet=rs0",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if saved.URI != "mongodb://localhost:27017/app?replicaSet=rs0" {
		t.Fatalf("normalized URI = %q", saved.URI)
	}
	if saved.Username != "uri-user" || saved.AuthenticationDatabase != "admin" || !saved.HasPassword {
		t.Fatalf("unexpected metadata: %#v", saved)
	}
	payload, err := json.Marshal(saved)
	if err != nil {
		t.Fatalf("marshal metadata: %v", err)
	}
	if containsAny(string(payload), "uri-secret") {
		t.Fatalf("metadata leaked password: %s", payload)
	}
	password, err := secretStore.Get(context.Background(), secretKey(saved.ID))
	if err != nil || password != "uri-secret" {
		t.Fatalf("stored password = %q, err = %v", password, err)
	}
}

func TestSaveConnectionRejectsAmbiguousCredentialSources(t *testing.T) {
	t.Parallel()

	manager := NewManager(vault.NewMemory(), nil)
	_, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name:     "Ambiguous",
		URI:      "mongodb://uri-user:uri-secret@localhost:27017/app",
		Username: "form-user",
		Password: "form-secret",
	})
	if err == nil || !strings.Contains(err.Error(), "credentials") {
		t.Fatalf("expected credential-source conflict, got %v", err)
	}
}

func TestSaveConnectionRejectsConflictingAuthenticationDatabase(t *testing.T) {
	t.Parallel()

	manager := NewManager(vault.NewMemory(), nil)
	_, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name:                   "Ambiguous auth source",
		URI:                    "mongodb://localhost:27017/app?authSource=admin",
		AuthenticationDatabase: "users",
	})
	if err == nil || !strings.Contains(err.Error(), "authentication database") {
		t.Fatalf("expected auth-source conflict, got %v", err)
	}
}

func TestEditConnectionKeepsPasswordWhenInputIsBlank(t *testing.T) {
	t.Parallel()

	secretStore := vault.NewMemory()
	manager := NewManager(secretStore, nil)
	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Before", URI: "mongodb://localhost:27017", Username: "user", Password: "secret",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	updated, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		ID: saved.ID, Name: "After", URI: saved.URI, Username: saved.Username,
	})
	if err != nil {
		t.Fatalf("edit connection: %v", err)
	}
	if !updated.HasPassword {
		t.Fatalf("password state was lost: %#v", updated)
	}
	password, err := secretStore.Get(context.Background(), secretKey(saved.ID))
	if err != nil || password != "secret" {
		t.Fatalf("password = %q, err = %v", password, err)
	}
}

func TestEditConnectionCanClearPassword(t *testing.T) {
	t.Parallel()

	secretStore := vault.NewMemory()
	manager := NewManager(secretStore, nil)
	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Before", URI: "mongodb://localhost:27017", Username: "user", Password: "secret",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	updated, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		ID: saved.ID, Name: "After", URI: saved.URI, Username: saved.Username, ClearPassword: true,
	})
	if err != nil {
		t.Fatalf("edit connection: %v", err)
	}
	if updated.HasPassword {
		t.Fatalf("password still marked present: %#v", updated)
	}
	if _, err := secretStore.Get(context.Background(), secretKey(saved.ID)); !errors.Is(err, vault.ErrSecretNotFound) {
		t.Fatalf("password was not deleted: %v", err)
	}
}

func TestNewConnectionWithoutPasswordClearsStaleSecret(t *testing.T) {
	t.Parallel()

	secretStore := vault.NewMemory()
	if err := secretStore.Set(context.Background(), secretKey("reused-id"), "stale-secret"); err != nil {
		t.Fatalf("seed stale secret: %v", err)
	}
	manager := NewManager(secretStore, nil)
	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		ID: "reused-id", Name: "Reused", URI: "mongodb://localhost:27017",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if saved.HasPassword {
		t.Fatalf("stale password was adopted: %#v", saved)
	}
	if _, err := secretStore.Get(context.Background(), secretKey(saved.ID)); !errors.Is(err, vault.ErrSecretNotFound) {
		t.Fatalf("stale password was not removed: %v", err)
	}
}

func TestConnectPingsWithContextTimeout(t *testing.T) {
	t.Parallel()

	client := &fakeClient{}
	var sawDeadline bool
	manager := NewManager(vault.NewMemory(), func(ctx context.Context, uri string) (Client, error) {
		if uri != "mongodb://localhost:27017" {
			t.Fatalf("unexpected uri %q", uri)
		}

		_, sawDeadline = ctx.Deadline()
		return client, nil
	})
	manager.Timeout = 50 * time.Millisecond

	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Local",
		URI:  "mongodb://localhost:27017",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}

	if err := manager.Connect(context.Background(), saved.ID); err != nil {
		t.Fatalf("connect: %v", err)
	}

	if !sawDeadline {
		t.Fatal("expected connector context to include deadline")
	}

	if client.pings != 1 {
		t.Fatalf("expected connect to ping once, got %d", client.pings)
	}
}

func TestDisconnectRemovesActiveClient(t *testing.T) {
	t.Parallel()

	client := &fakeClient{}
	manager := NewManager(vault.NewMemory(), func(context.Context, string) (Client, error) {
		return client, nil
	})

	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Local",
		URI:  "mongodb://localhost:27017",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if err := manager.Connect(context.Background(), saved.ID); err != nil {
		t.Fatalf("connect: %v", err)
	}
	if err := manager.Disconnect(context.Background(), saved.ID); err != nil {
		t.Fatalf("disconnect: %v", err)
	}

	if !client.disconnected {
		t.Fatal("expected active client to disconnect")
	}

	if err := manager.Ping(context.Background(), saved.ID); !errors.Is(err, ErrNotConnected) {
		t.Fatalf("expected ErrNotConnected after disconnect, got %v", err)
	}
}

func TestTestConnectionDoesNotPersistAndAlwaysDisconnects(t *testing.T) {
	t.Parallel()

	repository := NewMemoryRepository()
	client := &fakeClient{}
	manager := NewManagerWithRepository(repository, vault.NewMemory(), func(context.Context, string) (Client, error) {
		return client, nil
	})
	if err := manager.TestConnection(context.Background(), SaveConnectionInput{
		URI: "mongodb://localhost:27017", Username: "user", Password: "secret",
	}); err != nil {
		t.Fatalf("test connection: %v", err)
	}
	connections, err := repository.List(context.Background())
	if err != nil {
		t.Fatalf("list connections: %v", err)
	}
	if len(connections) != 0 {
		t.Fatalf("test connection persisted profiles: %#v", connections)
	}
	if !client.disconnected || client.pings != 1 {
		t.Fatalf("temporary client state: disconnected=%v pings=%d", client.disconnected, client.pings)
	}
}

func TestTestConnectionDisconnectsAfterPingFailure(t *testing.T) {
	t.Parallel()

	pingErr := errors.New("ping failed")
	client := &fakeClient{pingErr: pingErr}
	manager := NewManager(vault.NewMemory(), func(context.Context, string) (Client, error) {
		return client, nil
	})
	err := manager.TestConnection(context.Background(), SaveConnectionInput{URI: "mongodb://localhost:27017"})
	if !errors.Is(err, pingErr) {
		t.Fatalf("expected ping error, got %v", err)
	}
	if !client.disconnected {
		t.Fatal("temporary client was not disconnected after ping failure")
	}
}

func TestDuplicateConnectionDoesNotCopyPassword(t *testing.T) {
	t.Parallel()

	secretStore := vault.NewMemory()
	manager := NewManager(secretStore, nil)
	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Local", URI: "mongodb://localhost:27017", Username: "user", Password: "secret",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	duplicate, err := manager.DuplicateConnection(context.Background(), saved.ID)
	if err != nil {
		t.Fatalf("duplicate connection: %v", err)
	}
	if duplicate.ID == saved.ID || duplicate.Name != "Local Copy" || duplicate.URI != saved.URI || duplicate.Username != saved.Username {
		t.Fatalf("unexpected duplicate: %#v", duplicate)
	}
	if duplicate.HasPassword {
		t.Fatalf("duplicate copied password state: %#v", duplicate)
	}
	if _, err := secretStore.Get(context.Background(), secretKey(duplicate.ID)); !errors.Is(err, vault.ErrSecretNotFound) {
		t.Fatalf("duplicate copied password: %v", err)
	}
}

func TestDeleteConnectionRemovesProfilePasswordAndActiveClient(t *testing.T) {
	t.Parallel()

	repository := NewMemoryRepository()
	secretStore := vault.NewMemory()
	client := &fakeClient{}
	manager := NewManagerWithRepository(repository, secretStore, func(context.Context, string) (Client, error) {
		return client, nil
	})
	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Local", URI: "mongodb://localhost:27017", Username: "user", Password: "secret",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if err := manager.Connect(context.Background(), saved.ID); err != nil {
		t.Fatalf("connect: %v", err)
	}
	if !manager.IsConnected(saved.ID) {
		t.Fatal("connection should be active before delete")
	}
	if err := manager.DeleteConnection(context.Background(), saved.ID); err != nil {
		t.Fatalf("delete connection: %v", err)
	}
	if _, err := repository.Get(context.Background(), saved.ID); !errors.Is(err, ErrConnectionNotFound) {
		t.Fatalf("profile was not deleted: %v", err)
	}
	if _, err := secretStore.Get(context.Background(), secretKey(saved.ID)); !errors.Is(err, vault.ErrSecretNotFound) {
		t.Fatalf("password was not deleted: %v", err)
	}
	if manager.IsConnected(saved.ID) || !client.disconnected {
		t.Fatalf("active client was not removed: active=%v disconnected=%v", manager.IsConnected(saved.ID), client.disconnected)
	}
}

func TestDeleteConnectionKeepsProfileWhenPasswordDeleteFails(t *testing.T) {
	t.Parallel()

	repository := NewMemoryRepository()
	secretStore := &deleteFailingStore{Store: vault.NewMemory(), err: errors.New("keychain unavailable")}
	manager := NewManagerWithRepository(repository, secretStore, nil)
	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Local", URI: "mongodb://localhost:27017", Username: "user", Password: "secret",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	err = manager.DeleteConnection(context.Background(), saved.ID)
	if !errors.Is(err, secretStore.err) {
		t.Fatalf("expected password delete error, got %v", err)
	}
	if _, err := repository.Get(context.Background(), saved.ID); err != nil {
		t.Fatalf("profile was deleted even though password remains: %v", err)
	}
}

func TestDeleteConnectionRestoresPasswordWhenProfileDeleteFails(t *testing.T) {
	t.Parallel()

	deleteErr := errors.New("metadata unavailable")
	repository := &deleteFailingRepository{Repository: NewMemoryRepository(), err: deleteErr}
	secretStore := vault.NewMemory()
	manager := NewManagerWithRepository(repository, secretStore, nil)
	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Local", URI: "mongodb://localhost:27017", Username: "user", Password: "secret",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	err = manager.DeleteConnection(context.Background(), saved.ID)
	if !errors.Is(err, deleteErr) {
		t.Fatalf("expected metadata delete error, got %v", err)
	}
	password, err := secretStore.Get(context.Background(), secretKey(saved.ID))
	if err != nil || password != "secret" {
		t.Fatalf("password was not restored: password=%q err=%v", password, err)
	}
}

type deleteFailingStore struct {
	vault.Store
	err error
}

func (store *deleteFailingStore) Delete(context.Context, string) error {
	return store.err
}

type deleteFailingRepository struct {
	Repository
	err error
}

func (repository *deleteFailingRepository) Delete(context.Context, string) error {
	return repository.err
}

func TestFindDocumentsUsesActiveClient(t *testing.T) {
	t.Parallel()

	raw, err := bson.Marshal(bson.D{{Key: "title", Value: "Arrival"}})
	if err != nil {
		t.Fatalf("marshal document: %v", err)
	}

	client := &fakeClient{documents: []bson.Raw{raw}}
	manager := NewManager(vault.NewMemory(), func(context.Context, string) (Client, error) {
		return client, nil
	})
	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Local",
		URI:  "mongodb://localhost:27017",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if err := manager.Connect(context.Background(), saved.ID); err != nil {
		t.Fatalf("connect: %v", err)
	}

	documents, err := manager.FindDocuments(
		context.Background(),
		saved.ID,
		"sample_mflix",
		"movies",
		FindOptions{Filter: bson.D{}, Limit: 25},
	)
	if err != nil {
		t.Fatalf("find documents: %v", err)
	}
	if len(documents) != 1 || client.findOptions.Limit != 25 {
		t.Fatalf("unexpected find result: documents=%d options=%#v", len(documents), client.findOptions)
	}
}

func TestReplaceDocumentUsesActiveClient(t *testing.T) {
	t.Parallel()

	client := &fakeClient{matched: 1, modified: 1}
	manager := NewManager(vault.NewMemory(), func(context.Context, string) (Client, error) {
		return client, nil
	})
	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Local",
		URI:  "mongodb://localhost:27017",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if err := manager.Connect(context.Background(), saved.ID); err != nil {
		t.Fatalf("connect: %v", err)
	}

	matched, modified, err := manager.ReplaceDocument(
		context.Background(),
		saved.ID,
		"sample_mflix",
		"movies",
		bson.D{{Key: "_id", Value: "movie-1"}},
		bson.D{{Key: "title", Value: "Arrival"}},
	)
	if err != nil {
		t.Fatalf("replace document: %v", err)
	}
	if matched != 1 || modified != 1 || client.replaceFilter == nil || client.replacement == nil {
		t.Fatalf("unexpected replace result: matched=%d modified=%d", matched, modified)
	}
}

func TestManagerUsesInjectedRepository(t *testing.T) {
	t.Parallel()

	repository := NewMemoryRepository()
	secretStore := vault.NewMemory()
	first := NewManagerWithRepository(repository, secretStore, nil)
	saved, err := first.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Shared",
		URI:  "mongodb://localhost:27017",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}

	second := NewManagerWithRepository(repository, secretStore, nil)
	listed := second.ListConnections()
	if len(listed) != 1 || listed[0] != saved {
		t.Fatalf("second manager did not read repository state: %#v", listed)
	}
}

func TestSaveConnectionPreservesCreatedAt(t *testing.T) {
	t.Parallel()

	repository := NewMemoryRepository()
	if err := repository.Save(context.Background(), SavedConnection{
		ID:        "existing",
		Name:      "Before",
		URI:       "mongodb://localhost:27017",
		CreatedAt: "2026-01-02T03:04:05Z",
		UpdatedAt: "2026-01-02T03:04:05Z",
	}); err != nil {
		t.Fatalf("seed repository: %v", err)
	}

	manager := NewManagerWithRepository(repository, vault.NewMemory(), nil)
	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		ID:   "existing",
		Name: "After",
		URI:  "mongodb://localhost:27018",
	})
	if err != nil {
		t.Fatalf("update connection: %v", err)
	}
	if saved.CreatedAt != "2026-01-02T03:04:05Z" {
		t.Fatalf("createdAt changed: %q", saved.CreatedAt)
	}
}

func TestSaveConnectionRemovesNewSecretWhenRepositorySaveFails(t *testing.T) {
	t.Parallel()

	saveErr := errors.New("save metadata")
	repository := &saveFailingRepository{
		Repository: NewMemoryRepository(),
		err:        saveErr,
	}
	secretStore := vault.NewMemory()
	manager := NewManagerWithRepository(repository, secretStore, nil)

	_, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		ID:       "new-connection",
		Name:     "Local",
		URI:      "mongodb://localhost:27017",
		Username: "user",
		Password: "secret",
	})
	if !errors.Is(err, saveErr) {
		t.Fatalf("expected repository save error, got %v", err)
	}
	if _, err := secretStore.Get(context.Background(), secretKey("new-connection")); !errors.Is(err, vault.ErrSecretNotFound) {
		t.Fatalf("new vault secret was not removed: %v", err)
	}
}

func TestSaveConnectionRestoresExistingSecretWhenRepositorySaveFails(t *testing.T) {
	t.Parallel()

	const oldPassword = "old-secret"
	repository := NewMemoryRepository()
	if err := repository.Save(context.Background(), SavedConnection{
		ID:          "existing",
		Name:        "Before",
		URI:         "mongodb://localhost:27017",
		Username:    "user",
		HasPassword: true,
		CreatedAt:   "2026-01-02T03:04:05Z",
		UpdatedAt:   "2026-01-02T03:04:05Z",
	}); err != nil {
		t.Fatalf("seed repository: %v", err)
	}
	secretStore := vault.NewMemory()
	if err := secretStore.Set(context.Background(), secretKey("existing"), oldPassword); err != nil {
		t.Fatalf("seed secret: %v", err)
	}

	saveErr := errors.New("save metadata")
	manager := NewManagerWithRepository(&saveFailingRepository{
		Repository: repository,
		err:        saveErr,
	}, secretStore, nil)
	_, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		ID:       "existing",
		Name:     "After",
		URI:      "mongodb://localhost:27018",
		Username: "user",
		Password: "new-secret",
	})
	if !errors.Is(err, saveErr) {
		t.Fatalf("expected repository save error, got %v", err)
	}
	secret, err := secretStore.Get(context.Background(), secretKey("existing"))
	if err != nil {
		t.Fatalf("read restored secret: %v", err)
	}
	if secret != oldPassword {
		t.Fatalf("secret was not restored: got %q, want %q", secret, oldPassword)
	}
}

func TestSaveConnectionSerializesMetadataAndSecretWrites(t *testing.T) {
	store := &serialCheckingStore{Store: vault.NewMemory()}
	manager := NewManagerWithRepository(NewMemoryRepository(), store, nil)
	start := make(chan struct{})
	var waitGroup sync.WaitGroup

	for index := 0; index < 8; index++ {
		index := index
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			<-start
			_, _ = manager.SaveConnection(context.Background(), SaveConnectionInput{
				ID:       fmt.Sprintf("connection-%d", index),
				Name:     fmt.Sprintf("Connection %d", index),
				URI:      fmt.Sprintf("mongodb://localhost:%d", 27017+index),
				Username: "user",
				Password: fmt.Sprintf("secret-%d", index),
			})
		}()
	}
	close(start)
	waitGroup.Wait()

	if store.concurrent.Load() {
		t.Fatal("connection profile writes crossed the metadata and secret transaction boundary")
	}
}

type serialCheckingStore struct {
	vault.Store
	active     atomic.Int32
	concurrent atomic.Bool
}

func (store *serialCheckingStore) Set(ctx context.Context, key string, value string) error {
	if store.active.Add(1) > 1 {
		store.concurrent.Store(true)
	}
	defer store.active.Add(-1)
	time.Sleep(5 * time.Millisecond)
	return store.Store.Set(ctx, key, value)
}

type saveFailingRepository struct {
	Repository
	err error
}

func (repository *saveFailingRepository) Save(context.Context, SavedConnection) error {
	return repository.err
}

func containsAny(value string, needles ...string) bool {
	for _, needle := range needles {
		if len(needle) > 0 && contains(value, needle) {
			return true
		}
	}

	return false
}

func contains(value string, needle string) bool {
	for index := 0; index+len(needle) <= len(value); index++ {
		if value[index:index+len(needle)] == needle {
			return true
		}
	}

	return false
}
