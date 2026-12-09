export type ConnectionStatus = 'idle' | 'connecting' | 'connected' | 'error'
export type InspectorMode = 'tree' | 'json'
export type WorkspaceView = 'documents' | 'indexes' | 'history'

export interface SavedConnection {
  id: string
  name: string
  uri: string
  username?: string
  authenticationDatabase?: string
  hasPassword: boolean
  createdAt: string
  updatedAt: string
}

export interface SaveConnectionInput {
  id?: string
  name: string
  uri: string
  username?: string
  password?: string
  authenticationDatabase?: string
  clearPassword?: boolean
}

export interface ConnectionView extends SavedConnection {
  status: ConnectionStatus
}

export interface DatabaseNode {
  name: string
  expanded: boolean
  loading: boolean
  collections: string[]
}

export interface CollectionTarget {
  connectionId: string
  database: string
  collection: string
}

export interface QueryState {
  filter: string
  sort: string
  projection: string
  skip: number
  limit: number
}

export interface FindInput extends CollectionTarget, QueryState {}

export interface DocumentRow {
  identity: string
  document: string
}

export interface Page {
  documents: DocumentRow[]
  count: number
  total: number
  skip: number
  limit: number
}

export interface DocumentResult extends DocumentRow {}

export interface IndexInfo {
  name: string
  keys: string
  unique: boolean
  sparse: boolean
  expireAfterSeconds?: number
}

export interface QueryHistoryEntry extends FindInput {
  id: string
  executedAt: string
  durationMilliseconds: number
  resultCount: number
  total: number
}

export interface QuerySession extends QueryState {
  view: WorkspaceView
  inspectorMode: InspectorMode
  inspectorOpen: boolean
  selectedIdentity: string | null
  columns: string[]
  columnWidths: Record<string, number>
  page: Page | null
  document: DocumentResult | null
  queryLoading: boolean
  queryError: string
  inspectorLoading: boolean
  inspectorError: string
}

export type ToastKind = 'info' | 'success' | 'error'

export interface Toast {
  id: number
  kind: ToastKind
  message: string
}

export interface Command {
  id: string
  group: string
  label: string
  hint?: string
  run: () => void
}

export interface ContextMenuItem {
  label: string
  action: string
  danger?: boolean
  disabled?: boolean
}

export interface Backend {
  listConnections(): Promise<SavedConnection[]>
  saveConnection(input: SaveConnectionInput): Promise<SavedConnection>
  testConnection(input: SaveConnectionInput): Promise<void>
  duplicateConnection(id: string): Promise<SavedConnection>
  deleteConnection(id: string): Promise<void>
  connect(id: string): Promise<void>
  disconnect(id: string): Promise<void>
  isConnected(id: string): Promise<boolean>
  listDatabases(id: string): Promise<string[]>
  listCollections(id: string, database: string): Promise<string[]>
  findDocuments(input: FindInput): Promise<Page>
  getDocument(target: CollectionTarget, identity: string): Promise<DocumentResult>
  insertDocument(target: CollectionTarget, document: string): Promise<{ identity: string }>
  replaceDocument(target: CollectionTarget, identity: string, replacement: string): Promise<{ matchedCount: number; modifiedCount: number }>
  deleteDocument(target: CollectionTarget, identity: string): Promise<{ deletedCount: number }>
  listIndexes(target: CollectionTarget): Promise<IndexInfo[]>
  listQueryHistory(): Promise<QueryHistoryEntry[]>
  clearQueryHistory(): Promise<void>
}
