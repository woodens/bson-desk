package document

import (
	"context"
	"errors"
	"strings"
	"testing"

	"bson-desk/internal/connection"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type fakeRawReader struct {
	documents     []bson.Raw
	total         int64
	findOne       bson.Raw
	findOneErr    error
	options       connection.FindOptions
	countFilter   any
	replaceFilter any
	replacement   any
	matched       int64
	modified      int64
	insertedID    any
	insertCalls   int
	deleteFilter  any
	deleted       int64
	indexes       []connection.IndexInfo
}

func (reader *fakeRawReader) ListIndexes(context.Context, string, string, string) ([]connection.IndexInfo, error) {
	return reader.indexes, nil
}

func (reader *fakeRawReader) FindDocuments(
	_ context.Context,
	_ string,
	_ string,
	_ string,
	options connection.FindOptions,
) ([]bson.Raw, error) {
	reader.options = options
	return reader.documents, nil
}

func (reader *fakeRawReader) CountDocuments(
	_ context.Context,
	_ string,
	_ string,
	_ string,
	filter any,
) (int64, error) {
	reader.countFilter = filter
	return reader.total, nil
}

func (reader *fakeRawReader) FindOneDocument(
	_ context.Context,
	_ string,
	_ string,
	_ string,
	_ any,
) (bson.Raw, error) {
	return reader.findOne, reader.findOneErr
}

func (reader *fakeRawReader) InsertDocument(
	_ context.Context,
	_ string,
	_ string,
	_ string,
	_ any,
) (any, error) {
	reader.insertCalls++
	return reader.insertedID, nil
}

func (reader *fakeRawReader) ReplaceDocument(
	_ context.Context,
	_ string,
	_ string,
	_ string,
	filter any,
	replacement any,
) (int64, int64, error) {
	reader.replaceFilter = filter
	reader.replacement = replacement
	return reader.matched, reader.modified, nil
}

func (reader *fakeRawReader) DeleteDocument(
	_ context.Context,
	_ string,
	_ string,
	_ string,
	filter any,
) (int64, error) {
	reader.deleteFilter = filter
	return reader.deleted, nil
}

func TestFindParsesFilterAndReturnsRelaxedExtendedJSON(t *testing.T) {
	t.Parallel()

	objectID := bson.NewObjectID()
	raw, err := bson.Marshal(bson.D{
		{Key: "_id", Value: objectID},
		{Key: "title", Value: "Arrival"},
		{Key: "year", Value: int32(2016)},
	})
	if err != nil {
		t.Fatalf("marshal document: %v", err)
	}

	reader := &fakeRawReader{documents: []bson.Raw{raw}, total: 73}
	service := NewService(reader)
	page, err := service.Find(context.Background(), FindInput{
		ConnectionID: "local",
		Database:     "sample_mflix",
		Collection:   "movies",
		Filter:       `{ "year": { "$gte": 2000 } }`,
	})
	if err != nil {
		t.Fatalf("find documents: %v", err)
	}

	if reader.options.Limit != DefaultLimit {
		t.Fatalf("expected default limit %d, got %d", DefaultLimit, reader.options.Limit)
	}
	filter, ok := reader.options.Filter.(bson.D)
	if !ok || len(filter) != 1 || filter[0].Key != "year" {
		t.Fatalf("unexpected parsed filter: %#v", reader.options.Filter)
	}
	if reader.options.Sort != nil || reader.options.Projection != nil {
		t.Fatalf("expected empty sort and projection to remain nil: %#v", reader.options)
	}
	if page.Count != 1 || page.Total != 73 || len(page.Documents) != 1 {
		t.Fatalf("unexpected page: %#v", page)
	}
	if !contains(page.Documents[0].Identity, `"$oid"`) || !contains(page.Documents[0].Document, `"Arrival"`) {
		t.Fatalf("expected Extended JSON row, got %#v", page.Documents[0])
	}
}

func TestFindReturnsToLastPageAfterResultsShrink(t *testing.T) {
	reader := &fakeRawReader{total: 49}
	page, err := NewService(reader).Find(context.Background(), FindInput{
		ConnectionID: "local", Database: "db", Collection: "items", Skip: 50, Limit: 25,
	})
	if err != nil || page.Skip != 25 || reader.options.Skip != 25 {
		t.Fatalf("expected last valid page, got page=%#v options=%#v err=%v", page, reader.options, err)
	}
}

func TestFindRejectsProjectionThatExcludesID(t *testing.T) {
	t.Parallel()

	service := NewService(&fakeRawReader{})
	_, err := service.Find(context.Background(), FindInput{
		ConnectionID: "local", Database: "db", Collection: "items", Filter: `{}`, Projection: `{ "_id": 0, "name": 1 }`,
	})
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "projection") || !strings.Contains(err.Error(), "_id") {
		t.Fatalf("expected projection identity error, got %v", err)
	}
}

func TestGetReturnsCompleteDocumentByExactIdentity(t *testing.T) {
	t.Parallel()

	raw, err := bson.Marshal(bson.D{{Key: "_id", Value: "a"}, {Key: "visible", Value: true}, {Key: "hidden", Value: "preserved"}})
	if err != nil {
		t.Fatal(err)
	}
	result, err := NewService(&fakeRawReader{findOne: raw}).Get(context.Background(), GetInput{
		ConnectionID: "local", Database: "db", Collection: "items", Identity: `{"_id":"a"}`,
	})
	if err != nil || !strings.Contains(result.Document, `"hidden":"preserved"`) || result.Identity != `{"_id":"a"}` {
		t.Fatalf("result=%#v err=%v", result, err)
	}
}

func TestGetReturnsTypedStaleError(t *testing.T) {
	t.Parallel()

	_, err := NewService(&fakeRawReader{findOneErr: connection.ErrDocumentNotFound}).Get(context.Background(), GetInput{
		ConnectionID: "local", Database: "db", Collection: "items", Identity: `{"_id":"missing"}`,
	})
	if !errors.Is(err, ErrDocumentStale) {
		t.Fatalf("expected stale error, got %v", err)
	}
}

func TestIdentityRequiresExactlyOneIDField(t *testing.T) {
	t.Parallel()

	service := NewService(&fakeRawReader{})
	for _, identity := range []string{`{}`, `{"_id":"a","name":"b"}`, `{"name":"b"}`} {
		_, err := service.Get(context.Background(), GetInput{ConnectionID: "local", Database: "db", Collection: "items", Identity: identity})
		if err == nil {
			t.Fatalf("identity %s should be rejected", identity)
		}
	}
}

func TestFindParsesAdvancedOptions(t *testing.T) {
	t.Parallel()

	reader := &fakeRawReader{total: 73}
	service := NewService(reader)
	_, err := service.Find(context.Background(), FindInput{
		ConnectionID: "local",
		Database:     "sample_mflix",
		Collection:   "movies",
		Filter:       `{}`,
		Sort:         `{ "year": -1 }`,
		Projection:   `{ "title": 1, "year": 1 }`,
		Skip:         20,
		Limit:        25,
	})
	if err != nil {
		t.Fatalf("find documents: %v", err)
	}

	sort, sortOK := reader.options.Sort.(bson.D)
	projection, projectionOK := reader.options.Projection.(bson.D)
	if !sortOK || len(sort) != 1 || sort[0].Key != "year" {
		t.Fatalf("unexpected sort: %#v", reader.options.Sort)
	}
	if !projectionOK || len(projection) != 2 {
		t.Fatalf("unexpected projection: %#v", reader.options.Projection)
	}
	if reader.options.Skip != 20 || reader.options.Limit != 25 {
		t.Fatalf("unexpected paging options: %#v", reader.options)
	}
}

func TestFindRejectsInvalidExtendedJSON(t *testing.T) {
	t.Parallel()

	service := NewService(&fakeRawReader{})
	_, err := service.Find(context.Background(), FindInput{
		ConnectionID: "local",
		Database:     "sample_mflix",
		Collection:   "movies",
		Filter:       `{ "year": `,
	})
	if err == nil {
		t.Fatal("expected invalid filter error")
	}
}

func TestFindCapsLimit(t *testing.T) {
	t.Parallel()

	reader := &fakeRawReader{}
	service := NewService(reader)
	_, err := service.Find(context.Background(), FindInput{
		ConnectionID: "local",
		Database:     "sample_mflix",
		Collection:   "movies",
		Filter:       `{}`,
		Limit:        MaxLimit + 1,
	})
	if err != nil {
		t.Fatalf("find documents: %v", err)
	}
	if reader.options.Limit != MaxLimit {
		t.Fatalf("expected max limit %d, got %d", MaxLimit, reader.options.Limit)
	}
}

func TestFindRejectsNegativeSkip(t *testing.T) {
	t.Parallel()

	service := NewService(&fakeRawReader{})
	_, err := service.Find(context.Background(), FindInput{
		ConnectionID: "local",
		Database:     "sample_mflix",
		Collection:   "movies",
		Filter:       `{}`,
		Skip:         -1,
	})
	if err == nil {
		t.Fatal("expected negative skip error")
	}
}

func TestReplaceUsesOriginalIdentityAndRemovesReplacementID(t *testing.T) {
	t.Parallel()

	reader := &fakeRawReader{matched: 1, modified: 1}
	service := NewService(reader)
	result, err := service.Replace(context.Background(), ReplaceInput{
		ConnectionID: "local",
		Database:     "sample_mflix",
		Collection:   "movies",
		Identity:     `{ "_id": { "$oid": "573a1390f29313caabcd42e8" } }`,
		Replacement:  `{ "_id": { "$oid": "573a1390f29313caabcd42e9" }, "title": "Arrival" }`,
	})
	if err != nil {
		t.Fatalf("update document: %v", err)
	}
	if result.MatchedCount != 1 || result.ModifiedCount != 1 {
		t.Fatalf("unexpected update result: %#v", result)
	}
	filter, filterOK := reader.replaceFilter.(bson.D)
	replacement, replacementOK := reader.replacement.(bson.D)
	if !filterOK || len(filter) != 1 || filter[0].Key != "_id" {
		t.Fatalf("unexpected update filter: %#v", reader.replaceFilter)
	}
	equality, ok := filter[0].Value.(bson.D)
	originalID, _ := bson.ObjectIDFromHex("573a1390f29313caabcd42e8")
	if !ok || len(equality) != 1 || equality[0].Key != "$eq" || equality[0].Value != originalID {
		t.Fatalf("expected literal match on original identity: %#v", filter)
	}
	if !replacementOK || len(replacement) != 1 || replacement[0].Key != "title" {
		t.Fatalf("unexpected replacement: %#v", reader.replacement)
	}
}

func TestReplaceReturnsStaleWhenNoDocumentMatched(t *testing.T) {
	t.Parallel()

	_, err := NewService(&fakeRawReader{}).Replace(context.Background(), ReplaceInput{
		ConnectionID: "local", Database: "db", Collection: "items", Identity: `{"_id":"missing"}`, Replacement: `{"name":"Updated"}`,
	})
	if !errors.Is(err, ErrDocumentStale) {
		t.Fatalf("expected stale error, got %v", err)
	}
}

func TestReplaceRejectsOperatorDocument(t *testing.T) {
	t.Parallel()

	service := NewService(&fakeRawReader{})
	_, err := service.Replace(context.Background(), ReplaceInput{
		ConnectionID: "local",
		Database:     "sample_mflix",
		Collection:   "movies",
		Identity:     `{ "_id": "movie-1" }`,
		Replacement:  `{ "$set": { "title": "Arrival" } }`,
	})
	if err == nil {
		t.Fatal("expected replacement operator error")
	}
}

func TestInsertReturnsCanonicalIdentity(t *testing.T) {
	t.Parallel()

	reader := &fakeRawReader{insertedID: bson.NewObjectID()}
	result, err := NewService(reader).Insert(context.Background(), InsertInput{
		ConnectionID: "local", Database: "db", Collection: "items", Document: `{"name":"New"}`,
	})
	if err != nil || !strings.Contains(result.Identity, `"$oid"`) || reader.insertCalls != 1 {
		t.Fatalf("result=%#v calls=%d err=%v", result, reader.insertCalls, err)
	}
}

func TestInvalidInsertDoesNotWrite(t *testing.T) {
	t.Parallel()

	reader := &fakeRawReader{}
	_, err := NewService(reader).Insert(context.Background(), InsertInput{
		ConnectionID: "local", Database: "db", Collection: "items", Document: `{"name":`,
	})
	if err == nil || reader.insertCalls != 0 {
		t.Fatalf("err=%v calls=%d", err, reader.insertCalls)
	}
}

func TestDeleteUsesOneExactIdentity(t *testing.T) {
	t.Parallel()

	reader := &fakeRawReader{deleted: 1}
	result, err := NewService(reader).Delete(context.Background(), DeleteInput{
		ConnectionID: "local", Database: "db", Collection: "items", Identity: `{"_id":"a"}`,
	})
	filter, ok := reader.deleteFilter.(bson.D)
	if err != nil || result.DeletedCount != 1 || !ok || len(filter) != 1 || filter[0].Key != "_id" {
		t.Fatalf("result=%#v filter=%#v err=%v", result, reader.deleteFilter, err)
	}
}

func TestDeleteReturnsStaleWhenNothingDeleted(t *testing.T) {
	t.Parallel()

	_, err := NewService(&fakeRawReader{}).Delete(context.Background(), DeleteInput{
		ConnectionID: "local", Database: "db", Collection: "items", Identity: `{"_id":"missing"}`,
	})
	if !errors.Is(err, ErrDocumentStale) {
		t.Fatalf("expected stale error, got %v", err)
	}
}

func TestListIndexesPreservesOrderedKeysAndOptions(t *testing.T) {
	t.Parallel()

	ttl := int64(3600)
	reader := &fakeRawReader{indexes: []connection.IndexInfo{{
		Name: "tenant_created", Keys: `{"tenant":1,"createdAt":-1}`, Unique: true, Sparse: true, ExpireAfterSeconds: &ttl,
	}}}
	indexes, err := NewService(reader).ListIndexes(context.Background(), IndexInput{
		ConnectionID: "local", Database: "db", Collection: "items",
	})
	if err != nil || len(indexes) != 1 || indexes[0].Keys != `{"tenant":1,"createdAt":-1}` || !indexes[0].Unique || !indexes[0].Sparse || indexes[0].ExpireAfterSeconds == nil || *indexes[0].ExpireAfterSeconds != 3600 {
		t.Fatalf("indexes=%#v err=%v", indexes, err)
	}
}

func contains(value string, needle string) bool {
	for index := 0; index+len(needle) <= len(value); index++ {
		if value[index:index+len(needle)] == needle {
			return true
		}
	}

	return false
}
