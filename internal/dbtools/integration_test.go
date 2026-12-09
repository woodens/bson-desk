package dbtools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestDatabaseToolsRoundTrip(t *testing.T) {
	uri := os.Getenv("BSON_DESK_TEST_MONGODB_URI")
	if uri == "" {
		t.Skip("set BSON_DESK_TEST_MONGODB_URI")
	}
	for _, tool := range []Tool{Dump, Restore, Export, Import} {
		if _, err := executable(tool); err != nil {
			t.Skip(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal(err)
	}
	id := strings.ReplaceAll(uuid.NewString(), "-", "")
	source, dest := client.Database("bson_desk_tool_a_"+id), client.Database("bson_desk_tool_b_"+id)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = source.Drop(ctx)
		_ = dest.Drop(ctx)
		_ = client.Disconnect(ctx)
	})
	const collection = "items"
	objectID := bson.NewObjectID()
	if _, err := source.Collection(collection).InsertOne(ctx, bson.D{{Key: "_id", Value: objectID}, {Key: "value", Value: int64(9007199254740993)}}); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "sample.archive")
	if result, err := Write(ctx, uri, Options{Tool: Dump, Database: source.Name()}, archive); err != nil {
		t.Fatalf("dump: %v %s", err, result.Output)
	}
	if _, _, err := Prepare(ctx, uri, Options{Tool: Restore, Database: dest.Name(), SourceDatabase: "missing"}, archive); err == nil {
		t.Fatal("a source database missing from the archive was confirmable")
	}
	plan, preview, err := Prepare(ctx, uri, Options{Tool: Restore, Database: dest.Name(), SourceDatabase: source.Name()}, archive)
	if err != nil || !strings.Contains(preview.Output, source.Name()+"."+collection) {
		t.Fatalf("archive preview: %v %s", err, preview.Output)
	}
	if count, err := dest.Collection(collection).CountDocuments(ctx, bson.D{}); err != nil || count != 0 {
		t.Fatalf("dry run wrote documents: %d %v", count, err)
	}
	if result, err := plan.Run(ctx, uri, preview.Phrase); err != nil {
		t.Fatalf("restore: %v %s", err, result.Output)
	}
	var a bson.Raw
	if err := dest.Collection(collection).FindOne(ctx, bson.D{{Key: "_id", Value: objectID}}).Decode(&a); err != nil {
		t.Fatal(err)
	}
	if a.Lookup("value").Int64() != 9007199254740993 {
		t.Fatal("restore changed the BSON number")
	}
	if _, err := dest.Collection(collection).InsertOne(ctx, bson.D{{Key: "_id", Value: "existing"}}); err != nil {
		t.Fatal(err)
	}
	_, preview, err = Prepare(ctx, uri, Options{Tool: Restore, Database: dest.Name(), SourceDatabase: source.Name(), Drop: true}, archive)
	if err != nil || preview.Phrase != "RESTORE DROP "+dest.Name() {
		t.Fatalf("destructive restore preview: %v %+v", err, preview)
	}
	if count, err := dest.Collection(collection).CountDocuments(ctx, bson.D{}); err != nil || count != 2 {
		t.Fatalf("destructive dry run changed existing documents: %d %v", count, err)
	}
	jsonPath := filepath.Join(t.TempDir(), "sample.jsonl")
	if result, err := Write(ctx, uri, Options{Tool: Export, Database: source.Name(), Collection: collection, Format: "json"}, jsonPath); err != nil {
		t.Fatalf("export: %v %s", err, result.Output)
	}
	imported := dest.Collection("from_file")
	plan, preview, err = Prepare(ctx, uri, Options{Tool: Import, Database: dest.Name(), Collection: imported.Name(), Format: "json"}, jsonPath)
	if err != nil || !strings.Contains(preview.Output, "9007199254740993") {
		t.Fatalf("import preview did not show the source sample: %v %+v", err, preview)
	}
	if result, err := plan.Run(ctx, uri, preview.Phrase); err != nil {
		t.Fatalf("import: %v %s", err, result.Output)
	}
	if err := imported.FindOne(ctx, bson.D{{Key: "_id", Value: objectID}}).Decode(&a); err != nil || a.Lookup("value").Int64() != 9007199254740993 {
		t.Fatalf("import did not preserve the BSON document: %v", err)
	}
}
