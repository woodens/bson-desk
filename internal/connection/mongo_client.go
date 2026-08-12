package connection

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

type MongoClient struct {
	client *mongo.Client
}

func NewMongoClient(_ context.Context, uri string) (Client, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}

	return &MongoClient{client: client}, nil
}

func (client *MongoClient) Ping(ctx context.Context) error {
	return client.client.Ping(ctx, readpref.Primary())
}

func (client *MongoClient) Disconnect(ctx context.Context) error {
	return client.client.Disconnect(ctx)
}

func (client *MongoClient) ListDatabaseNames(ctx context.Context) ([]string, error) {
	return client.client.ListDatabaseNames(ctx, map[string]any{})
}

func (client *MongoClient) ListCollectionNames(ctx context.Context, database string) ([]string, error) {
	return client.client.Database(database).ListCollectionNames(ctx, map[string]any{})
}

func (client *MongoClient) FindDocuments(
	ctx context.Context,
	database string,
	collection string,
	query FindOptions,
) ([]bson.Raw, error) {
	findOptions := options.Find().SetSkip(query.Skip).SetLimit(query.Limit)
	if query.Sort != nil {
		findOptions.SetSort(query.Sort)
	}
	if query.Projection != nil {
		findOptions.SetProjection(query.Projection)
	}

	cursor, err := client.client.Database(database).Collection(collection).Find(
		ctx,
		query.Filter,
		findOptions,
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	documents := make([]bson.Raw, 0)
	for cursor.Next(ctx) {
		var raw bson.Raw
		if err := cursor.Decode(&raw); err != nil {
			return nil, fmt.Errorf("decode document: %w", err)
		}
		documents = append(documents, append(bson.Raw(nil), raw...))
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return documents, nil
}

func (client *MongoClient) CountDocuments(ctx context.Context, database string, collection string, filter any) (int64, error) {
	return client.client.Database(database).Collection(collection).CountDocuments(ctx, filter)
}

func (client *MongoClient) FindOneDocument(ctx context.Context, database string, collection string, filter any) (bson.Raw, error) {
	var raw bson.Raw
	err := client.client.Database(database).Collection(collection).FindOne(ctx, filter).Decode(&raw)
	if err == mongo.ErrNoDocuments {
		return nil, ErrDocumentNotFound
	}
	if err != nil {
		return nil, err
	}
	return append(bson.Raw(nil), raw...), nil
}

func (client *MongoClient) InsertDocument(ctx context.Context, database string, collection string, document any) (any, error) {
	result, err := client.client.Database(database).Collection(collection).InsertOne(ctx, document)
	if err != nil {
		return nil, err
	}
	return result.InsertedID, nil
}

func (client *MongoClient) ReplaceDocument(
	ctx context.Context,
	database string,
	collection string,
	filter any,
	replacement any,
) (int64, int64, error) {
	result, err := client.client.Database(database).Collection(collection).ReplaceOne(ctx, filter, replacement)
	if err != nil {
		return 0, 0, err
	}

	return result.MatchedCount, result.ModifiedCount, nil
}

func (client *MongoClient) DeleteDocument(ctx context.Context, database string, collection string, filter any) (int64, error) {
	result, err := client.client.Database(database).Collection(collection).DeleteOne(ctx, filter)
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

func (client *MongoClient) ListIndexes(ctx context.Context, database string, collection string) ([]IndexInfo, error) {
	specifications, err := client.client.Database(database).Collection(collection).Indexes().ListSpecifications(ctx)
	if err != nil {
		return nil, err
	}
	indexes := make([]IndexInfo, 0, len(specifications))
	for _, specification := range specifications {
		keys, err := bson.MarshalExtJSON(specification.KeysDocument, false, false)
		if err != nil {
			return nil, fmt.Errorf("encode index keys: %w", err)
		}
		index := IndexInfo{Name: specification.Name, Keys: string(keys)}
		if specification.Unique != nil {
			index.Unique = *specification.Unique
		}
		if specification.Sparse != nil {
			index.Sparse = *specification.Sparse
		}
		if specification.ExpireAfterSeconds != nil {
			ttl := int64(*specification.ExpireAfterSeconds)
			index.ExpireAfterSeconds = &ttl
		}
		indexes = append(indexes, index)
	}
	return indexes, nil
}
