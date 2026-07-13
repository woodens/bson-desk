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
	filter any,
	limit int64,
) ([]bson.Raw, error) {
	cursor, err := client.client.Database(database).Collection(collection).Find(
		ctx,
		filter,
		options.Find().SetLimit(limit),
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
