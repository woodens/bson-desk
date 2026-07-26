package connection

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"testing"
	"time"

	"bson-desk/internal/vault"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type fakeClient struct {
	disconnected  bool
	pings         int
	databases     []string
	collections   map[string][]string
	documents     []bson.Raw
	findOptions   FindOptions
	replaceFilter any
	replacement   any
	matched       int64
	modified      int64
}

func (client *fakeClient) Ping(context.Context) error {
	client.pings++
	return nil
}

func (client *fakeClient) Disconnect(context.Context) error {
	client.disconnected = true
	return nil
}

func (client *fakeClient) ListDatabaseNames(context.Context) ([]string, error) {
	return client.databases, nil
}

func (client *fakeClient) ListCollectionNames(_ context.Context, database string) ([]string, error) {
	return client.collections[database], nil
}

func (client *fakeClient) FindDocuments(
	_ context.Context,
	_ string,
	_ string,
	options FindOptions,
) ([]bson.Raw, error) {
	client.findOptions = options
	return client.documents, nil
}

func (client *fakeClient) ReplaceDocument(
	_ context.Context,
	_ string,
	_ string,
	filter any,
	replacement any,
) (int64, int64, error) {
	client.replaceFilter = filter
	client.replacement = replacement
	return client.matched, client.modified, nil
}

func TestRedactConnectionURIRemovesCredentials(t *testing.T) {
	t.Parallel()

	redacted, err := RedactConnectionURI("mongodb://user:secret@localhost:27017/app?authSource=admin")
	if err != nil {
		t.Fatalf("redact uri: %v", err)
	}

	if redacted != "mongodb://<credentials>@localhost:27017/app?authSource=admin" {
		t.Fatalf("unexpected redacted URI %q", redacted)
	}

	if redacted == "mongodb://user:secret@localhost:27017/app?authSource=admin" || containsAny(redacted, "user", "secret") {
		t.Fatalf("redacted URI leaked credentials: %q", redacted)
	}
}

func TestSaveConnectionStoresMetadataWithoutPassword(t *testing.T) {
	t.Parallel()

	manager := NewManager(vault.NewMemory(), nil)
	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Local",
		URI:  "mongodb://user:secret@localhost:27017/app",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}

	if saved.ID == "" {
		t.Fatal("expected generated id")
	}

	listed := manager.ListConnections()
	payload, err := json.Marshal(listed)
	if err != nil {
		t.Fatalf("marshal metadata: %v", err)
	}

	if containsAny(string(payload), "user", "secret") {
		t.Fatalf("metadata leaked credentials: %s", payload)
	}
}

func TestSaveConnectionAppliesSeparateCredentials(t *testing.T) {
	t.Parallel()

	client := &fakeClient{}
	var connectedURI string
	manager := NewManager(vault.NewMemory(), func(_ context.Context, uri string) (Client, error) {
		connectedURI = uri
		return client, nil
	})

	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name:                   "Authenticated",
		URI:                    "mongodb://localhost:27017/app?replicaSet=rs0",
		Username:               "app user",
		Password:               "s@cret:/",
		AuthenticationDatabase: "admin",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if containsAny(saved.RedactedURI, "app user", "s@cret") {
		t.Fatalf("redacted metadata leaked credentials: %q", saved.RedactedURI)
	}
	if err := manager.Connect(context.Background(), saved.ID); err != nil {
		t.Fatalf("connect: %v", err)
	}

	parsed, err := url.Parse(connectedURI)
	if err != nil {
		t.Fatalf("parse connected uri: %v", err)
	}
	password, hasPassword := parsed.User.Password()
	if parsed.User.Username() != "app user" || !hasPassword || password != "s@cret:/" {
		t.Fatalf("credentials were not preserved safely: %q", connectedURI)
	}
	if parsed.Query().Get("authSource") != "admin" || parsed.Query().Get("replicaSet") != "rs0" {
		t.Fatalf("query options were not preserved: %q", connectedURI)
	}
}

func TestConnectPingsWithContextTimeout(t *testing.T) {
	t.Parallel()

	client := &fakeClient{}
	var sawDeadline bool
	manager := NewManager(vault.NewMemory(), func(ctx context.Context, uri string) (Client, error) {
		if uri != "mongodb://localhost:27017" {
			t.Fatalf("unexpected uri %q", uri)
		}

		_, sawDeadline = ctx.Deadline()
		return client, nil
	})
	manager.Timeout = 50 * time.Millisecond

	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Local",
		URI:  "mongodb://localhost:27017",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}

	if err := manager.Connect(context.Background(), saved.ID); err != nil {
		t.Fatalf("connect: %v", err)
	}

	if !sawDeadline {
		t.Fatal("expected connector context to include deadline")
	}

	if client.pings != 1 {
		t.Fatalf("expected connect to ping once, got %d", client.pings)
	}
}

func TestDisconnectRemovesActiveClient(t *testing.T) {
	t.Parallel()

	client := &fakeClient{}
	manager := NewManager(vault.NewMemory(), func(context.Context, string) (Client, error) {
		return client, nil
	})

	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Local",
		URI:  "mongodb://localhost:27017",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if err := manager.Connect(context.Background(), saved.ID); err != nil {
		t.Fatalf("connect: %v", err)
	}
	if err := manager.Disconnect(context.Background(), saved.ID); err != nil {
		t.Fatalf("disconnect: %v", err)
	}

	if !client.disconnected {
		t.Fatal("expected active client to disconnect")
	}

	if err := manager.Ping(context.Background(), saved.ID); !errors.Is(err, ErrNotConnected) {
		t.Fatalf("expected ErrNotConnected after disconnect, got %v", err)
	}
}

func TestFindDocumentsUsesActiveClient(t *testing.T) {
	t.Parallel()

	raw, err := bson.Marshal(bson.D{{Key: "title", Value: "Arrival"}})
	if err != nil {
		t.Fatalf("marshal document: %v", err)
	}

	client := &fakeClient{documents: []bson.Raw{raw}}
	manager := NewManager(vault.NewMemory(), func(context.Context, string) (Client, error) {
		return client, nil
	})
	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Local",
		URI:  "mongodb://localhost:27017",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if err := manager.Connect(context.Background(), saved.ID); err != nil {
		t.Fatalf("connect: %v", err)
	}

	documents, err := manager.FindDocuments(
		context.Background(),
		saved.ID,
		"sample_mflix",
		"movies",
		FindOptions{Filter: bson.D{}, Limit: 25},
	)
	if err != nil {
		t.Fatalf("find documents: %v", err)
	}
	if len(documents) != 1 || client.findOptions.Limit != 25 {
		t.Fatalf("unexpected find result: documents=%d options=%#v", len(documents), client.findOptions)
	}
}

func TestReplaceDocumentUsesActiveClient(t *testing.T) {
	t.Parallel()

	client := &fakeClient{matched: 1, modified: 1}
	manager := NewManager(vault.NewMemory(), func(context.Context, string) (Client, error) {
		return client, nil
	})
	saved, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Local",
		URI:  "mongodb://localhost:27017",
	})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if err := manager.Connect(context.Background(), saved.ID); err != nil {
		t.Fatalf("connect: %v", err)
	}

	matched, modified, err := manager.ReplaceDocument(
		context.Background(),
		saved.ID,
		"sample_mflix",
		"movies",
		bson.D{{Key: "_id", Value: "movie-1"}},
		bson.D{{Key: "title", Value: "Arrival"}},
	)
	if err != nil {
		t.Fatalf("replace document: %v", err)
	}
	if matched != 1 || modified != 1 || client.replaceFilter == nil || client.replacement == nil {
		t.Fatalf("unexpected replace result: matched=%d modified=%d", matched, modified)
	}
}

func containsAny(value string, needles ...string) bool {
	for _, needle := range needles {
		if len(needle) > 0 && contains(value, needle) {
			return true
		}
	}

	return false
}

func contains(value string, needle string) bool {
	for index := 0; index+len(needle) <= len(value); index++ {
		if value[index:index+len(needle)] == needle {
			return true
		}
	}

	return false
}
