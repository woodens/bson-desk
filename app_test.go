package main

import (
	"context"
	"os"
	"testing"

	"bson-desk/internal/connection"
	"bson-desk/internal/document"
	"bson-desk/internal/vault"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type appFakeClient struct {
	databases   []string
	collections map[string][]string
	documents   []bson.Raw
}

func TestAppConnectsToConfiguredMongoDB(t *testing.T) {
	uri := os.Getenv("BSON_DESK_TEST_MONGODB_URI")
	if uri == "" {
		t.Skip("set BSON_DESK_TEST_MONGODB_URI to run the MongoDB integration test")
	}

	app := NewApp()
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

func TestAppBindsSafeConnectionMethods(t *testing.T) {
	t.Parallel()

	raw, err := bson.Marshal(bson.D{{Key: "title", Value: "Arrival"}})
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

	listed := app.ListConnections()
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

	updated, err := app.UpdateDocument(document.UpdateInput{
		ConnectionID: saved.ID,
		Database:     "sample_mflix",
		Collection:   "movies",
		Filter:       `{ "_id": "movie-1" }`,
		Replacement:  `{ "_id": "movie-1", "title": "Arrival" }`,
	})
	if err != nil {
		t.Fatalf("update document: %v", err)
	}
	if updated.MatchedCount != 1 || updated.ModifiedCount != 1 {
		t.Fatalf("unexpected update result: %#v", updated)
	}

	if err := app.Disconnect(saved.ID); err != nil {
		t.Fatalf("disconnect: %v", err)
	}
}
