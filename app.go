package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"bson-desk/internal/connection"
	"bson-desk/internal/document"
	"bson-desk/internal/history"
	"bson-desk/internal/vault"
)

// App struct
type App struct {
	ctx         context.Context
	connections *connection.Manager
	documents   *document.Service
	history     history.Repository
	historyMu   sync.RWMutex
	historyErr  error
	startupErr  error
	transfers   fileTransfers
}

// NewApp creates a new App application struct
func NewApp() *App {
	configDirectory, err := os.UserConfigDir()
	if err != nil {
		return newAppWithStartupError(fmt.Errorf("locate application config directory: %w", err))
	}
	return newAppWithStorage(filepath.Join(configDirectory, "BSON Desk"), vault.NewKeyring())
}

func newAppWithStorage(configDirectory string, secretStore vault.Store) *App {
	repository, err := connection.NewFileRepository(filepath.Join(configDirectory, "connections.json"))
	if err != nil {
		return newAppWithStartupError(err)
	}
	// The history repository reports its load error independently until reset.
	historyRepository, _ := history.NewFileRepository(filepath.Join(configDirectory, "query-history.json"))
	return NewAppWithServices(connection.NewManagerWithRepository(repository, secretStore, nil), historyRepository)
}

func newAppWithStartupError(err error) *App {
	app := NewAppWithManager(connection.NewManager(vault.NewMemory(), nil))
	app.startupErr = err
	return app
}

func NewAppWithManager(manager *connection.Manager) *App {
	return NewAppWithServices(manager, history.NewMemoryRepository())
}

func NewAppWithServices(manager *connection.Manager, historyRepository history.Repository) *App {
	if manager == nil {
		manager = connection.NewManager(vault.NewMemory(), nil)
	}
	if historyRepository == nil {
		historyRepository = history.NewMemoryRepository()
	}

	return &App{
		connections: manager,
		documents:   document.NewService(manager),
		history:     historyRepository,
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

func (a *App) ListConnections() ([]connection.SavedConnection, error) {
	if err := a.readyError(); err != nil {
		return nil, err
	}
	return a.connections.ListConnections(), nil
}

func (a *App) SaveConnection(input connection.SaveConnectionInput) (connection.SavedConnection, error) {
	if err := a.readyError(); err != nil {
		return connection.SavedConnection{}, err
	}
	saved, err := a.connections.SaveConnection(a.operationContext(), input)
	return saved, redactAppError(err)
}

func (a *App) TestConnection(input connection.SaveConnectionInput) error {
	if err := a.readyError(); err != nil {
		return err
	}
	return redactAppError(a.connections.TestConnection(a.operationContext(), input))
}

func (a *App) DuplicateConnection(id string) (connection.SavedConnection, error) {
	if err := a.readyError(); err != nil {
		return connection.SavedConnection{}, err
	}
	saved, err := a.connections.DuplicateConnection(a.operationContext(), id)
	return saved, redactAppError(err)
}

func (a *App) DeleteConnection(id string) error {
	if err := a.readyError(); err != nil {
		return err
	}
	return redactAppError(a.connections.DeleteConnection(a.operationContext(), id))
}

func (a *App) IsConnected(id string) bool {
	return a.startupErr == nil && a.connections.IsConnected(id)
}

func (a *App) Connect(id string) error {
	if err := a.readyError(); err != nil {
		return err
	}
	return redactAppError(a.connections.Connect(a.operationContext(), id))
}

func (a *App) Disconnect(id string) error {
	if err := a.readyError(); err != nil {
		return err
	}
	return redactAppError(a.connections.Disconnect(a.operationContext(), id))
}

func (a *App) Ping(id string) error {
	if err := a.readyError(); err != nil {
		return err
	}
	return redactAppError(a.connections.Ping(a.operationContext(), id))
}

func (a *App) ListDatabases(id string) ([]string, error) {
	if err := a.readyError(); err != nil {
		return nil, err
	}
	databases, err := a.connections.ListDatabases(a.operationContext(), id)
	return databases, redactAppError(err)
}

func (a *App) ListCollections(id string, database string) ([]string, error) {
	if err := a.readyError(); err != nil {
		return nil, err
	}
	collections, err := a.connections.ListCollections(a.operationContext(), id, database)
	return collections, redactAppError(err)
}

func (a *App) FindDocuments(input document.FindInput) (document.Page, error) {
	if err := a.readyError(); err != nil {
		return document.Page{}, err
	}
	startedAt := time.Now()
	page, err := a.documents.Find(a.operationContext(), input)
	if err != nil {
		return page, redactAppError(err)
	}
	entry := history.Entry{
		ID:                   fmt.Sprintf("%d", time.Now().UTC().UnixNano()),
		ConnectionID:         strings.TrimSpace(input.ConnectionID),
		Database:             strings.TrimSpace(input.Database),
		Collection:           strings.TrimSpace(input.Collection),
		Filter:               input.Filter,
		Sort:                 input.Sort,
		Projection:           input.Projection,
		Skip:                 page.Skip,
		Limit:                page.Limit,
		ExecutedAt:           time.Now().UTC().Format(time.RFC3339Nano),
		DurationMilliseconds: time.Since(startedAt).Milliseconds(),
		ResultCount:          page.Count,
		Total:                page.Total,
	}
	if err := a.history.Append(a.operationContext(), entry); err != nil {
		a.setHistoryError(fmt.Errorf("save query history: %w", err))
		return page, nil
	}
	a.setHistoryError(nil)
	return page, nil
}

func (a *App) ListQueryHistory() ([]history.Entry, error) {
	if err := a.readyError(); err != nil {
		return nil, err
	}
	entries, err := a.history.List(a.operationContext())
	if err != nil {
		return nil, redactAppError(err)
	}
	if warning := a.queryHistoryError(); warning != nil {
		return nil, redactAppError(warning)
	}
	return entries, nil
}

func (a *App) ClearQueryHistory() error {
	if err := a.readyError(); err != nil {
		return err
	}
	err := a.history.Clear(a.operationContext())
	if err == nil {
		a.setHistoryError(nil)
	}
	return redactAppError(err)
}

func (a *App) GetDocument(input document.GetInput) (document.DocumentResult, error) {
	if err := a.readyError(); err != nil {
		return document.DocumentResult{}, err
	}
	result, err := a.documents.Get(a.operationContext(), input)
	return result, redactAppError(err)
}

func (a *App) InsertDocument(input document.InsertInput) (document.InsertResult, error) {
	if err := a.readyError(); err != nil {
		return document.InsertResult{}, err
	}
	result, err := a.documents.Insert(a.operationContext(), input)
	return result, redactAppError(err)
}

func (a *App) ReplaceDocument(input document.ReplaceInput) (document.ReplaceResult, error) {
	if err := a.readyError(); err != nil {
		return document.ReplaceResult{}, err
	}
	result, err := a.documents.Replace(a.operationContext(), input)
	return result, redactAppError(err)
}

func (a *App) DeleteDocument(input document.DeleteInput) (document.DeleteResult, error) {
	if err := a.readyError(); err != nil {
		return document.DeleteResult{}, err
	}
	result, err := a.documents.Delete(a.operationContext(), input)
	return result, redactAppError(err)
}

func (a *App) ListIndexes(input document.IndexInput) ([]connection.IndexInfo, error) {
	if err := a.readyError(); err != nil {
		return nil, err
	}
	indexes, err := a.documents.ListIndexes(a.operationContext(), input)
	return indexes, redactAppError(err)
}

func (a *App) UpdateDocument(input document.UpdateInput) (document.UpdateResult, error) {
	if err := a.readyError(); err != nil {
		return document.UpdateResult{}, err
	}
	result, err := a.documents.Update(a.operationContext(), input)
	return result, redactAppError(err)
}

func (a *App) operationContext() context.Context {
	if a.ctx != nil {
		return a.ctx
	}

	return context.Background()
}

func (a *App) readyError() error {
	return redactAppError(a.startupErr)
}

var mongoURIErrorPattern = regexp.MustCompile(`mongodb(?:\+srv)?://[^\s]+`)

type appError struct {
	message string
	cause   error
}

func (err *appError) Error() string {
	return err.message
}

func (err *appError) Unwrap() error {
	return err.cause
}

func redactAppError(err error) error {
	if err == nil {
		return nil
	}
	message := mongoURIErrorPattern.ReplaceAllString(err.Error(), "mongodb://<redacted>")
	if message == err.Error() {
		return err
	}
	return &appError{message: message, cause: err}
}

func (a *App) setHistoryError(err error) {
	a.historyMu.Lock()
	defer a.historyMu.Unlock()
	a.historyErr = err
}

func (a *App) queryHistoryError() error {
	a.historyMu.RLock()
	defer a.historyMu.RUnlock()
	return a.historyErr
}
