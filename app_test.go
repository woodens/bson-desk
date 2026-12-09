package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bson-desk/internal/connection"
	"bson-desk/internal/document"
	"bson-desk/internal/history"
	"bson-desk/internal/vault"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type appFakeClient struct {
	databases   []string
	collections map[string][]string
	documents   []bson.Raw
	disconnects int
	insertedID  any
	deleted     int64
	indexes     []connection.IndexInfo
}

func (client *appFakeClient) ListIndexes(context.Context, string, string) ([]connection.IndexInfo, error) {
	return client.indexes, nil
}

func (client *appFakeClient) CountDocuments(context.Context, string, string, any) (int64, error) {
	return int64(len(client.documents)), nil
}

func (client *appFakeClient) FindOneDocument(context.Context, string, string, any) (bson.Raw, error) {
	if len(client.documents) == 0 {
		return nil, connection.ErrDocumentNotFound
	}
	return client.documents[0], nil
}

func (client *appFakeClient) InsertDocument(context.Context, string, string, any) (any, error) {
	if client.insertedID == nil {
		return "inserted", nil
	}
	return client.insertedID, nil
}

func (client *appFakeClient) DeleteDocument(context.Context, string, string, any) (int64, error) {
	if client.deleted == 0 {
		return 1, nil
	}
	return client.deleted, nil
}

func TestAppConnectsToConfiguredMongoDB(t *testing.T) {
	uri := os.Getenv("BSON_DESK_TEST_MONGODB_URI")
	if uri == "" {
		t.Skip("set BSON_DESK_TEST_MONGODB_URI to run the MongoDB integration test")
	}

	app := newAppWithStorage(t.TempDir(), vault.NewMemory())
	saved, err := app.SaveConnection(connection.SaveConnectionInput{
		Name: "Integration Test",
		URI:  uri,
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}

	if err := app.Connect(saved.ID); err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() {
		_ = app.Disconnect(saved.ID)
	})

	if err := app.Ping(saved.ID); err != nil {
		t.Fatalf("ping: %v", err)
	}

	databases, err := app.ListDatabases(saved.ID)
	if err != nil {
		t.Fatalf("list databases: %v", err)
	}
	if len(databases) == 0 {
		t.Fatal("expected at least one database")
	}

	queriedCollection := false
	for _, databaseName := range databases {
		collections, err := app.ListCollections(saved.ID, databaseName)
		if err != nil {
			t.Fatalf("list collections in %s: %v", databaseName, err)
		}
		if len(collections) == 0 {
			continue
		}

		page, err := app.FindDocuments(document.FindInput{
			ConnectionID: saved.ID,
			Database:     databaseName,
			Collection:   collections[0],
			Filter:       `{}`,
			Limit:        1,
		})
		if err != nil {
			t.Fatalf("find documents in %s.%s: %v", databaseName, collections[0], err)
		}
		if page.Limit != 1 {
			t.Fatalf("expected query limit 1, got %d", page.Limit)
		}
		queriedCollection = true
		break
	}
	if !queriedCollection {
		t.Fatal("expected at least one queryable collection")
	}
}

func (client *appFakeClient) Ping(context.Context) error {
	return nil
}

func (client *appFakeClient) Disconnect(context.Context) error {
	client.disconnects++
	return nil
}

func (client *appFakeClient) ListDatabaseNames(context.Context) ([]string, error) {
	return client.databases, nil
}

func (client *appFakeClient) ListCollectionNames(_ context.Context, database string) ([]string, error) {
	return client.collections[database], nil
}

func (client *appFakeClient) FindDocuments(
	_ context.Context,
	_ string,
	_ string,
	_ connection.FindOptions,
) ([]bson.Raw, error) {
	return client.documents, nil
}

func (client *appFakeClient) ReplaceDocument(
	_ context.Context,
	_ string,
	_ string,
	_ any,
	_ any,
) (int64, int64, error) {
	return 1, 1, nil
}

func TestAppPersistsConnectionsAcrossInstances(t *testing.T) {
	t.Parallel()

	configDirectory := t.TempDir()
	secretStore := vault.NewMemory()
	first := newAppWithStorage(configDirectory, secretStore)
	saved, err := first.SaveConnection(connection.SaveConnectionInput{
		Name: "Persistent", URI: "mongodb://localhost:27017/app", Username: "user", Password: "secret", AuthenticationDatabase: "admin",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}

	second := newAppWithStorage(configDirectory, secretStore)
	connections, err := second.ListConnections()
	if err != nil {
		t.Fatalf("list connections after restart: %v", err)
	}
	if len(connections) != 1 || connections[0] != saved {
		t.Fatalf("persisted connections = %#v, want %#v", connections, saved)
	}
	payload, err := os.ReadFile(filepath.Join(configDirectory, "connections.json"))
	if err != nil {
		t.Fatalf("read connection metadata: %v", err)
	}
	if strings.Contains(string(payload), "secret") {
		t.Fatalf("connection metadata leaked password: %s", payload)
	}
}

func TestAppPreservesCorruptConnectionMetadata(t *testing.T) {
	t.Parallel()

	configDirectory := t.TempDir()
	path := filepath.Join(configDirectory, "connections.json")
	const corrupt = "{not-json"
	if err := os.WriteFile(path, []byte(corrupt), 0o600); err != nil {
		t.Fatalf("write corrupt metadata: %v", err)
	}
	app := newAppWithStorage(configDirectory, vault.NewMemory())
	if _, err := app.ListConnections(); err == nil || !strings.Contains(err.Error(), "connection metadata") {
		t.Fatalf("expected startup metadata error, got %v", err)
	}
	if _, err := app.SaveConnection(connection.SaveConnectionInput{Name: "Blocked", URI: "mongodb://localhost:27017"}); err == nil {
		t.Fatal("save should be blocked while metadata is corrupt")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read corrupt metadata: %v", err)
	}
	if string(after) != corrupt {
		t.Fatalf("corrupt metadata was changed: %q", after)
	}
}

func TestCorruptHistoryCanBeResetWithoutBlockingConnections(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "query-history.json")
	const corrupt = "{not-json"
	if err := os.WriteFile(path, []byte(corrupt), 0o600); err != nil {
		t.Fatal(err)
	}
	app := newAppWithStorage(dir, vault.NewMemory())
	if _, err := app.SaveConnection(connection.SaveConnectionInput{Name: "Local", URI: "mongodb://localhost:27017"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.ListQueryHistory(); err == nil {
		t.Fatal("history corruption was not reported")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != corrupt {
		t.Fatalf("history was changed before reset: %v", err)
	}
	if err := app.ClearQueryHistory(); err != nil {
		t.Fatal(err)
	}
	reopened := newAppWithStorage(dir, vault.NewMemory())
	if entries, err := reopened.ListQueryHistory(); err != nil || len(entries) != 0 {
		t.Fatalf("history after reset = %v, %v", entries, err)
	}
}

func TestAppBindsConnectionLifecycleAndRedactsErrors(t *testing.T) {
	t.Parallel()

	temporaryClient := &appFakeClient{}
	manager := connection.NewManager(vault.NewMemory(), func(_ context.Context, uri string) (connection.Client, error) {
		if strings.Contains(uri, "bad-host") {
			return nil, fmt.Errorf("connect %s: authentication failed", uri)
		}
		return temporaryClient, nil
	})
	app := NewAppWithManager(manager)
	if err := app.TestConnection(connection.SaveConnectionInput{URI: "mongodb://user:secret@localhost:27017"}); err != nil {
		t.Fatalf("test connection: %v", err)
	}
	if temporaryClient.disconnects != 1 {
		t.Fatalf("temporary disconnects = %d, want 1", temporaryClient.disconnects)
	}
	connections, err := app.ListConnections()
	if err != nil || len(connections) != 0 {
		t.Fatalf("test connection persisted data: %#v, %v", connections, err)
	}

	saved, err := app.SaveConnection(connection.SaveConnectionInput{Name: "Local", URI: "mongodb://localhost:27017", Username: "user", Password: "secret"})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	duplicate, err := app.DuplicateConnection(saved.ID)
	if err != nil || duplicate.HasPassword {
		t.Fatalf("duplicate = %#v, err = %v", duplicate, err)
	}
	if err := app.Connect(saved.ID); err != nil {
		t.Fatalf("connect: %v", err)
	}
	if !app.IsConnected(saved.ID) {
		t.Fatal("app did not report active connection")
	}
	if err := app.DeleteConnection(saved.ID); err != nil {
		t.Fatalf("delete connection: %v", err)
	}
	if app.IsConnected(saved.ID) {
		t.Fatal("deleted connection remained active")
	}

	err = app.TestConnection(connection.SaveConnectionInput{URI: "mongodb://user:secret@bad-host:27017"})
	if err == nil || strings.Contains(err.Error(), "user") || strings.Contains(err.Error(), "secret") {
		t.Fatalf("connection error was not redacted: %v", err)
	}
}

func TestAppBindsSafeConnectionMethods(t *testing.T) {
	t.Parallel()

	raw, err := bson.Marshal(bson.D{{Key: "_id", Value: "movie-1"}, {Key: "title", Value: "Arrival"}})
	if err != nil {
		t.Fatalf("marshal document: %v", err)
	}

	manager := connection.NewManager(vault.NewMemory(), func(context.Context, string) (connection.Client, error) {
		return &appFakeClient{
			databases: []string{"sample_mflix"},
			documents: []bson.Raw{raw},
			collections: map[string][]string{
				"sample_mflix": []string{"movies", "comments"},
			},
		}, nil
	})
	app := NewAppWithManager(manager)

	saved, err := app.SaveConnection(connection.SaveConnectionInput{
		Name: "Local",
		URI:  "mongodb://user:secret@localhost:27017/app",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}

	if saved.URI != "mongodb://localhost:27017/app" || saved.Username != "user" || !saved.HasPassword {
		t.Fatalf("unexpected normalized connection %#v", saved)
	}

	listed, err := app.ListConnections()
	if err != nil {
		t.Fatalf("list connections: %v", err)
	}
	if len(listed) != 1 {
		t.Fatalf("expected 1 listed connection, got %d", len(listed))
	}

	if err := app.Connect(saved.ID); err != nil {
		t.Fatalf("connect: %v", err)
	}
	if err := app.Ping(saved.ID); err != nil {
		t.Fatalf("ping: %v", err)
	}

	databases, err := app.ListDatabases(saved.ID)
	if err != nil {
		t.Fatalf("list databases: %v", err)
	}
	if len(databases) != 1 || databases[0] != "sample_mflix" {
		t.Fatalf("unexpected databases: %v", databases)
	}

	collections, err := app.ListCollections(saved.ID, "sample_mflix")
	if err != nil {
		t.Fatalf("list collections: %v", err)
	}
	if len(collections) != 2 || collections[0] != "movies" || collections[1] != "comments" {
		t.Fatalf("unexpected collections: %v", collections)
	}

	page, err := app.FindDocuments(document.FindInput{
		ConnectionID: saved.ID,
		Database:     "sample_mflix",
		Collection:   "movies",
		Filter:       `{}`,
		Limit:        25,
	})
	if err != nil {
		t.Fatalf("find documents: %v", err)
	}
	if page.Count != 1 || page.Limit != 25 {
		t.Fatalf("unexpected document page: %#v", page)
	}
	full, err := app.GetDocument(document.GetInput{
		ConnectionID: saved.ID, Database: "sample_mflix", Collection: "movies", Identity: page.Documents[0].Identity,
	})
	if err != nil || !strings.Contains(full.Document, `"title":"Arrival"`) {
		t.Fatalf("get document: %#v, %v", full, err)
	}
	inserted, err := app.InsertDocument(document.InsertInput{
		ConnectionID: saved.ID, Database: "sample_mflix", Collection: "movies", Document: `{"title":"New"}`,
	})
	if err != nil || !strings.Contains(inserted.Identity, "inserted") {
		t.Fatalf("insert document: %#v, %v", inserted, err)
	}

	updated, err := app.ReplaceDocument(document.ReplaceInput{
		ConnectionID: saved.ID,
		Database:     "sample_mflix",
		Collection:   "movies",
		Identity:     `{ "_id": "movie-1" }`,
		Replacement:  `{ "_id": "movie-1", "title": "Arrival" }`,
	})
	if err != nil {
		t.Fatalf("update document: %v", err)
	}
	if updated.MatchedCount != 1 || updated.ModifiedCount != 1 {
		t.Fatalf("unexpected update result: %#v", updated)
	}
	deleted, err := app.DeleteDocument(document.DeleteInput{
		ConnectionID: saved.ID, Database: "sample_mflix", Collection: "movies", Identity: `{ "_id": "movie-1" }`,
	})
	if err != nil || deleted.DeletedCount != 1 {
		t.Fatalf("delete document: %#v, %v", deleted, err)
	}

	if err := app.Disconnect(saved.ID); err != nil {
		t.Fatalf("disconnect: %v", err)
	}
}

func TestAppRecordsOnlySuccessfulQueries(t *testing.T) {
	t.Parallel()

	raw, err := bson.Marshal(bson.D{{Key: "_id", Value: "item-1"}, {Key: "name", Value: "Item"}})
	if err != nil {
		t.Fatal(err)
	}
	client := &appFakeClient{documents: []bson.Raw{raw}}
	manager := connection.NewManager(vault.NewMemory(), func(context.Context, string) (connection.Client, error) { return client, nil })
	historyRepository := history.NewMemoryRepository()
	app := NewAppWithServices(manager, historyRepository)
	saved, err := app.SaveConnection(connection.SaveConnectionInput{Name: "Local", URI: "mongodb://localhost:27017"})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Connect(saved.ID); err != nil {
		t.Fatal(err)
	}
	input := document.FindInput{ConnectionID: saved.ID, Database: "db", Collection: "items", Filter: `{}`, Limit: 25}
	page, err := app.FindDocuments(input)
	if err != nil || page.Count != 1 {
		t.Fatalf("page=%#v err=%v", page, err)
	}
	entries, err := app.ListQueryHistory()
	if err != nil || len(entries) != 1 || entries[0].Filter != `{}` || entries[0].ResultCount != 1 {
		t.Fatalf("entries=%#v err=%v", entries, err)
	}
	input.Filter = `{"name":`
	if _, err := app.FindDocuments(input); err == nil {
		t.Fatal("expected invalid query error")
	}
	entries, _ = historyRepository.List(context.Background())
	if len(entries) != 1 {
		t.Fatalf("failed query was recorded: %#v", entries)
	}
	if err := app.ClearQueryHistory(); err != nil {
		t.Fatalf("clear query history: %v", err)
	}
	entries, _ = app.ListQueryHistory()
	if len(entries) != 0 {
		t.Fatalf("history was not cleared: %#v", entries)
	}
}

func TestHistoryWriteFailureDoesNotHideSuccessfulQuery(t *testing.T) {
	t.Parallel()

	raw, _ := bson.Marshal(bson.D{{Key: "_id", Value: "item-1"}})
	client := &appFakeClient{documents: []bson.Raw{raw}}
	manager := connection.NewManager(vault.NewMemory(), func(context.Context, string) (connection.Client, error) { return client, nil })
	writeErr := errors.New("disk full")
	app := NewAppWithServices(manager, &appendFailingHistory{Repository: history.NewMemoryRepository(), err: writeErr})
	saved, _ := app.SaveConnection(connection.SaveConnectionInput{Name: "Local", URI: "mongodb://localhost:27017"})
	_ = app.Connect(saved.ID)
	page, err := app.FindDocuments(document.FindInput{ConnectionID: saved.ID, Database: "db", Collection: "items", Filter: `{}`})
	if err != nil || page.Count != 1 {
		t.Fatalf("successful query was hidden: page=%#v err=%v", page, err)
	}
	if _, err := app.ListQueryHistory(); !errors.Is(err, writeErr) {
		t.Fatalf("history warning was not exposed: %v", err)
	}
}

func TestAppListsReadOnlyIndexes(t *testing.T) {
	t.Parallel()

	ttl := int64(60)
	client := &appFakeClient{indexes: []connection.IndexInfo{{Name: "expires", Keys: `{"expiresAt":1}`, ExpireAfterSeconds: &ttl}}}
	manager := connection.NewManager(vault.NewMemory(), func(context.Context, string) (connection.Client, error) { return client, nil })
	app := NewAppWithManager(manager)
	saved, _ := app.SaveConnection(connection.SaveConnectionInput{Name: "Local", URI: "mongodb://localhost:27017"})
	_ = app.Connect(saved.ID)
	indexes, err := app.ListIndexes(document.IndexInput{ConnectionID: saved.ID, Database: "db", Collection: "items"})
	if err != nil || len(indexes) != 1 || indexes[0].Name != "expires" {
		t.Fatalf("indexes=%#v err=%v", indexes, err)
	}
}

type appendFailingHistory struct {
	history.Repository
	err error
}

func (repository *appendFailingHistory) Append(context.Context, history.Entry) error {
	return repository.err
}
