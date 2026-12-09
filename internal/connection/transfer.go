package connection

import (
	"errors"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

var ErrTransferUnsupported = errors.New("active connection does not support file transfers")

// TransferCollection resolves the active client once. The handle never switches
// to a replacement connection; disconnecting the original client can end the job.
func (manager *Manager) TransferCollection(id, database, collection string) (*mongo.Collection, error) {
	client, err := manager.documentClient(id, database, collection)
	if err != nil {
		return nil, err
	}
	provider, ok := client.(interface {
		transferCollection(string, string) *mongo.Collection
	})
	if !ok {
		return nil, ErrTransferUnsupported
	}
	return provider.transferCollection(database, collection), nil
}

func (client *MongoClient) transferCollection(database, collection string) *mongo.Collection {
	return client.client.Database(database).Collection(collection)
}
