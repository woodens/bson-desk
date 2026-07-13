package document

import (
	"context"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type fakeRawReader struct {
	documents []bson.Raw
	filter    any
	limit     int64
}

func (reader *fakeRawReader) FindDocuments(
	_ context.Context,
	_ string,
	_ string,
	_ string,
	filter any,
	limit int64,
) ([]bson.Raw, error) {
	reader.filter = filter
	reader.limit = limit
	return reader.documents, nil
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

	if reader.limit != DefaultLimit {
		t.Fatalf("expected default limit %d, got %d", DefaultLimit, reader.limit)
	}
	filter, ok := reader.filter.(bson.D)
	if !ok || len(filter) != 1 || filter[0].Key != "year" {
		t.Fatalf("unexpected parsed filter: %#v", reader.filter)
	}
	if page.Count != 1 || len(page.Documents) != 1 {
		t.Fatalf("unexpected page: %#v", page)
	}
	if !contains(page.Documents[0], `"$oid"`) || !contains(page.Documents[0], `"Arrival"`) {
		t.Fatalf("expected relaxed Extended JSON, got %s", page.Documents[0])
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
	if reader.limit != MaxLimit {
		t.Fatalf("expected max limit %d, got %d", MaxLimit, reader.limit)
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
