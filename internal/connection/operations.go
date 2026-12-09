package connection

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

var errStaleProfile = errors.New("connection settings changed; reopen the operation")

// ToolURI is a backend-only credential snapshot for a confirmed external operation.
func (manager *Manager) ToolURI(ctx context.Context, id, expected string) (string, error) {
	manager.profileMu.Lock()
	defer manager.profileMu.Unlock()
	profile, err := manager.activeProfile(ctx, id, expected)
	if err != nil {
		return "", err
	}
	return manager.resolveProfileURI(ctx, profile)
}

func (manager *Manager) CollectionForOperation(ctx context.Context, id, expected, database, collection string) (*mongo.Collection, error) {
	manager.profileMu.Lock()
	defer manager.profileMu.Unlock()
	if _, err := manager.activeProfile(ctx, id, expected); err != nil {
		return nil, err
	}
	return manager.TransferCollection(id, database, collection)
}

func (manager *Manager) activeProfile(ctx context.Context, id, expected string) (SavedConnection, error) {
	if !manager.IsConnected(id) {
		return SavedConnection{}, ErrNotConnected
	}
	profile, err := manager.repository.Get(ctx, id)
	if err != nil {
		return SavedConnection{}, err
	}
	if expected == "" || profile.UpdatedAt != expected {
		return SavedConnection{}, errStaleProfile
	}
	return profile, nil
}

func (manager *Manager) resolveProfileURI(ctx context.Context, profile SavedConnection) (string, error) {
	password := ""
	if profile.HasPassword {
		var err error
		password, err = manager.vault.Get(ctx, secretKey(profile.ID))
		if err != nil {
			return "", err
		}
	}
	return resolvedConnectionURI(profile, password)
}
