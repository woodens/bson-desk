# BSON Desk Core Usability Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Turn BSON Desk into a reliable daily-use MongoDB desktop client with persistent secure connections, paged querying, complete single-document CRUD, a full-document inspector, index inspection, and query history.

**Architecture:** Keep Wails as the boundary between a Go application layer and focused Vue components. Go owns persisted metadata, OS-backed secrets, MongoDB BSON identity, validation, and destructive-operation safety; Vue owns collection-session state, grid rendering, dialogs, and request supersession. Production persistence uses atomic JSON repositories under the platform config directory, while tests inject in-memory repositories and secret stores.

**Tech Stack:** Go 1.23, Wails v2, MongoDB Go Driver v2, `zalando/go-keyring`, Vue 3, TypeScript, Vite, Vitest, Vue Test Utils, happy-dom, lucide-vue-next, Playwright, macOS codesign tooling.

---

## File Map

- `internal/connection/repository.go`: connection metadata repository contract and in-memory test implementation.
- `internal/connection/file_repository.go`: atomic JSON connection repository.
- `internal/connection/manager.go`: profile lifecycle and active-client coordination.
- `internal/connection/mongo_client.go`: MongoDB driver operations for queries, CRUD, count, and indexes.
- `internal/vault/keyring.go`: production OS credential-store adapter.
- `internal/document/service.go`: BSON-safe query, identity, CRUD, and index contracts.
- `internal/history/repository.go`: query-history model, bounded repository, and in-memory implementation.
- `internal/history/file_repository.go`: atomic JSON history persistence.
- `app.go`: Wails application composition and redacted frontend bindings.
- `frontend/src/lib/backend.ts`: typed Wails boundary plus browser-preview adapter.
- `frontend/src/composables/useCollectionWorkspace.ts`: per-collection query state and request supersession.
- `frontend/src/components/*.vue`: focused connection, explorer, query, grid, inspector, editor, indexes, and history surfaces.
- `frontend/src/App.vue`: thin application composition only.
- `frontend/src/style.css`: shared tokens, desktop layout, responsive drawer, and dialog primitives.

### Task 1: Establish Automated Frontend Tests

**Files:**
- Modify: `frontend/package.json`
- Modify: `frontend/package-lock.json`
- Create: `frontend/src/test/setup.ts`
- Create: `frontend/src/App.spec.ts`
- Modify: `frontend/vite.config.ts`

- [ ] **Step 1: Install the test and icon dependencies**

Run: `cd frontend && npm install lucide-vue-next && npm install -D vitest @vue/test-utils happy-dom`

Expected: `package.json` contains `lucide-vue-next`, `vitest`, `@vue/test-utils`, and `happy-dom`; the lockfile changes without audit errors.

- [ ] **Step 2: Replace the shell-only test script and add the test environment**

```ts
// frontend/vite.config.ts
export default defineConfig({
  plugins: [vue()],
  test: {
    environment: 'happy-dom',
    setupFiles: ['./src/test/setup.ts'],
  },
})
```

```json
"test:unit": "vitest run"
```

- [ ] **Step 3: Write a smoke test for working primary controls**

```ts
it('renders the explorer and document workspace without deferred controls', () => {
  const wrapper = mount(App)
  expect(wrapper.get('[data-testid="explorer"]')).toBeTruthy()
  expect(wrapper.get('[data-testid="document-workspace"]')).toBeTruthy()
  expect(wrapper.text()).not.toContain('Export')
  expect(wrapper.text()).not.toContain('Import')
})
```

- [ ] **Step 4: Run the test and record the expected failure**

Run: `cd frontend && npm run test:unit`

Expected: FAIL because the current monolithic shell lacks the required test IDs and still exposes deferred controls.

- [ ] **Step 5: Make the smoke test pass without preserving placeholders**

Add `data-testid="explorer"` and `data-testid="document-workspace"` to the existing top-level regions. Remove the visible Import and Export buttons and their empty handlers; the later component extraction preserves these test IDs.

Run: `cd frontend && npm run test:unit`

Expected: PASS.

- [ ] **Step 6: Commit the test harness**

Run: `git add frontend && git commit -m "test: add frontend component harness"`

### Task 2: Persist Connection Metadata Atomically

**Files:**
- Create: `internal/connection/repository.go`
- Create: `internal/connection/file_repository.go`
- Create: `internal/connection/file_repository_test.go`
- Modify: `internal/connection/manager.go`
- Modify: `internal/connection/manager_test.go`

- [ ] **Step 1: Write failing repository tests**

```go
func TestFileRepositoryPersistsProfilesAcrossInstances(t *testing.T) {
	path := filepath.Join(t.TempDir(), "connections.json")
	first, _ := NewFileRepository(path)
	want := SavedConnection{ID: "local", Name: "Local", URI: "mongodb://localhost:27017"}
	if err := first.Save(context.Background(), want); err != nil { t.Fatal(err) }
	second, _ := NewFileRepository(path)
	got, err := second.Get(context.Background(), "local")
	if err != nil || got.URI != want.URI { t.Fatalf("got %#v, %v", got, err) }
}

func TestFileRepositoryDoesNotOverwriteCorruptMetadata(t *testing.T) {
	path := filepath.Join(t.TempDir(), "connections.json")
	os.WriteFile(path, []byte("{"), 0o600)
	_, err := NewFileRepository(path)
	if err == nil { t.Fatal("expected corrupt metadata error") }
	got, _ := os.ReadFile(path)
	if string(got) != "{" { t.Fatalf("corrupt file changed: %q", got) }
}
```

- [ ] **Step 2: Run the tests and verify RED**

Run: `go test ./internal/connection -run 'TestFileRepository' -count=1`

Expected: FAIL because `NewFileRepository` and the repository contract do not exist.

- [ ] **Step 3: Add the repository contract and atomic implementation**

```go
type Repository interface {
	List(context.Context) ([]SavedConnection, error)
	Get(context.Context, string) (SavedConnection, error)
	Save(context.Context, SavedConnection) error
	Delete(context.Context, string) error
}

func writeAtomic(path string, value any) error {
	payload, err := json.MarshalIndent(value, "", "  ")
	if err != nil { return err }
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, payload, 0o600); err != nil { return err }
	return os.Rename(temporary, path)
}
```

`MemoryRepository` implements the same interface for unit tests. `FileRepository` loads eagerly, returns an error for malformed JSON, creates its parent directory with `0700`, and only replaces the target after a complete temporary write.

- [ ] **Step 4: Inject the repository into Manager**

Keep `NewManager(secretStore, connector)` as a compatibility constructor backed by `NewMemoryRepository()`. Add:

```go
func NewManagerWithRepository(repository Repository, secretStore vault.Store, connector Connector) *Manager
```

`SaveConnection`, `ListConnections`, and lookup operations use the repository; `active` remains an in-memory map protected by the existing mutex.

- [ ] **Step 5: Run and commit**

Run: `go test ./internal/connection -count=1`

Expected: PASS.

Run: `git add internal/connection && git commit -m "feat: persist connection profiles"`

### Task 3: Store Passwords in the OS Credential Store

**Files:**
- Modify: `go.mod`
- Modify: `go.sum`
- Create: `internal/vault/keyring.go`
- Create: `internal/vault/keyring_test.go`
- Modify: `internal/connection/manager.go`
- Modify: `internal/connection/manager_test.go`

- [ ] **Step 1: Write failing secret-adapter and credential-validation tests**

```go
func TestKeyringMapsMissingEntry(t *testing.T) {
	store := NewKeyringWithBackend("BSON Desk", fakeKeyring{getErr: keyring.ErrNotFound})
	_, err := store.Get(context.Background(), "connection:missing:password")
	if !errors.Is(err, ErrSecretNotFound) { t.Fatalf("got %v", err) }
}

func TestSaveRejectsAmbiguousCredentialSources(t *testing.T) {
	manager := NewManager(vault.NewMemory(), nil)
	_, err := manager.SaveConnection(context.Background(), SaveConnectionInput{
		Name: "Bad", URI: "mongodb://uri-user:secret@localhost", Username: "form-user",
	})
	if err == nil { t.Fatal("expected credential-source conflict") }
}
```

- [ ] **Step 2: Verify RED and add the keyring dependency**

Run: `go test ./internal/vault ./internal/connection -run 'TestKeyring|TestSaveRejects' -count=1`

Expected: FAIL because `NewKeyringWithBackend` and conflict validation do not exist.

Run: `go get github.com/zalando/go-keyring@v0.2.8`

- [ ] **Step 3: Implement password-only secret storage**

```go
const keyringService = "BSON Desk"

func NewKeyring() Store { return &Keyring{service: keyringService, backend: systemKeyring{}} }

func (store *Keyring) Set(_ context.Context, key, value string) error {
	return store.backend.Set(store.service, key, value)
}
```

Persist only the password under `connection:<id>:password`. `SavedConnection` exposes `URI`, `Username`, `AuthenticationDatabase`, and `HasPassword`, but never the password or a resolved URI.

- [ ] **Step 4: Implement edit and conflict semantics**

`SaveConnectionInput.ClearPassword` explicitly deletes a secret. A blank password on edit keeps the old secret. A URI with user information plus separate credential fields is rejected. A form authentication database conflicting with URI `authSource` is rejected.

- [ ] **Step 5: Run and commit**

Run: `go test ./internal/vault ./internal/connection -count=1`

Expected: PASS and JSON-marshaled profiles contain no password.

Run: `git add go.mod go.sum internal/vault internal/connection && git commit -m "feat: secure connection credentials"`

### Task 4: Complete Connection Profile Operations and Production Wiring

**Files:**
- Modify: `internal/connection/manager.go`
- Modify: `internal/connection/manager_test.go`
- Modify: `app.go`
- Modify: `app_test.go`

- [ ] **Step 1: Write failing lifecycle tests**

```go
func TestTestConnectionDoesNotPersistAndAlwaysDisconnects(t *testing.T) {
	repository := NewMemoryRepository()
	client := &fakeClient{}
	manager := NewManagerWithRepository(repository, vault.NewMemory(), func(context.Context, string) (Client, error) { return client, nil })
	if err := manager.TestConnection(context.Background(), SaveConnectionInput{Name: "Temporary", URI: "mongodb://localhost:27017"}); err != nil { t.Fatal(err) }
	profiles, _ := repository.List(context.Background())
	if len(profiles) != 0 || !client.disconnected { t.Fatalf("profiles=%#v disconnected=%v", profiles, client.disconnected) }
}

func TestDeleteConnectionRemovesMetadataSecretAndActiveClient(t *testing.T) {
	repository, secrets, client := NewMemoryRepository(), vault.NewMemory(), &fakeClient{}
	manager := NewManagerWithRepository(repository, secrets, func(context.Context, string) (Client, error) { return client, nil })
	saved, _ := manager.SaveConnection(context.Background(), SaveConnectionInput{Name:"Local", URI:"mongodb://localhost:27017", Username:"user", Password:"secret"})
	if err := manager.Connect(context.Background(), saved.ID); err != nil { t.Fatal(err) }
	if err := manager.DeleteConnection(context.Background(), saved.ID); err != nil { t.Fatal(err) }
	if _, err := repository.Get(context.Background(), saved.ID); !errors.Is(err, ErrConnectionNotFound) { t.Fatalf("metadata error=%v", err) }
	if _, err := secrets.Get(context.Background(), secretKey(saved.ID)); !errors.Is(err, vault.ErrSecretNotFound) { t.Fatalf("secret error=%v", err) }
	if !client.disconnected { t.Fatal("active client was not disconnected") }
}

func TestDuplicateConnectionCreatesNewIdentityWithoutCopyingPassword(t *testing.T) {
	manager := NewManager(vault.NewMemory(), nil)
	saved, _ := manager.SaveConnection(context.Background(), SaveConnectionInput{Name:"Local", URI:"mongodb://localhost:27017", Username:"user", Password:"secret"})
	duplicate, err := manager.DuplicateConnection(context.Background(), saved.ID)
	if err != nil { t.Fatal(err) }
	if duplicate.ID == saved.ID || duplicate.Name != "Local Copy" || duplicate.HasPassword { t.Fatalf("duplicate=%#v", duplicate) }
}
```

- [ ] **Step 2: Verify RED**

Run: `go test ./internal/connection -run 'TestTestConnection|TestDeleteConnection|TestDuplicateConnection' -count=1`

Expected: FAIL with missing manager methods.

- [ ] **Step 3: Implement lifecycle methods**

```go
func (m *Manager) TestConnection(ctx context.Context, input SaveConnectionInput) error
func (m *Manager) DeleteConnection(ctx context.Context, id string) error
func (m *Manager) DuplicateConnection(ctx context.Context, id string) (SavedConnection, error)
func (m *Manager) IsConnected(id string) bool
```

`TestConnection` builds a temporary resolved URI, pings, and defers disconnect. `DeleteConnection` disconnects if active and deletes repository metadata and keyring entry. Duplicate copies only non-secret metadata and appends ` Copy` to the name.

- [ ] **Step 4: Wire production repositories and Wails methods**

```go
func NewApp() *App {
	dir, err := os.UserConfigDir()
	if err != nil { return NewAppWithStartupError(err) }
	repository, err := connection.NewFileRepository(filepath.Join(dir, "BSON Desk", "connections.json"))
	if err != nil { return NewAppWithStartupError(err) }
	return NewAppWithManager(connection.NewManagerWithRepository(repository, vault.NewKeyring(), nil))
}
```

Expose `TestConnection`, `DuplicateConnection`, `DeleteConnection`, and connection-state fields through `app.go`. All returned error text passes through a redaction helper that removes URI user information and known secret values.

- [ ] **Step 5: Run and commit**

Run: `go test ./... -count=1`

Expected: PASS, excluding environment-gated integration tests.

Run: `git add app.go app_test.go internal/connection && git commit -m "feat: complete connection lifecycle"`

### Task 5: Add Stable BSON Identity, Count, and Full-Document Lookup

**Files:**
- Modify: `internal/connection/manager.go`
- Modify: `internal/connection/mongo_client.go`
- Modify: `internal/connection/manager_test.go`
- Modify: `internal/document/service.go`
- Modify: `internal/document/service_test.go`

- [ ] **Step 1: Write failing document-contract tests**

```go
func TestFindReturnsTotalAndStableIdentity(t *testing.T) {
	page, err := NewService(readerWithObjectID()).Find(context.Background(), FindInput{ConnectionID:"c", Database:"d", Collection:"items", Filter:"{}", Limit:25})
	if err != nil { t.Fatal(err) }
	if page.Total != 73 || !strings.Contains(page.Documents[0].Identity, `"_id"`) { t.Fatalf("%#v", page) }
}

func TestGetIgnoresGridProjection(t *testing.T) {
	got, err := service.Get(context.Background(), GetInput{ConnectionID:"c", Database:"d", Collection:"items", Identity:`{"_id":"a"}`})
	if err != nil || !strings.Contains(got.Document, `"hidden"`) { t.Fatalf("%#v %v", got, err) }
}
```

- [ ] **Step 2: Verify RED**

Run: `go test ./internal/document -run 'TestFindReturnsTotal|TestGetIgnoresGridProjection' -count=1`

Expected: FAIL because `Total`, document identities, and `Get` do not exist.

- [ ] **Step 3: Extend driver and manager contracts**

```go
CountDocuments(ctx context.Context, database, collection string, filter any) (int64, error)
FindOneDocument(ctx context.Context, database, collection string, filter any) (bson.Raw, error)
```

Add matching manager methods with database, collection, active-client, and timeout validation.

- [ ] **Step 4: Return query rows with backend-produced identity**

```go
type DocumentRow struct {
	Identity string `json:"identity"`
	Document string `json:"document"`
}
type Page struct {
	Documents []DocumentRow `json:"documents"`
	Count int `json:"count"`
	Total int64 `json:"total"`
	Skip int64 `json:"skip"`
	Limit int64 `json:"limit"`
}
```

For every returned `bson.Raw`, extract its `_id` raw value and encode exactly `{ "_id": value }` as canonical Extended JSON. If projection excludes `_id`, return a Projection field error explaining that BSON Desk requires `_id`; do not rewrite the user's projection.

- [ ] **Step 5: Implement typed stale lookup**

```go
var ErrDocumentStale = errors.New("document no longer exists")
type GetInput struct { ConnectionID, Database, Collection, Identity string }
type DocumentResult struct { Identity, Document string }
```

`Get` parses and validates that Identity contains exactly one `_id` field, calls `FindOneDocument` without projection, and translates `mongo.ErrNoDocuments` into `ErrDocumentStale`.

- [ ] **Step 6: Run and commit**

Run: `go test ./internal/connection ./internal/document -count=1`

Expected: PASS.

Run: `git add internal/connection internal/document && git commit -m "feat: add paged BSON-safe document lookup"`

### Task 6: Implement Safe Insert, Replace, and Delete

**Files:**
- Modify: `internal/connection/manager.go`
- Modify: `internal/connection/mongo_client.go`
- Modify: `internal/connection/manager_test.go`
- Modify: `internal/document/service.go`
- Modify: `internal/document/service_test.go`
- Modify: `internal/document/integration_test.go`

- [ ] **Step 1: Write failing CRUD safety tests**

```go
func TestReplaceUsesOriginalIdentityAndRemovesReplacementID(t *testing.T) {
	reader := &fakeRawReader{matched:1, modified:1}
	_, err := NewService(reader).Replace(context.Background(), ReplaceInput{ConnectionID:"c", Database:"d", Collection:"items", Identity:`{"_id":"old"}`, Replacement:`{"_id":"changed","name":"Updated"}`})
	if err != nil { t.Fatal(err) }
	filter := reader.replaceFilter.(bson.D)
	replacement := reader.replacement.(bson.D)
	if filter[0].Value != "old" || hasKey(replacement, "_id") { t.Fatalf("filter=%#v replacement=%#v", filter, replacement) }
}

func TestReplaceReturnsStaleWhenNothingMatched(t *testing.T) {
	_, err := NewService(&fakeRawReader{}).Replace(context.Background(), ReplaceInput{ConnectionID:"c", Database:"d", Collection:"items", Identity:`{"_id":"gone"}`, Replacement:`{"name":"Updated"}`})
	if !errors.Is(err, ErrDocumentStale) { t.Fatalf("got %v", err) }
}

func TestDeleteUsesOneExactIdentity(t *testing.T) {
	reader := &fakeRawReader{deleted:1}
	result, err := NewService(reader).Delete(context.Background(), DeleteInput{ConnectionID:"c", Database:"d", Collection:"items", Identity:`{"_id":{"$oid":"573a1390f29313caabcd42e8"}}`})
	if err != nil || result.DeletedCount != 1 { t.Fatalf("result=%#v err=%v", result, err) }
	filter := reader.deleteFilter.(bson.D)
	if len(filter) != 1 || filter[0].Key != "_id" { t.Fatalf("filter=%#v", filter) }
}

func TestInsertReturnsCanonicalInsertedIdentity(t *testing.T) {
	reader := &fakeRawReader{insertedID:"new-id"}
	result, err := NewService(reader).Insert(context.Background(), InsertInput{ConnectionID:"c", Database:"d", Collection:"items", Document:`{"name":"New"}`})
	if err != nil || result.Identity != `{"_id":"new-id"}` { t.Fatalf("result=%#v err=%v", result, err) }
}

func TestInvalidInsertPerformsNoWrite(t *testing.T) {
	reader := &fakeRawReader{}
	_, err := NewService(reader).Insert(context.Background(), InsertInput{ConnectionID:"c", Database:"d", Collection:"items", Document:`{"name":`})
	if err == nil || reader.insertCalls != 0 { t.Fatalf("err=%v calls=%d", err, reader.insertCalls) }
}
```

- [ ] **Step 2: Verify RED**

Run: `go test ./internal/document -run 'TestReplace|TestDelete|TestInsert' -count=1`

Expected: FAIL because the safe contracts do not exist.

- [ ] **Step 3: Add exact driver operations**

```go
InsertDocument(ctx context.Context, database, collection string, document any) (any, error)
ReplaceDocument(ctx context.Context, database, collection string, filter, replacement any) (int64, int64, error)
DeleteDocument(ctx context.Context, database, collection string, filter any) (int64, error)
```

Mongo implementation uses `InsertOne`, `ReplaceOne` with default no-upsert behavior, and `DeleteOne` only.

- [ ] **Step 4: Add service inputs and results**

```go
type InsertInput struct { ConnectionID, Database, Collection, Document string }
type InsertResult struct { Identity string `json:"identity"` }
type ReplaceInput struct { ConnectionID, Database, Collection, Identity, Replacement string }
type DeleteInput struct { ConnectionID, Database, Collection, Identity string }
type DeleteResult struct { DeletedCount int64 `json:"deletedCount"` }
```

Replacement parsing rejects operators, removes `_id`, and preserves every other BSON type. Zero matched/deleted counts return `ErrDocumentStale`. The service validates Identity as exactly one `_id` before making a driver call.

- [ ] **Step 5: Extend the real MongoDB integration test**

Seed Date and Decimal128 fields, query with projection, call `Get`, replace one normal field, and assert hidden fields and BSON types remain. Insert one document, cancel is covered in frontend tests, then delete exactly the inserted identity and assert one deletion.

- [ ] **Step 6: Run and commit**

Run: `BSON_DESK_TEST_MONGODB_URI=mongodb://127.0.0.1:27017 go test ./internal/document -count=1`

Expected: PASS against local MongoDB.

Run: `git add internal/connection internal/document && git commit -m "feat: add safe document CRUD"`

### Task 7: Add Read-Only Index Listing and Persistent Query History

**Files:**
- Modify: `internal/connection/manager.go`
- Modify: `internal/connection/mongo_client.go`
- Modify: `internal/document/service.go`
- Modify: `internal/document/service_test.go`
- Create: `internal/history/repository.go`
- Create: `internal/history/file_repository.go`
- Create: `internal/history/repository_test.go`
- Modify: `app.go`
- Modify: `app_test.go`

- [ ] **Step 1: Write failing index and history tests**

```go
func TestListIndexesPreservesKeyOrderAndOptions(t *testing.T) {
	ttl := int64(3600)
	reader := &fakeRawReader{indexes: []connection.IndexInfo{{Name:"compound", Keys:`{"tenant":1,"createdAt":-1}`, Unique:true, Sparse:true, ExpireAfterSeconds:&ttl}}}
	indexes, err := NewService(reader).ListIndexes(context.Background(), IndexInput{ConnectionID:"c", Database:"d", Collection:"items"})
	if err != nil || len(indexes) != 1 || indexes[0].Keys != `{"tenant":1,"createdAt":-1}` || !indexes[0].Unique || *indexes[0].ExpireAfterSeconds != 3600 { t.Fatalf("indexes=%#v err=%v", indexes, err) }
}

func TestHistoryKeepsNewestFiftySuccessfulQueries(t *testing.T) {
	repository := NewMemoryRepository()
	for index := 0; index < 51; index++ { repository.Append(context.Background(), Entry{ID:strconv.Itoa(index)}) }
	entries, err := repository.List(context.Background())
	if err != nil || len(entries) != 50 || entries[0].ID != "50" || entries[49].ID != "1" { t.Fatalf("entries=%#v err=%v", entries, err) }
}

func TestFailedQueryIsNotRecorded(t *testing.T) {
	history := history.NewMemoryRepository()
	app := NewAppWithServices(connectionManagerReturning(errors.New("query failed")), history)
	_, _ = app.FindDocuments(document.FindInput{ConnectionID:"c", Database:"d", Collection:"items", Filter:"{}"})
	entries, _ := history.List(context.Background())
	if len(entries) != 0 { t.Fatalf("entries=%#v", entries) }
}
```

- [ ] **Step 2: Verify RED**

Run: `go test ./internal/document ./internal/history -count=1`

Expected: FAIL because index and history packages are absent.

- [ ] **Step 3: Implement index DTOs and driver listing**

```go
type IndexInfo struct {
	Name string `json:"name"`
	Keys string `json:"keys"`
	Unique bool `json:"unique"`
	Sparse bool `json:"sparse"`
	ExpireAfterSeconds *int64 `json:"expireAfterSeconds,omitempty"`
}
```

Use the MongoDB driver's index specification API and canonical Extended JSON for ordered keys. Expose only read operations.

- [ ] **Step 4: Implement bounded atomic history**

```go
type Entry struct {
	ID, ConnectionID, Database, Collection string
	Filter, Sort, Projection string
	Skip, Limit int64
	ExecutedAt string
	DurationMilliseconds int64
	ResultCount int
	Total int64
}
```

`Repository.Append` prepends, truncates to 50, and atomically writes `query-history.json`. `App.FindDocuments` records only after success; list and delete-all bindings never include connection URI or credentials.

- [ ] **Step 5: Run and commit**

Run: `go test ./... -count=1`

Expected: PASS.

Run: `git add app.go app_test.go internal && git commit -m "feat: add indexes and query history"`

### Task 8: Create the Typed Frontend Boundary and Collection Store

**Files:**
- Create: `frontend/src/lib/types.ts`
- Create: `frontend/src/lib/backend.ts`
- Create: `frontend/src/composables/useCollectionWorkspace.ts`
- Create: `frontend/src/composables/useCollectionWorkspace.spec.ts`

- [ ] **Step 1: Write failing state tests**

```ts
it('restores query state independently per collection', () => {
  const workspace = useCollectionWorkspace(fakeBackend())
  workspace.openCollection('c/db/a')
  workspace.query.filter = '{"name":"A"}'
  workspace.inspectorMode.value = 'json'
  workspace.openCollection('c/db/b')
  workspace.query.filter = '{"name":"B"}'
  workspace.openCollection('c/db/a')
  expect(workspace.query.filter).toBe('{"name":"A"}')
  expect(workspace.inspectorMode.value).toBe('json')
})

it('keeps the previous page when a newer query fails', async () => {
  const backend = fakeBackend()
  backend.findDocuments.mockResolvedValueOnce(pageWith('first')).mockRejectedValueOnce(new Error('bad filter'))
  const workspace = useCollectionWorkspace(backend)
  await workspace.runQuery()
  await workspace.runQuery()
  expect(workspace.page.value?.documents[0].document).toContain('first')
  expect(workspace.queryError.value).toContain('bad filter')
})

it('ignores a stale inspector response', async () => {
  const first = deferred<DocumentResult>()
  const second = deferred<DocumentResult>()
  const backend = fakeBackend()
  backend.getDocument.mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise)
  const workspace = useCollectionWorkspace(backend)
  const a = workspace.selectDocument('{"_id":"a"}')
  const b = workspace.selectDocument('{"_id":"b"}')
  second.resolve({identity:'{"_id":"b"}', document:'{"_id":"b"}'})
  await b
  first.resolve({identity:'{"_id":"a"}', document:'{"_id":"a"}'})
  await a
  expect(workspace.selectedDocument.value?.identity).toContain('"b"')
})
```

- [ ] **Step 2: Verify RED**

Run: `cd frontend && npm run test:unit -- useCollectionWorkspace`

Expected: FAIL because the composable does not exist.

- [ ] **Step 3: Define stable frontend DTOs**

Mirror Go JSON names exactly in `types.ts`: `SavedConnection`, `FindInput`, `DocumentRow`, `Page`, `DocumentResult`, `IndexInfo`, and `QueryHistoryEntry`. `backend.ts` wraps generated Wails calls and provides deterministic preview data only when `window.go` is absent.

- [ ] **Step 4: Implement per-collection state and request tokens**

```ts
interface CollectionSession {
  filter: string; sort: string; projection: string; skip: number; limit: number
  inspectorMode: 'tree' | 'json'; selectedIdentity: string | null
}
```

Use a `Map<string, CollectionSession>` keyed by connection/database/collection. Increment separate query and inspector request counters and apply responses only when their token still matches.

- [ ] **Step 5: Run and commit**

Run: `cd frontend && npm run test:unit`

Expected: composable tests and the existing App smoke test PASS.

Run: `git add frontend/src/lib frontend/src/composables && git commit -m "feat: add typed collection workspace state"`

### Task 9: Build Connection and Explorer Components

**Files:**
- Create: `frontend/src/components/ConnectionPanel.vue`
- Create: `frontend/src/components/ConnectionDialog.vue`
- Create: `frontend/src/components/ExplorerTree.vue`
- Create: `frontend/src/components/ConnectionDialog.spec.ts`
- Modify: `frontend/src/style.css`

- [ ] **Step 1: Write failing connection UI tests**

```ts
it('renders all credential fields inside one bounded form', () => {
  const wrapper = mount(ConnectionDialog, {props:{open:true, profile:null, busy:false, error:''}})
  expect(wrapper.get('input[name="uri"]')).toBeTruthy()
  expect(wrapper.get('input[name="username"]')).toBeTruthy()
  expect(wrapper.get('input[name="password"][type="password"]')).toBeTruthy()
  expect(wrapper.get('input[name="authenticationDatabase"]')).toBeTruthy()
  expect(wrapper.get('form').classes()).toContain('connection-form')
})

it('keeps the dialog open when save-and-connect fails', async () => {
  const wrapper = mount(ConnectionDialog, {props:{open:true, profile:null, busy:false, error:'Authentication failed'}})
  expect(wrapper.get('[role="dialog"]').isVisible()).toBe(true)
  expect(wrapper.get('[role="alert"]').text()).toContain('Authentication failed')
})

it('emits every profile command', async () => {
  const wrapper = mount(ConnectionPanel, {props:{connections:[profile('local')], activeConnectionId:'local'}})
  for (const action of ['edit','duplicate','disconnect','delete']) await wrapper.get(`[data-action="${action}"]`).trigger('click')
  expect(wrapper.emitted('edit')).toHaveLength(1)
  expect(wrapper.emitted('duplicate')).toHaveLength(1)
  expect(wrapper.emitted('disconnect')).toHaveLength(1)
  expect(wrapper.emitted('delete')).toHaveLength(1)
})
```

- [ ] **Step 2: Verify RED**

Run: `cd frontend && npm run test:unit -- ConnectionDialog`

Expected: FAIL because the components do not exist.

- [ ] **Step 3: Implement the connection workflows**

Use real labels, password masking, `autocomplete="new-password"`, inline errors, Test, Save, and Save and connect. Blank edit password keeps the secret; a checkbox sets `clearPassword`. Use lucide icons for edit, duplicate, disconnect, delete, close, and refresh with tooltips.

- [ ] **Step 4: Implement clear explorer hierarchy**

Render connection, database, and collection as separate tree levels with fixed 20px indentation increments, connecting guide lines, collection icons, selected-row background, and no floating card around tree children.

- [ ] **Step 5: Run and commit**

Run: `cd frontend && npm run test:unit -- ConnectionDialog`

Expected: PASS.

Run: `git add frontend/src/components frontend/src/style.css && git commit -m "feat: add connection and explorer workflows"`

### Task 10: Build the Query Grid and Full-Document Inspector

**Files:**
- Create: `frontend/src/components/QueryBar.vue`
- Create: `frontend/src/components/DocumentGrid.vue`
- Create: `frontend/src/components/DocumentInspector.vue`
- Create: `frontend/src/components/QueryBar.spec.ts`
- Create: `frontend/src/components/DocumentGrid.spec.ts`
- Create: `frontend/src/components/DocumentInspector.spec.ts`
- Create: `frontend/src/lib/documentTree.ts`

- [ ] **Step 1: Write failing interaction tests**

```ts
it('runs filter and advanced options from one query surface', async () => {
  const wrapper = mount(QueryBar, {props:{modelValue:queryState()}})
  await wrapper.get('[data-action="advanced"]').trigger('click')
  await wrapper.get('textarea[name="sort"]').setValue('{"year":-1}')
  await wrapper.get('textarea[name="projection"]').setValue('{"title":1}')
  await wrapper.get('[data-action="run"]').trigger('click')
  expect(wrapper.emitted('run')?.[0][0]).toMatchObject({sort:'{"year":-1}', projection:'{"title":1}'})
})

it('shows total pages and emits bounded navigation', async () => {
  const wrapper = mount(DocumentGrid, {props:{documents:rows(25), total:73, skip:25, limit:25, selectedIdentity:null}})
  expect(wrapper.text()).toContain('2 / 3')
  await wrapper.get('[data-action="previous"]').trigger('click')
  await wrapper.get('[data-action="next"]').trigger('click')
  expect(wrapper.emitted('page')).toEqual([[0], [50]])
})

it('selects a projected row by backend identity', async () => {
  const row = {identity:'{"_id":"a"}', document:'{"title":"Projected"}'}
  const wrapper = mount(DocumentGrid, {props:{documents:[row], total:1, skip:0, limit:25, selectedIdentity:null}})
  await wrapper.get('tbody tr').trigger('click')
  expect(wrapper.emitted('select')).toEqual([[row.identity]])
})

it('switches between tree and raw Extended JSON', async () => {
  const result = {identity:'{"_id":"a"}', document:'{"_id":"a","when":{"$date":"2026-08-12T00:00:00Z"}}'}
  const wrapper = mount(DocumentInspector, {props:{document:result, mode:'tree', loading:false, error:''}})
  expect(wrapper.get('[data-testid="document-tree"]').text()).toContain('when')
  await wrapper.setProps({mode:'json'})
  expect(wrapper.get('pre').text()).toContain('$date')
})
```

- [ ] **Step 2: Verify RED**

Run: `cd frontend && npm run test:unit -- QueryBar DocumentGrid DocumentInspector`

Expected: FAIL because the components do not exist.

- [ ] **Step 3: Implement compact query controls**

Keep Filter and Run visible. Advanced reveals Sort, Projection, and Skip in an unframed drawer. Associate parse errors with the named field and keep prior rows visible. Page-size options are 25, 50, 100, and 250.

- [ ] **Step 4: Implement stable grid and pagination**

Use fixed header and row heights, bounded cell width, horizontal scrolling, and compact rendering for nested values. Footer computes `Math.max(1, Math.ceil(total / limit))`, disables previous at skip zero, and disables next when `skip + count >= total`.

- [ ] **Step 5: Implement the sibling inspector**

Inspector receives a `DocumentResult` fetched by identity, supports Tree/JSON segmented modes, Retry, collapse, and action events. Tree rows show key, BSON-aware type, and compact value without mutating parsed source data.

- [ ] **Step 6: Run and commit**

Run: `cd frontend && npm run test:unit -- QueryBar DocumentGrid DocumentInspector`

Expected: PASS.

Run: `git add frontend/src/components frontend/src/lib/documentTree.ts && git commit -m "feat: add document grid and inspector"`

### Task 11: Build CRUD Dialogs, Indexes, History, and Compose App

**Files:**
- Create: `frontend/src/components/DocumentEditorDialog.vue`
- Create: `frontend/src/components/ConfirmDeleteDialog.vue`
- Create: `frontend/src/components/IndexList.vue`
- Create: `frontend/src/components/QueryHistory.vue`
- Create: `frontend/src/components/DocumentEditorDialog.spec.ts`
- Create: `frontend/src/components/ConfirmDeleteDialog.spec.ts`
- Create: `frontend/src/components/QueryHistory.spec.ts`
- Create: `frontend/src/components/CollectionWorkspace.vue`
- Rewrite: `frontend/src/App.vue`
- Modify: `frontend/src/App.spec.ts`
- Modify: `frontend/src/style.css`

- [ ] **Step 1: Write failing end-to-end component tests**

```ts
it('duplicates a full document after removing only top-level _id', async () => {
  const wrapper = mount(CollectionWorkspace, {props:workspaceProps({document:'{"_id":"a","nested":{"_id":"keep"},"name":"A"}'})})
  await wrapper.get('[data-action="duplicate-document"]').trigger('click')
  const editor = wrapper.getComponent(DocumentEditorDialog)
  expect(editor.props('document')).toBe('{\n  "nested": {\n    "_id": "keep"\n  },\n  "name": "A"\n}')
})

it('does not emit delete when confirmation is canceled', async () => {
  const wrapper = mount(ConfirmDeleteDialog, {props:{open:true, database:'db', collection:'items', identity:'{"_id":"a"}', busy:false, error:''}})
  await wrapper.get('[data-action="cancel"]').trigger('click')
  expect(wrapper.emitted('confirm')).toBeUndefined()
  expect(wrapper.emitted('cancel')).toHaveLength(1)
})

it('confirms the exact selected identity', async () => {
  const identity = '{"_id":"a"}'
  const wrapper = mount(ConfirmDeleteDialog, {props:{open:true, database:'db', collection:'items', identity, busy:false, error:''}})
  expect(wrapper.text()).toContain('db.items')
  expect(wrapper.text()).toContain(identity)
  await wrapper.get('[data-action="confirm"]').trigger('click')
  expect(wrapper.emitted('confirm')).toEqual([[identity]])
})

it('restores history without querying until rerun', async () => {
  const entry = historyEntry({filter:'{"active":true}'})
  const wrapper = mount(QueryHistory, {props:{entries:[entry], loading:false, error:''}})
  await wrapper.get('[data-entry-id="history-1"]').trigger('click')
  expect(wrapper.emitted('restore')).toEqual([[entry]])
  expect(wrapper.emitted('rerun')).toBeUndefined()
  await wrapper.get('[data-action="rerun"]').trigger('click')
  expect(wrapper.emitted('rerun')).toEqual([[entry]])
})

it('shows real index details without mutation actions', () => {
  const wrapper = mount(IndexList, {props:{indexes:[{name:'tenant_created',keys:'{"tenant":1,"createdAt":-1}',unique:true,sparse:false,expireAfterSeconds:null}],loading:false,error:''}})
  expect(wrapper.text()).toContain('tenant_created')
  expect(wrapper.text()).toContain('Unique')
  expect(wrapper.find('[data-action="delete-index"]').exists()).toBe(false)
})
```

- [ ] **Step 2: Verify RED**

Run: `cd frontend && npm run test:unit`

Expected: FAIL for missing components and the old shell.

- [ ] **Step 3: Implement document dialogs**

Insert accepts one Extended JSON object. Edit displays immutable `_id` separately and sends the original `identity` plus replacement text. Duplicate parses the backend full document, removes only top-level `_id`, and opens Insert. Delete requires explicit confirmation and never accepts a general filter.

- [ ] **Step 4: Implement indexes and history views**

IndexList presents ordered keys, Unique, Sparse, and TTL. QueryHistory lists the latest 50 successful entries, restores controls on selection, and emits a separate rerun event. No index mutation or failed-history entries appear.

- [ ] **Step 5: Compose the thin application**

`App.vue` owns active connection/database/collection identifiers and delegates all behavior to the backend adapter and collection composable. Remove old tabs, preview placeholders, `openInsert`, `exportDocuments`, and `openDeletePreview` stubs. Primary workspace actions are only Insert, Refresh, and inspector collapse.

- [ ] **Step 6: Run and commit**

Run: `cd frontend && npm run test:unit && npm run build`

Expected: all Vitest tests PASS and Vite production build succeeds.

Run: `git add frontend && git commit -m "feat: complete MongoDB workspace UI"`

### Task 12: Responsive, Integration, Packaging, and Release Verification

**Files:**
- Modify: `frontend/src/style.css`
- Modify: `app_test.go`
- Modify: `internal/document/integration_test.go`
- Modify: `README.md`
- Modify: `README.zh-CN.md`
- Modify: `CHANGELOG.md`

- [ ] **Step 1: Add final acceptance assertions**

Backend integration must assert profile persistence across repository instances, paged total, projection-safe full lookup, Date and Decimal128 preservation, insert, stale replacement, exact delete, and real index fields. Frontend tests must assert no deferred controls and no disabled placeholder commands.

- [ ] **Step 2: Run all automated tests**

Run: `go test ./... -count=1`

Expected: PASS with only environment-gated integration tests skipped.

Run: `BSON_DESK_TEST_MONGODB_URI=mongodb://127.0.0.1:27017 go test ./... -count=1`

Expected: PASS with real MongoDB CRUD and index tests executed.

Run: `cd frontend && npm run test:unit && npm run build`

Expected: PASS.

- [ ] **Step 3: Verify responsive layouts in the real browser**

Start Wails development mode, then use Playwright screenshots at 1280x820, 1440x900, and 900x760. At desktop widths the inspector is a fixed sibling pane; at 900px it is an overlay drawer. Verify no dialog input exceeds its border, no text overlaps, the explorer hierarchy is obvious, and the grid keeps a usable horizontal viewport.

- [ ] **Step 4: Build and verify the macOS application**

Run: `wails build -clean`

Expected: `build/bin/BSON Desk.app` is produced.

Run: `codesign --verify --deep --strict "build/bin/BSON Desk.app"`

Expected: exit code 0.

Launch the bundle, create and use a real local profile, quit and relaunch, then repeat the ten journeys from the approved design specification. Confirm `connections.json` contains no password and user-facing errors contain no credentials.

- [ ] **Step 5: Update public documentation**

README files describe the implemented feature set and clearly list deferred import/export, scripts, aggregation, SSH/TLS, and index mutation. CHANGELOG records the core usability release without claiming deferred features.

- [ ] **Step 6: Final quality gates and commit**

Run: `grep -RInE 'TODO|TBD|openInsert|exportDocuments|openDeletePreview|disabled' frontend/src internal app.go`

Expected: no unfinished product placeholders; legitimate HTML disabled bindings are manually reviewed.

Run: `git diff --check && git status --short`

Expected: no whitespace errors and only intended release changes before commit.

Run: `git add README.md README.zh-CN.md CHANGELOG.md app_test.go internal/document/integration_test.go frontend/src/style.css && git commit -m "release: verify core usability overhaul"`
