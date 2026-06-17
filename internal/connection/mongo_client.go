package connection

import (
	"context"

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
