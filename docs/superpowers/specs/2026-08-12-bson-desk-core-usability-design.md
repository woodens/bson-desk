# BSON Desk Core Usability Design

**Date:** 2026-08-12
**Status:** Approved for implementation planning
**Product:** BSON Desk desktop MongoDB client
**Visual direction:** Document grid with a collapsible right-side inspector

## 1. Purpose

The current BSON Desk alpha proves that Wails can connect to MongoDB, browse databases and collections, run Extended JSON queries, and replace a selected document. It is not yet suitable for daily work because saved connections disappear after restart, several visible actions are placeholders, document updates can lose fields after projection, and querying, browsing, and editing are split into separate screens.

This iteration turns the existing alpha into a coherent daily-use core. It prioritizes data safety, persistent connections, complete single-document CRUD, predictable pagination, real index inspection, and query history. Features that cannot be completed end to end in this iteration will not appear as disabled controls.

## 2. Product Principles

1. **Never lose hidden data.** Projection may change the grid, but it must never determine the document used for editing or replacement.
2. **Visible actions must work.** Placeholder buttons and empty tabs are removed or hidden.
3. **Keep the user in context.** Running a query, selecting a row, inspecting a document, and editing it happen in one workspace.
4. **Credentials stay secret.** Passwords never enter connection metadata, logs, status messages, or frontend persistence.
5. **Risky actions identify their target.** Update and delete operations act on one original `_id`, never upsert, and report stale targets clearly.

## 3. Scope

### 3.1 Included

- Persistent connection profiles across application restarts
- OS-backed secret storage for connection passwords
- Create, edit, duplicate, test, connect, disconnect, and delete connection profiles
- Document grid with a collapsible right-side inspector
- Compact Filter bar plus an Advanced query drawer for Sort, Projection, Skip, and page size
- Matching document count and page navigation
- Full-document lookup by original `_id`
- Extended JSON insert, replacement update, duplicate, and guarded single-document delete
- Tree and JSON inspector modes
- Real read-only index listing
- The most recent 50 query-history entries with reload and rerun
- Clear, redacted, recoverable error feedback

### 3.2 Explicitly Deferred

- File import and export
- `mongodump`, `mongorestore`, `mongoimport`, and `mongoexport`
- Script-file execution
- Index creation or deletion
- Aggregation pipeline editor
- SSH tunnels and advanced TLS configuration
- Web client, synchronization service, plugins, and AI query generation

Deferred features must not remain as disabled primary controls in the workspace.

## 4. Workspace Design

### 4.1 Layout

The application uses three stable regions:

1. **Explorer:** connection profiles, databases, and collections.
2. **Document workspace:** collection header, query controls, grid, and pagination.
3. **Inspector:** the complete selected document with Tree and JSON modes and document actions.

The inspector has a stable desktop width and can be collapsed. At narrow window widths it becomes an overlay drawer so the grid retains a usable minimum width. The grid and inspector are sibling regions rather than nested cards.

### 4.2 Collection Header

The header shows the database and collection name, matching result count, and working commands only:

- Insert
- Refresh
- Collapse or expand inspector

Edit, Duplicate, and Delete belong to the selected-document inspector because they require a specific target. Import and Export remain absent until their complete workflows exist.

### 4.3 Query Controls

The compact query bar remains visible above the grid:

- Filter editor
- Advanced toggle
- Run button
- Current page size

The Advanced drawer contains Sort, Projection, and Skip. Running a query updates the grid in place and does not switch tabs. Invalid Extended JSON keeps the current result set visible and attaches the error to the exact invalid editor.

Query state is stored per open collection for the application session. Switching between collections restores each collection's last filter, sort, projection, skip, page size, and selected inspector mode.

### 4.4 Grid and Pagination

The grid renders the current page only. Its footer shows:

- Matching total
- Current page and page count
- Previous and next page buttons
- Page-size selector

Projection determines visible grid fields. `_id` is always requested internally even if the user's projection omits it, because selection and full-document retrieval require a stable identifier. If MongoDB rejects a conflicting projection, the query returns a field-specific error instead of modifying the projection silently.

Rows have stable height and selection state. Structured values remain compact in cells and expose their full value through the inspector rather than expanding the row.

### 4.5 Document Inspector

Selecting a grid row starts `GetDocument` using the original BSON `_id`. The inspector never reuses the projected row as an editable document.

The inspector provides:

- Tree view for scanning field hierarchy and BSON types
- JSON view containing the backend's Extended JSON representation
- Edit, Duplicate, and Delete commands
- Loading, stale-target, and error states that do not clear the grid selection

Edit opens an editor seeded from the raw full-document Extended JSON returned by the backend. The `_id` is displayed but immutable. Duplicate uses the full document with `_id` removed before opening the insert editor.

## 5. Connection Persistence

### 5.1 Separation of Responsibilities

Connection handling is split into three units:

- `ConnectionRepository`: stores non-secret connection profile metadata.
- `SecretStore`: stores and retrieves passwords or resolved secret material.
- `Manager`: owns active MongoDB clients and coordinates repository and secret operations.

The existing manager no longer owns the only copy of saved profiles in an in-memory map.

### 5.2 Metadata Storage

Connection profiles are stored as JSON in the platform application-config directory. A profile contains:

- ID
- Display name
- URI without embedded credentials
- Username
- Authentication database
- Created and updated timestamps

Writes use a temporary file followed by an atomic rename. Corrupt metadata produces a recoverable startup error and preserves the original file for diagnosis. The application does not silently replace corrupt data with an empty connection list.

### 5.3 Secret Storage

Production builds use an OS credential store:

- macOS Keychain
- Windows Credential Manager
- Linux Secret Service

Tests use the existing in-memory store. Passwords are keyed by connection ID and never returned by `ListConnections`.

Saving a connection validates ambiguous credential sources. A URI containing credentials cannot be combined with separate username or password fields. A conflicting `authSource` in the URI and form produces a clear validation error rather than silent precedence.

### 5.4 Connection Operations

- **Test:** creates a temporary MongoDB client, pings it, then always disconnects it without saving.
- **Save:** persists metadata and secret without connecting.
- **Save and connect:** saves, connects, and closes the dialog only after connection succeeds.
- **Edit:** preloads non-secret fields; an empty password means keep the existing secret.
- **Delete:** disconnects an active client, deletes metadata, and removes its secret.

Connection errors remain in the dialog and are redacted. Retrying visibly enters the connecting state.

## 6. Backend Document Contracts

### 6.1 Query Page

`FindPage` accepts connection, database, collection, Filter, Sort, Projection, Skip, and Limit. It returns:

- Current-page Extended JSON documents
- Matching total count
- Effective Skip and Limit

Count and find use the same parsed filter. The service caps page size and rejects negative Skip.

### 6.2 Full Document Lookup

`GetDocument` accepts a serialized original `_id` and fetches one complete document without projection. It returns raw Extended JSON suitable for inspection and editing. No match produces a typed stale-document error.

### 6.3 Insert

`InsertDocument` parses one Extended JSON object and inserts it. MongoDB may create `_id` when omitted. The result returns the inserted `_id`, after which the frontend refreshes the current page and loads the inserted document in the inspector when it is present in the active query.

### 6.4 Replace Update

`ReplaceDocument` receives the immutable original `_id` separately from replacement Extended JSON.

The service:

1. Parses both values as BSON.
2. Removes `_id` from the replacement document.
3. Executes one replacement using the original `_id` with no upsert.
4. Returns matched and modified counts.

Zero matches becomes a stale-document error. MongoDB immutable-field errors are translated into a user-facing message and raw driver details are not shown directly.

### 6.5 Delete

`DeleteDocument` receives only the original `_id` target and executes `DeleteOne`. The frontend confirmation names the database, collection, and formatted `_id`. Cancel performs no backend call. Zero deleted documents becomes a stale-document error.

## 7. Indexes and Query History

### 7.1 Index Listing

`ListIndexes` returns read-only index details:

- Name
- Ordered key specification
- Unique
- Sparse
- TTL duration when present

The Indexes view shows loading, empty, error, and populated states. Index mutation is deferred.

### 7.2 Query History

Successful queries are recorded after the backend returns. Failed queries remain editable but are not added to history. History stores the latest 50 entries per application profile and includes collection identity, query options, execution time, and result count.

Selecting a history entry restores it into the query controls. Rerun remains an explicit action so viewing history does not query MongoDB unexpectedly.

History contains no credentials and uses the same atomic file-write policy as connection metadata.

## 8. Error Handling and Concurrency

- Parse errors identify Filter, Sort, Projection, Insert Document, or Replacement Document.
- Newer document and inspector requests supersede older responses; stale asynchronous responses cannot overwrite current collection state.
- A query error keeps the prior successful page visible.
- Inspector errors keep the selected row and provide Retry.
- All backend errors pass through a redaction boundary before reaching status text or dialogs.
- Update and delete never upsert and never fall back to a broad filter.
- Connection deletion and permanent document deletion require explicit confirmation in the UI.

## 9. Component Boundaries

The frontend must not continue growing all behavior in one `App.vue`. The implementation extracts focused components while preserving the current Vue 3 approach:

- `ConnectionPanel`
- `ConnectionDialog`
- `ExplorerTree`
- `CollectionWorkspace`
- `QueryBar`
- `DocumentGrid`
- `DocumentInspector`
- `DocumentEditorDialog`
- `ConfirmDeleteDialog`
- `IndexList`
- `QueryHistory`

State shared across these components lives in a small collection-workspace composable or store. Extraction is limited to behavior touched by this iteration; unrelated styling and application setup are not refactored.

## 10. Verification and Acceptance

The iteration is complete only when these journeys pass against a real local MongoDB:

1. Create a connection, restart BSON Desk, and find the connection still present without any password in metadata or logs.
2. Browse a collection with more than one page, see the matching total, and navigate pages and page sizes correctly.
3. Run Filter, Sort, and Projection without leaving the Documents workspace; reopen Advanced and recover the same query.
4. Select a projected row and inspect the complete document. Edit a normal field and verify hidden fields and BSON Date and Decimal128 values remain unchanged.
5. Insert valid Extended JSON and locate the inserted document; invalid Extended JSON performs no write.
6. Cancel delete and verify no change. Confirm delete and verify exactly one original `_id` is removed.
7. Display real MongoDB index information and reload a recent query from history.
8. Recover from an invalid connection, invalid query, stale update, and stale delete with clear redacted feedback.
9. Verify the workspace at 1280x820, 1440x900, and a narrow desktop window with no overlap or input overflow; the inspector collapses or becomes a drawer as designed.
10. Pass Go unit tests, real MongoDB integration tests, frontend checks, the production frontend build, Wails packaging, and macOS launch verification.

## 11. Delivery Sequence

Implementation should proceed in dependency order:

1. Persistent connection repository and production secret store
2. Safe document service contracts and integration tests
3. Pagination, full-document inspector, and query-state flow
4. Insert, duplicate, update, and guarded delete
5. Real index listing and query history
6. Responsive visual verification, packaging, documentation, and release preparation

Each phase must leave the application in a working state and must not expose controls for unfinished later phases.
