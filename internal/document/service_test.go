package document

import (
	"context"
	"testing"

	"bson-desk/internal/connection"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type fakeRawReader struct {
	documents     []bson.Raw
	options       connection.FindOptions
	replaceFilter any
	replacement   any
	matched       int64
	modified      int64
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

	reader := &fakeRawReader{documents: []bson.Raw{raw}}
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
	if page.Count != 1 || len(page.Documents) != 1 {
		t.Fatalf("unexpected page: %#v", page)
	}
	if !contains(page.Documents[0], `"$oid"`) || !contains(page.Documents[0], `"Arrival"`) {
		t.Fatalf("expected relaxed Extended JSON, got %s", page.Documents[0])
	}
}

func TestFindParsesAdvancedOptions(t *testing.T) {
	t.Parallel()

	reader := &fakeRawReader{}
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

func TestUpdateParsesFilterAndReplacement(t *testing.T) {
	t.Parallel()

	reader := &fakeRawReader{matched: 1, modified: 1}
	service := NewService(reader)
	result, err := service.Update(context.Background(), UpdateInput{
		ConnectionID: "local",
		Database:     "sample_mflix",
		Collection:   "movies",
		Filter:       `{ "_id": { "$oid": "573a1390f29313caabcd42e8" } }`,
		Replacement:  `{ "_id": { "$oid": "573a1390f29313caabcd42e8" }, "title": "Arrival" }`,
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
	if !replacementOK || len(replacement) != 2 {
		t.Fatalf("unexpected replacement: %#v", reader.replacement)
	}
}

func TestUpdateRejectsOperatorDocument(t *testing.T) {
	t.Parallel()

	service := NewService(&fakeRawReader{})
	_, err := service.Update(context.Background(), UpdateInput{
		ConnectionID: "local",
		Database:     "sample_mflix",
		Collection:   "movies",
		Filter:       `{ "_id": "movie-1" }`,
		Replacement:  `{ "$set": { "title": "Arrival" } }`,
	})
	if err == nil {
		t.Fatal("expected replacement operator error")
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
