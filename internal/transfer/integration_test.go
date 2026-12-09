package transfer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bson-desk/internal/connection"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestMongoTransfer(t *testing.T) {
	uri := os.Getenv("BSON_DESK_TEST_MONGODB_URI")
	if uri == "" {
		t.Skip("set BSON_DESK_TEST_MONGODB_URI to run MongoDB integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal("cannot initialize MongoDB integration client")
	}
	db := client.Database("bson_desk_transfer_" + bson.NewObjectID().Hex())
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if err := db.Drop(cleanup); err != nil {
			t.Error("cannot drop MongoDB integration database")
		}
		_ = client.Disconnect(cleanup)
	})
	manager := connection.NewManager(nil, nil)
	saved, err := manager.SaveConnection(ctx, connection.SaveConnectionInput{Name: "integration", URI: uri})
	if err != nil || manager.Connect(ctx, saved.ID) != nil {
		t.Fatal("cannot activate MongoDB integration connection")
	}
	t.Cleanup(func() { _ = manager.Disconnect(context.Background(), saved.ID) })
	svc := NewService(manager)
	target := Target{ConnectionID: saved.ID, Database: db.Name(), Collection: "documents"}
	collection := db.Collection(target.Collection)
	importFile := func(target Target, ctx context.Context, contents string, strategy ImportStrategy, progress func(Progress)) (ImportResult, error) {
		t.Helper()
		path := writeFile(t, contents)
		preview, err := svc.PreflightImport(ctx, target, path)
		if err != nil {
			t.Fatal(err)
		}
		return svc.Import(ctx, target, path, preview, ImportOptions{Strategy: strategy}, progress)
	}
	result, err := importFile(target, ctx, `[{"_id":"one","email":"private-one","rank":1},{"_id":null,"email":"private-null","rank":0}]`, ImportSkip, nil)
	if err != nil || result.Inserted != 2 {
		t.Fatalf("implicit creation: %+v %v", result, err)
	}
	if _, err := collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true).SetName("_id_lookalike"),
	}); err != nil {
		t.Fatal("cannot create integration index")
	}
	result, err = importFile(target, ctx, `[{"_id":"one","email":"private-dup"},{"_id":"two","email":"private-two","rank":2},{"_id":"three","email":"private-two"},{"_id":"never","email":"private-never"}]`, ImportSkip, nil)
	if err == nil || strings.Contains(err.Error(), "private-two") || result.Inserted != 1 || result.Skipped != 1 || result.Failed != 1 || result.Processed != 3 || result.Total != 4 {
		t.Fatalf("duplicate key accounting: %+v %v", result, err)
	}
	result, err = importFile(target, ctx, `[{"_id":"one","email":"private-one","rank":{"$numberLong":"11"}},{"_id":null,"email":"private-null","rank":12},{"_id":"four","email":"private-four","rank":4}]`, ImportReplace, nil)
	if err != nil || result.Replaced != 2 || result.Inserted != 1 {
		t.Fatalf("replace/upsert: %+v %v", result, err)
	}
	result, err = importFile(target, ctx, `{"_id":"one","email":"private-new-id","rank":5}`, ImportRegenerate, nil)
	if err != nil || result.Inserted != 1 {
		t.Fatalf("regenerate: %+v %v", result, err)
	}
	var raw bson.Raw
	if collection.FindOne(ctx, bson.D{{Key: "email", Value: "private-new-id"}}).Decode(&raw) != nil || raw.Lookup("_id").Type != bson.TypeObjectID {
		t.Fatal("regenerate did not assign a fresh ObjectId")
	}
	cancelCtx, stop := context.WithCancel(ctx)
	defer stop()
	result, err = importFile(target, cancelCtx, `[{"_id":"stop-after-this","email":"private-stop"},{"_id":"not-written","email":"private-not-written"}]`, ImportSkip, func(p Progress) {
		if p.Inserted == 1 {
			stop()
		}
	})
	if !errors.Is(err, context.Canceled) || !result.Canceled || result.Inserted != 1 || result.Processed != 1 || result.Unknown != 0 {
		t.Fatalf("cancel import: %+v %v", result, err)
	}

	path := writeFile(t, "original")
	query := ExportOptions{Scope: ScopeQuery, Format: FormatJSONArray, Filter: `{"rank":{"$gte":2}}`, Sort: `{"rank":-1}`, AllowFields: []string{"_id", "rank"}}
	output, err := svc.Export(ctx, target, path, query, nil)
	if err != nil || !output.Committed || output.Written != 5 {
		t.Fatalf("query export: %+v %v", output, err)
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.HasPrefix(string(data), "[\n{\"_id\":null,\"rank\":{\"$numberInt\":\"12\"}}") || !strings.Contains(string(data), `"$numberLong":"11"`) || strings.Contains(string(data), "email") {
		t.Fatal("query export did not preserve sort, canonical types and field selection")
	}
	selected := ExportOptions{Scope: ScopeSelected, Format: FormatNDJSON, Identities: []string{`{"_id":"two"}`, `{"_id":null}`}, DenyFields: []string{"email"}}
	output, err = svc.Export(ctx, target, path, selected, nil)
	if err != nil || !output.Committed || output.Written != 2 {
		t.Fatalf("selected export: %+v %v", output, err)
	}
	data, err = os.ReadFile(path)
	if err != nil || strings.Count(string(data), "\n") != 2 || strings.Contains(string(data), "email") || !strings.Contains(string(data), `"_id":null`) {
		t.Fatal("selected export retained a denied field or missed an identity")
	}

	exportCtx, stopExport := context.WithCancel(ctx)
	defer stopExport()
	output, err = svc.Export(exportCtx, target, path, ExportOptions{Scope: ScopeCollection, Format: FormatNDJSON}, func(p Progress) {
		if p.Written == 1 {
			stopExport()
		}
	})
	if !errors.Is(err, context.Canceled) || !output.Canceled || output.Committed || output.Written != 1 {
		t.Fatalf("cancel export: %+v %v", output, err)
	}
	actual, err := os.ReadFile(path)
	if err != nil || string(actual) != string(data) {
		t.Fatal("canceled export replaced original file")
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Fatal("canceled export left a temporary file")
	}
}
