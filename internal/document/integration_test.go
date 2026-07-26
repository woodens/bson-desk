package document

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"bson-desk/internal/connection"
	"bson-desk/internal/vault"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestMongoIntegrationFindAndUpdate(t *testing.T) {
	uri := strings.TrimSpace(os.Getenv("BSON_DESK_TEST_MONGODB_URI"))
	if uri == "" {
		t.Skip("set BSON_DESK_TEST_MONGODB_URI to run MongoDB integration tests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	database := "bson_desk_integration_" + time.Now().UTC().Format("20060102150405")
	collection := "documents"
	seedClient, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatalf("connect seed client: %v", err)
	}
	defer seedClient.Disconnect(context.Background())
	defer seedClient.Database(database).Drop(context.Background())

	_, err = seedClient.Database(database).Collection(collection).InsertMany(ctx, []any{
		bson.D{{Key: "_id", Value: "a"}, {Key: "name", Value: "Alpha"}, {Key: "rank", Value: 1}},
		bson.D{{Key: "_id", Value: "b"}, {Key: "name", Value: "Beta"}, {Key: "rank", Value: 2}},
		bson.D{{Key: "_id", Value: "c"}, {Key: "name", Value: "Gamma"}, {Key: "rank", Value: 3}},
	})
	if err != nil {
		t.Fatalf("seed documents: %v", err)
	}

	manager := connection.NewManager(vault.NewMemory(), nil)
	saved, err := manager.SaveConnection(ctx, connection.SaveConnectionInput{Name: "integration", URI: uri})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if err := manager.Connect(ctx, saved.ID); err != nil {
		t.Fatalf("connect manager: %v", err)
	}
	defer manager.Disconnect(context.Background(), saved.ID)

	service := NewService(manager)
	page, err := service.Find(ctx, FindInput{
		ConnectionID: saved.ID,
		Database:     database,
		Collection:   collection,
		Filter:       `{ "rank": { "$gte": 1 } }`,
		Sort:         `{ "rank": -1 }`,
		Projection:   `{ "name": 1, "rank": 1 }`,
		Skip:         1,
		Limit:        1,
	})
	if err != nil {
		t.Fatalf("find documents: %v", err)
	}
	if page.Count != 1 || !strings.Contains(page.Documents[0], `"name":"Beta"`) {
		t.Fatalf("unexpected query page: %#v", page)
	}

	result, err := service.Update(ctx, UpdateInput{
		ConnectionID: saved.ID,
		Database:     database,
		Collection:   collection,
		Filter:       `{ "_id": "b" }`,
		Replacement:  `{ "_id": "b", "name": "Beta updated", "rank": 2 }`,
	})
	if err != nil {
		t.Fatalf("update document: %v", err)
	}
	if result.MatchedCount != 1 || result.ModifiedCount != 1 {
		t.Fatalf("unexpected update result: %#v", result)
	}

	updated, err := service.Find(ctx, FindInput{
		ConnectionID: saved.ID,
		Database:     database,
		Collection:   collection,
		Filter:       `{ "_id": "b" }`,
		Limit:        1,
	})
	if err != nil {
		t.Fatalf("find updated document: %v", err)
	}
	if updated.Count != 1 || !strings.Contains(updated.Documents[0], `"name":"Beta updated"`) {
		t.Fatalf("updated document not returned: %#v", updated)
	}
}
