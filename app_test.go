package main

import (
	"context"
	"testing"

	"bson-desk/internal/connection"
	"bson-desk/internal/vault"
)

type appFakeClient struct {
	databases   []string
	collections map[string][]string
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

func TestAppBindsSafeConnectionMethods(t *testing.T) {
	t.Parallel()

	manager := connection.NewManager(vault.NewMemory(), func(context.Context, string) (connection.Client, error) {
		return &appFakeClient{
			databases: []string{"sample_mflix"},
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

	if saved.RedactedURI != "mongodb://<credentials>@localhost:27017/app" {
		t.Fatalf("unexpected redacted URI %q", saved.RedactedURI)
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

	if err := app.Disconnect(saved.ID); err != nil {
		t.Fatalf("disconnect: %v", err)
	}
}
