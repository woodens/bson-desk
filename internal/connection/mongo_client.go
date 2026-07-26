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
