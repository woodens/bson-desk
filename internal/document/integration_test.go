package document

import (
	"context"
	"errors"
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

func TestMongoIntegrationPagedSafeCRUD(t *testing.T) {
	uri := strings.TrimSpace(os.Getenv("BSON_DESK_TEST_MONGODB_URI"))
	if uri == "" {
		t.Skip("set BSON_DESK_TEST_MONGODB_URI to run MongoDB integration tests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	database := "bson_desk_integration_" + time.Now().UTC().Format("20060102150405000000000")
	collection := "documents"
	seedClient, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatalf("connect seed client: %v", err)
	}
	defer seedClient.Disconnect(context.Background())
	defer seedClient.Database(database).Drop(context.Background())

	decimal, err := bson.ParseDecimal128("12345.6789")
	if err != nil {
		t.Fatalf("parse decimal: %v", err)
	}
	when := time.Date(2026, 8, 12, 10, 30, 0, 0, time.UTC)
	_, err = seedClient.Database(database).Collection(collection).InsertMany(ctx, []any{
		bson.D{{Key: "_id", Value: "a"}, {Key: "name", Value: "Alpha"}, {Key: "rank", Value: 1}},
		bson.D{{Key: "_id", Value: "b"}, {Key: "name", Value: "Beta"}, {Key: "rank", Value: 2}, {Key: "hidden", Value: "keep"}, {Key: "when", Value: when}, {Key: "amount", Value: decimal}},
		bson.D{{Key: "_id", Value: "c"}, {Key: "name", Value: "Gamma"}, {Key: "rank", Value: 3}},
	})
	if err != nil {
		t.Fatalf("seed documents: %v", err)
	}
	_, err = seedClient.Database(database).Collection(collection).Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "rank", Value: 1}, {Key: "when", Value: -1}},
			Options: options.Index().SetName("rank_when").SetSparse(true).SetUnique(true),
		},
		{
			Keys:    bson.D{{Key: "when", Value: 1}},
			Options: options.Index().SetName("when_ttl").SetSparse(true).SetExpireAfterSeconds(3600),
		},
	})
	if err != nil {
		t.Fatalf("create integration index: %v", err)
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
	indexes, err := service.ListIndexes(ctx, IndexInput{ConnectionID: saved.ID, Database: database, Collection: collection})
	if err != nil {
		t.Fatalf("list indexes: %v", err)
	}
	foundCompound := false
	foundTTL := false
	for _, index := range indexes {
		if index.Name == "rank_when" {
			foundCompound = index.Keys == `{"rank":1,"when":-1}` && index.Sparse && index.Unique
		}
		if index.Name == "when_ttl" {
			foundTTL = index.Keys == `{"when":1}` && index.Sparse && index.ExpireAfterSeconds != nil && *index.ExpireAfterSeconds == 3600
		}
	}
	if !foundCompound || !foundTTL {
		t.Fatalf("real index metadata not returned: %#v", indexes)
	}

	page, err := service.Find(ctx, FindInput{
		ConnectionID: saved.ID, Database: database, Collection: collection,
		Filter: `{ "rank": { "$gte": 1 } }`, Sort: `{ "rank": -1 }`, Projection: `{ "name": 1, "rank": 1 }`, Skip: 1, Limit: 1,
	})
	if err != nil {
		t.Fatalf("find documents: %v", err)
	}
	if page.Count != 1 || page.Total != 3 || !strings.Contains(page.Documents[0].Document, `"name":"Beta"`) {
		t.Fatalf("unexpected query page: %#v", page)
	}

	full, err := service.Get(ctx, GetInput{ConnectionID: saved.ID, Database: database, Collection: collection, Identity: page.Documents[0].Identity})
	if err != nil {
		t.Fatalf("get full document: %v", err)
	}
	if !strings.Contains(full.Document, `"hidden":"keep"`) || !strings.Contains(full.Document, `"$date"`) || !strings.Contains(full.Document, `"$numberDecimal"`) {
		t.Fatalf("full document lost hidden or BSON-typed fields: %s", full.Document)
	}

	result, err := service.Replace(ctx, ReplaceInput{
		ConnectionID: saved.ID, Database: database, Collection: collection, Identity: full.Identity,
		Replacement: strings.Replace(full.Document, `"name":"Beta"`, `"name":"Beta updated"`, 1),
	})
	if err != nil || result.MatchedCount != 1 {
		t.Fatalf("replace result=%#v err=%v", result, err)
	}
	var stored bson.Raw
	if err := seedClient.Database(database).Collection(collection).FindOne(ctx, bson.D{{Key: "_id", Value: "b"}}).Decode(&stored); err != nil {
		t.Fatalf("load replaced document: %v", err)
	}
	if stored.Lookup("hidden").StringValue() != "keep" || stored.Lookup("when").Type != bson.TypeDateTime || stored.Lookup("amount").Type != bson.TypeDecimal128 {
		t.Fatalf("replace changed hidden or BSON-typed fields: %s", stored.String())
	}

	inserted, err := service.Insert(ctx, InsertInput{ConnectionID: saved.ID, Database: database, Collection: collection, Document: `{"name":"Inserted","when":{"$date":"2026-08-12T11:00:00Z"}}`})
	if err != nil {
		t.Fatalf("insert document: %v", err)
	}
	if _, err := service.Get(ctx, GetInput{ConnectionID: saved.ID, Database: database, Collection: collection, Identity: inserted.Identity}); err != nil {
		t.Fatalf("get inserted document: %v", err)
	}
	deleted, err := service.Delete(ctx, DeleteInput{ConnectionID: saved.ID, Database: database, Collection: collection, Identity: inserted.Identity})
	if err != nil || deleted.DeletedCount != 1 {
		t.Fatalf("delete result=%#v err=%v", deleted, err)
	}
	_, err = service.Get(ctx, GetInput{ConnectionID: saved.ID, Database: database, Collection: collection, Identity: inserted.Identity})
	if !errors.Is(err, ErrDocumentStale) {
		t.Fatalf("deleted document should be stale, got %v", err)
	}
}
