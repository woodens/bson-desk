package scriptdump

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/event"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestMongoshRestore(t *testing.T) {
	ctx, db, run := dumpTestDB(t)
	name := "orders.\"Q4\"\\notes\n\u6570\u636e"
	coll := db.Collection(name)
	validator := bson.D{
		{Key: "rank", Value: bson.D{{Key: "$type", Value: "long"}}},
		{Key: "group", Value: bson.D{{Key: "$regex", Value: "^open$"}, {Key: "$exists", Value: true}}},
	}
	create := options.CreateCollection().SetValidator(validator).SetValidationAction("error").
		SetCollation(&options.Collation{Locale: "en", Strength: 2})
	if err := db.CreateCollection(ctx, name, create); err != nil {
		t.Fatal("cannot create source:", err)
	}
	if err := db.RunCommand(ctx, bson.D{
		{Key: "createIndexes", Value: name},
		{Key: "indexes", Value: bson.A{
			bson.D{{Key: "name", Value: "rank_group"},
				{Key: "key", Value: bson.D{{Key: "rank", Value: -1}, {Key: "group", Value: 1}}},
				{Key: "unique", Value: true}, {Key: "hidden", Value: true},
				{Key: "partialFilterExpression", Value: bson.D{{Key: "group", Value: "open"}}}},
			bson.D{{Key: "name", Value: "expires"},
				{Key: "key", Value: bson.D{{Key: "date", Value: 1}}},
				{Key: "expireAfterSeconds", Value: 900}, {Key: "sparse", Value: true}},
			bson.D{{Key: "name", Value: "group_message_text"},
				{Key: "key", Value: bson.D{{Key: "group", Value: 1}, {Key: "message", Value: "text"}, {Key: "details", Value: "text"}}},
				{Key: "weights", Value: bson.D{{Key: "message", Value: 3}}},
				{Key: "collation", Value: bson.D{{Key: "locale", Value: "simple"}}}},
		}},
	}).Err(); err != nil {
		t.Fatal("cannot create source indexes:", err)
	}
	const count = 130
	const marker = "quote \" backslash \\ newline \n and separator \u2028; throw 'not code'"
	id := bson.NewObjectID()
	dec, err := bson.ParseDecimal128("12345.06789")
	if err != nil {
		t.Fatal(err)
	}
	docs := []any{bson.D{
		{Key: "_id", Value: id}, {Key: "rank", Value: int64(1<<62 + 9)}, {Key: "group", Value: "open"},
		{Key: "message", Value: marker}, {Key: "date", Value: bson.DateTime(4080374432000)},
		{Key: "nested", Value: bson.A{int32(5), float64(5), dec, bson.Binary{Subtype: 0x80, Data: []byte{0, 255}}}},
		{Key: "regex", Value: bson.Regex{Pattern: "quoted", Options: "i"}},
		{Key: "literal", Value: bson.D{{Key: "$numberInt", Value: "12"}, {Key: "other", Value: true}}},
	}}
	for n := int64(1); n < count; n++ {
		docs = append(docs, bson.D{{Key: "rank", Value: n}, {Key: "group", Value: "open"}})
	}
	docs[1] = bson.D{{Key: "_id", Value: nil}, {Key: "rank", Value: int64(1)}, {Key: "group", Value: "open"}}
	if _, err := coll.InsertMany(ctx, docs); err != nil {
		t.Fatal("cannot seed source:", err)
	}
	var original bson.Raw
	if err := coll.FindOne(ctx, bson.D{{Key: "_id", Value: id}}).Decode(&original); err != nil {
		t.Fatal(err)
	}
	sourceOpts := testCollectionOptions(t, ctx, coll)
	sourceIndexes := testIndexes(t, ctx, coll)

	structurePath := filepath.Join(t.TempDir(), "structure.js")
	dataPath := filepath.Join(t.TempDir(), "data.js")
	for _, tc := range []struct {
		path string
		want Result
	}{
		{structurePath, Result{Indexes: 3}},
		{dataPath, Result{Indexes: 3, Documents: count, IncludesData: true}},
	} {
		got, err := Write(ctx, coll, tc.path, tc.want.IncludesData)
		if err != nil || got != tc.want {
			t.Fatalf("Write = %+v, %v; want %+v", got, err, tc.want)
		}
		contents, err := os.ReadFile(tc.path)
		if err != nil {
			t.Fatal(err)
		}
		script := string(contents)
		if strings.Contains(script, "mongodb://") || strings.Contains(script, "mongodb+srv://") {
			t.Fatal("dump included connection configuration")
		}
		batches := strings.Count(script, "ordered: true, writeConcern:")
		if tc.want.IncludesData && batches < 2 {
			t.Fatal("data dump did not use multiple insert batches")
		}
		if !tc.want.IncludesData && (batches != 0 || strings.Contains(script, "not code")) {
			t.Fatal("structure dump contained documents")
		}
	}

	other := db.Client().Database(db.Name() + "-restore")
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := other.Drop(ctx); err != nil {
			t.Error("cannot drop cross-database restore target")
		}
	})
	if output, err := run(other, dataPath); err != nil {
		t.Fatalf("restore in selected database: %v: %s", err, output)
	}
	if got, err := other.Collection(name).CountDocuments(ctx, bson.D{}); err != nil || got != count {
		t.Fatalf("selected database document count = %d, %v; want %d", got, err, count)
	}
	if got, err := coll.CountDocuments(ctx, bson.D{}); err != nil || got != count {
		t.Fatalf("source database changed during cross-database restore: %d, %v", got, err)
	}

	if err := coll.Drop(ctx); err != nil {
		t.Fatal(err)
	}
	if output, err := run(db, structurePath); err != nil {
		t.Fatalf("restore structure: %v: %s", err, output)
	}
	if got := testCollectionOptions(t, ctx, coll); !bytes.Equal(got, sourceOpts) {
		t.Fatalf("collection options = %s; want %s", got, sourceOpts)
	}
	restoredIndexes := testIndexes(t, ctx, coll)
	if len(restoredIndexes) != len(sourceIndexes) {
		t.Fatalf("restored %d index specs; want %d", len(restoredIndexes), len(sourceIndexes))
	}
	for name, want := range sourceIndexes {
		if got := restoredIndexes[name]; !bytes.Equal(got, want) {
			t.Fatalf("index %s = %s; want %s", name, got, want)
		}
	}
	if got, err := coll.CountDocuments(ctx, bson.D{}); err != nil || got != 0 {
		t.Fatalf("structure document count = %d, %v", got, err)
	}
	if _, err := coll.InsertOne(ctx, bson.D{{Key: "rank", Value: "invalid"}}); err == nil {
		t.Fatal("restored validator did not reject an invalid document")
	}
	if _, err := coll.InsertOne(ctx, bson.D{{Key: "rank", Value: int64(-1)}, {Key: "group", Value: "open"}}); err != nil {
		t.Fatal(err)
	}
	if output, err := run(db, structurePath); err != nil || !strings.Contains(string(output), "already exists") {
		t.Fatalf("structure on existing target: %v: %s", err, output)
	}
	if output, err := run(db, dataPath); err == nil || !strings.Contains(string(output), "already exists") {
		t.Fatalf("data on existing target: %v: %s", err, output)
	}
	if got, err := coll.CountDocuments(ctx, bson.D{{Key: "rank", Value: -1}}); err != nil || got != 1 {
		t.Fatalf("existing sentinel count = %d, %v", got, err)
	}
	if got, err := coll.CountDocuments(ctx, bson.D{}); err != nil || got != 1 {
		t.Fatalf("restore added documents to the existing collection: %d, %v", got, err)
	}

	if err := coll.Drop(ctx); err != nil {
		t.Fatal(err)
	}
	if output, err := run(db, dataPath); err != nil {
		t.Fatalf("restore data: %v: %s", err, output)
	}
	var restored bson.Raw
	if err := coll.FindOne(ctx, bson.D{{Key: "_id", Value: id}}).Decode(&restored); err != nil || !bytes.Equal(restored, original) {
		t.Fatalf("restored BSON = %s, %v; want %s", restored, err, original)
	}
	if got, err := coll.CountDocuments(ctx, bson.D{}); err != nil || got != count {
		t.Fatalf("restored document count = %d, %v; want %d", got, err, count)
	}
	if err := coll.FindOne(ctx, bson.D{{Key: "rank", Value: 1}}).Decode(&restored); err != nil || restored.Lookup("_id").Type != bson.TypeNull {
		t.Fatalf("restore changed a BSON null _id: %s, %v", restored, err)
	}
}

func TestMongoshRestoreEmptyCollection(t *testing.T) {
	ctx, db, run := dumpTestDB(t)
	coll := db.Collection("empty")
	if err := db.CreateCollection(ctx, coll.Name(), options.CreateCollection().SetCapped(true).SetSizeInBytes(4096)); err != nil {
		t.Fatal(err)
	}
	want := testCollectionOptions(t, ctx, coll)
	path := filepath.Join(t.TempDir(), "empty.js")
	if got, err := Write(ctx, coll, path, true); err != nil || got != (Result{IncludesData: true}) {
		t.Fatalf("Write empty collection = %+v, %v", got, err)
	}
	if err := coll.Drop(ctx); err != nil {
		t.Fatal(err)
	}
	if output, err := run(db, path); err != nil {
		t.Fatalf("restore empty: %v: %s", err, output)
	}
	if got := testCollectionOptions(t, ctx, coll); !bytes.Equal(got, want) {
		t.Fatalf("empty collection options = %s; want %s", got, want)
	}
}

func TestWriteInterruptedDuringGetMore(t *testing.T) {
	ctx, db, _ := dumpTestDB(t)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	docs := make([]any, batchDocuments+1)
	for i := range docs {
		docs[i] = bson.D{{Key: "rank", Value: i}}
	}
	if _, err := db.Collection("cancel").InsertMany(ctx, docs); err != nil {
		t.Fatal("cannot seed cancellation collection")
	}
	monitor := &event.CommandMonitor{
		Started: func(_ context.Context, evt *event.CommandStartedEvent) {
			if evt.CommandName == "getMore" {
				cancel()
			}
		},
	}
	client, err := mongo.Connect(options.Client().ApplyURI(os.Getenv("BSON_DESK_TEST_MONGODB_URI")).SetMonitor(monitor))
	if err != nil {
		t.Fatal("cannot initialize monitored client")
	}
	defer client.Disconnect(context.Background())
	dir := t.TempDir()
	path := filepath.Join(dir, "dump.js")
	if err := os.WriteFile(path, []byte("previous"), 0600); err != nil {
		t.Fatal(err)
	}
	result, err := Write(ctx, client.Database(db.Name()).Collection("cancel"), path, true)
	if !errors.Is(err, context.Canceled) || result != (Result{}) {
		t.Fatalf("canceled Write = %+v, %v", result, err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "previous" {
		t.Fatal("canceled dump replaced the destination")
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Fatal("canceled dump left a temporary file")
	}
}

func TestWriteRejectsViewWithoutReplacingDestination(t *testing.T) {
	ctx, db, _ := dumpTestDB(t)
	if err := db.CreateView(ctx, "view", "base", mongo.Pipeline{}); err != nil {
		t.Fatal("cannot create test view")
	}
	path := filepath.Join(t.TempDir(), "dump.js")
	if err := os.WriteFile(path, []byte("previous"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Write(ctx, db.Collection("view"), path, false); err == nil || !strings.Contains(err.Error(), "not views") {
		t.Fatalf("view Write error = %v", err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "previous" {
		t.Fatal("rejected dump replaced the destination")
	}
}

func dumpTestDB(t *testing.T) (context.Context, *mongo.Database, func(*mongo.Database, string) ([]byte, error)) {
	t.Helper()
	uri := os.Getenv("BSON_DESK_TEST_MONGODB_URI")
	if uri == "" {
		t.Skip("set BSON_DESK_TEST_MONGODB_URI to run MongoDB integration tests")
	}
	shell, err := exec.LookPath("mongosh")
	if err != nil {
		t.Fatal("mongosh is required for script dump integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	t.Cleanup(cancel)
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal("cannot initialize integration client")
	}
	db := client.Database("bson-desk_dump-" + bson.NewObjectID().Hex())
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := db.Drop(ctx); err != nil {
			t.Error("cannot drop script dump integration database")
		}
		_ = client.Disconnect(ctx)
	})
	shellHome := t.TempDir()
	return ctx, db, func(target *mongo.Database, path string) ([]byte, error) {
		preamble := "db = db.getSiblingDB(" + jsString(target.Name()) + ")"
		cmd := exec.CommandContext(ctx, shell, "--norc", "--quiet", uri, "--eval", preamble, "--file", path)
		cmd.Env = append(os.Environ(), "HOME="+shellHome, "USERPROFILE="+shellHome)
		return cmd.CombinedOutput()
	}
}

func testCollectionOptions(t *testing.T, ctx context.Context, coll *mongo.Collection) bson.Raw {
	t.Helper()
	got, err := coll.Database().ListCollectionSpecifications(ctx, bson.D{{Key: "name", Value: coll.Name()}})
	if err != nil || len(got) != 1 || got[0].Name != coll.Name() {
		t.Fatalf("expected collection %q, found %d: %v", coll.Name(), len(got), err)
	}
	return got[0].Options
}

func testIndexes(t *testing.T, ctx context.Context, coll *mongo.Collection) map[string]bson.Raw {
	t.Helper()
	cursor, err := coll.Indexes().List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var specs []bson.Raw
	if err := cursor.All(ctx, &specs); err != nil {
		t.Fatal(err)
	}
	out := make(map[string]bson.Raw, len(specs))
	for _, spec := range specs {
		out[spec.Lookup("name").StringValue()] = spec
	}
	return out
}
