package main

import (
	"context"
	"fmt"

	"bson-desk/internal/connection"
	"bson-desk/internal/document"
	"bson-desk/internal/vault"
)

// App struct
type App struct {
	ctx         context.Context
	connections *connection.Manager
	documents   *document.Service
}

// NewApp creates a new App application struct
func NewApp() *App {
	return NewAppWithManager(connection.NewManager(vault.NewMemory(), nil))
}

func NewAppWithManager(manager *connection.Manager) *App {
	if manager == nil {
		manager = connection.NewManager(vault.NewMemory(), nil)
	}

	return &App{
		connections: manager,
		documents:   document.NewService(manager),
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

func (a *App) ListConnections() []connection.SavedConnection {
	return a.connections.ListConnections()
}

func (a *App) SaveConnection(input connection.SaveConnectionInput) (connection.SavedConnection, error) {
	return a.connections.SaveConnection(a.operationContext(), input)
}

func (a *App) Connect(id string) error {
	return a.connections.Connect(a.operationContext(), id)
}

func (a *App) Disconnect(id string) error {
	return a.connections.Disconnect(a.operationContext(), id)
}

func (a *App) Ping(id string) error {
	return a.connections.Ping(a.operationContext(), id)
}

func (a *App) ListDatabases(id string) ([]string, error) {
	return a.connections.ListDatabases(a.operationContext(), id)
}

func (a *App) ListCollections(id string, database string) ([]string, error) {
	return a.connections.ListCollections(a.operationContext(), id, database)
}

func (a *App) FindDocuments(input document.FindInput) (document.Page, error) {
	return a.documents.Find(a.operationContext(), input)
}

func (a *App) UpdateDocument(input document.UpdateInput) (document.UpdateResult, error) {
	return a.documents.Update(a.operationContext(), input)
}

func (a *App) operationContext() context.Context {
	if a.ctx != nil {
		return a.ctx
	}

	return context.Background()
}
