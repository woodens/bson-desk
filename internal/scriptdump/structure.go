package scriptdump

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func readStructure(ctx context.Context, coll *mongo.Collection) (bson.D, []bson.D, error) {
	if strings.HasPrefix(coll.Name(), "system.") {
		return nil, nil, errors.New("cannot dump MongoDB system collections")
	}
	specs, err := coll.Database().ListCollectionSpecifications(ctx, bson.D{{Key: "name", Value: coll.Name()}})
	if err != nil {
		return nil, nil, readError(ctx, "cannot read source collection options for dump")
	}
	if len(specs) != 1 || specs[0].Name != coll.Name() {
		return nil, nil, errors.New("dump source collection no longer exists")
	}
	spec := specs[0]
	if spec.Type != "collection" || spec.ReadOnly {
		return nil, nil, errors.New("script dump supports writable collections, not views or time-series collections")
	}
	collectionOptions, err := createOptions(spec.Options)
	if err != nil {
		return nil, nil, err
	}

	cursor, err := coll.Indexes().List(ctx)
	if err != nil {
		return nil, nil, readError(ctx, "cannot read source indexes for dump")
	}
	defer closeCursor(cursor)
	var indexes []bson.D
	for ctx.Err() == nil && cursor.Next(ctx) {
		index, err := createIndexSpec(cursor.Current)
		if err != nil {
			return nil, nil, err
		}
		if index != nil {
			indexes = append(indexes, index)
		}
	}
	if ctx.Err() != nil || cursor.Err() != nil {
		return nil, nil, readError(ctx, "cannot finish reading source indexes for dump")
	}
	return collectionOptions, indexes, nil
}

func createOptions(raw bson.Raw) (bson.D, error) {
	opts := bson.D{}
	if len(raw) != 0 && bson.Unmarshal(raw, &opts) != nil {
		return nil, errors.New("cannot decode source collection options")
	}
	for i, field := range opts {
		switch field.Key {
		case "capped", "size", "max", "validator", "validationLevel", "validationAction",
			"clusteredIndex", "expireAfterSeconds", "changeStreamPreAndPostImages",
			"storageEngine", "indexOptionDefaults", "autoIndexId", "recordIdsReplicated":
		case "collation":
			opts[i].Value = createCollation(field.Value)
		default:
			return nil, fmt.Errorf("collection option %q cannot be migrated by a script dump", field.Key)
		}
	}
	return opts, nil
}

func createIndexSpec(raw bson.Raw) (bson.D, error) {
	key, ok := raw.Lookup("key").DocumentOK()
	if !ok {
		return nil, errors.New("cannot decode source index key")
	}
	keyFields, err := key.Elements()
	if err != nil {
		return nil, errors.New("cannot decode source index key")
	}
	if len(keyFields) == 1 && keyFields[0].Key() == "_id" {
		clustered, _ := raw.Lookup("clustered").BooleanOK()
		name, _ := raw.Lookup("name").StringValueOK()
		if name == "_id_" || clustered {
			// create already builds the mandatory _id or clustered index.
			return nil, nil
		}
	}
	var source bson.D
	if err := bson.Unmarshal(raw, &source); err != nil {
		return nil, errors.New("cannot decode source index options")
	}
	out := make(bson.D, 0, len(source))
	for _, field := range source {
		switch field.Key {
		case "ns", "background":
			// Legacy server namespace and ignored build hint.
			continue
		case "key":
			fields, ok := field.Value.(bson.D)
			if !ok {
				return nil, errors.New("cannot decode source index key")
			}
			key, err := createIndexKey(fields, raw.Lookup("weights"))
			if err != nil {
				return nil, err
			}
			field.Value = key
		case "collation":
			field.Value = createCollation(field.Value)
		case "v", "name", "unique", "sparse", "partialFilterExpression", "expireAfterSeconds",
			"hidden", "wildcardProjection", "weights", "default_language", "language_override",
			"textIndexVersion", "2dsphereIndexVersion", "2dIndexVersion", "bits", "min", "max",
			"bucketSize", "storageEngine":
		default:
			return nil, fmt.Errorf("index option %q cannot be migrated by a script dump", field.Key)
		}
		out = append(out, field)
	}
	if raw.Lookup("collation").Type == 0 {
		// listIndexes omits simple collation even when the collection default is non-simple.
		out = append(out, bson.E{Key: "collation", Value: bson.D{{Key: "locale", Value: "simple"}}})
	}
	return out, nil
}

func createCollation(value any) any {
	// The server reports its ICU version, but create only accepts collation settings.
	collation, ok := value.(bson.D)
	if !ok {
		return value
	}
	out := make(bson.D, 0, len(collation))
	for _, field := range collation {
		if field.Key != "version" {
			out = append(out, field)
		}
	}
	return out
}

func createIndexKey(key bson.D, weights bson.RawValue) (bson.D, error) {
	if weights.Type == 0 {
		return key, nil
	}
	// listIndexes replaces the text fields with _fts/_ftsx and lists the fields in weights.
	textWeights, ok := weights.DocumentOK()
	if !ok {
		return nil, errors.New("cannot decode source text index weights")
	}
	fields, err := textWeights.Elements()
	if err != nil || len(fields) == 0 {
		return nil, errors.New("cannot decode source text index fields")
	}
	out := make(bson.D, 0, len(key)+len(fields))
	for _, field := range key {
		switch field.Key {
		case "_fts":
			if field.Value != "text" {
				return nil, errors.New("cannot reconstruct source text index key")
			}
			for _, text := range fields {
				out = append(out, bson.E{Key: text.Key(), Value: "text"})
			}
		case "_ftsx":
			continue
		default:
			out = append(out, field)
		}
	}
	return out, nil
}
