import {
  ClearQueryHistory,
  Connect,
  DeleteConnection,
  DeleteDocument,
  Disconnect,
  DuplicateConnection,
  FindDocuments,
  GetDocument,
  InsertDocument,
  IsConnected,
  ListCollections,
  ListConnections,
  ListDatabases,
  ListIndexes,
  ListQueryHistory,
  ReplaceDocument,
  SaveConnection,
  TestConnection,
} from '../../wailsjs/go/main/App'
import type {
  Backend,
  CollectionTarget,
  DocumentResult,
  FindInput,
  IndexInfo,
  Page,
  QueryHistoryEntry,
  SavedConnection,
  SaveConnectionInput,
} from './types'

const previewConnection: SavedConnection = {
  id: 'preview-local',
  name: 'Local MongoDB',
  uri: 'mongodb://127.0.0.1:27017',
  hasPassword: false,
  createdAt: new Date().toISOString(),
  updatedAt: new Date().toISOString(),
}

const initialPreviewRows = [
  { identity: '{"_id":"a"}', document: '{"_id":"a","name":"Atlas","status":"active","score":98,"profile":{"team":"Data"}}' },
  { identity: '{"_id":"b"}', document: '{"_id":"b","name":"Boreal","status":"paused","score":84,"profile":{"team":"Platform"}}' },
  { identity: '{"_id":"c"}', document: '{"_id":"c","name":"Cedar","status":"active","score":91,"profile":{"team":"Product"}}' },
]

function runtimeAvailable() {
  return typeof window !== 'undefined' && Boolean((window as unknown as { go?: unknown }).go)
}

const wailsBackend: Backend = {
  listConnections: () => ListConnections() as Promise<SavedConnection[]>,
  saveConnection: (input) => SaveConnection(input) as Promise<SavedConnection>,
  testConnection: (input) => TestConnection(input),
  duplicateConnection: (id) => DuplicateConnection(id) as Promise<SavedConnection>,
  deleteConnection: (id) => DeleteConnection(id),
  connect: (id) => Connect(id),
  disconnect: (id) => Disconnect(id),
  isConnected: (id) => IsConnected(id),
  listDatabases: (id) => ListDatabases(id),
  listCollections: (id, database) => ListCollections(id, database),
  findDocuments: (input) => FindDocuments(input) as Promise<Page>,
  getDocument: (target, identity) => GetDocument({ ...target, identity }) as Promise<DocumentResult>,
  insertDocument: (target, document) => InsertDocument({ ...target, document }),
  replaceDocument: (target, identity, replacement) => ReplaceDocument({ ...target, identity, replacement }),
  deleteDocument: (target, identity) => DeleteDocument({ ...target, identity }),
  listIndexes: (target) => ListIndexes(target) as Promise<IndexInfo[]>,
  listQueryHistory: () => ListQueryHistory() as Promise<QueryHistoryEntry[]>,
  clearQueryHistory: () => ClearQueryHistory(),
}

export function createPreviewBackend(): Backend {
  const connections = new Map([[previewConnection.id, { ...previewConnection }]])
  const connected = new Set([previewConnection.id])
  const rowsByCollection = new Map<string, DocumentResult[]>([
    [collectionKey({ connectionId: previewConnection.id, database: 'sample_mflix', collection: 'movies' }), initialPreviewRows.map((row) => ({ ...row }))],
  ])
  let history: QueryHistoryEntry[] = []

  function requireConnection(id: string) {
    const connection = connections.get(id)
    if (!connection) throw new Error('The saved connection no longer exists')
    return connection
  }

  function rows(target: CollectionTarget) {
    const key = collectionKey(target)
    let value = rowsByCollection.get(key)
    if (!value) {
      value = []
      rowsByCollection.set(key, value)
    }
    return value
  }

  return {
    async listConnections() { return [...connections.values()].map((item) => ({ ...item })) },
    async saveConnection(input) {
      validatePreviewConnection(input)
      const previous = input.id ? connections.get(input.id) : undefined
      const now = new Date().toISOString()
      const saved: SavedConnection = {
        id: input.id ?? randomID(),
        name: input.name,
        uri: input.uri,
        username: input.username,
        authenticationDatabase: input.authenticationDatabase,
        hasPassword: input.clearPassword ? false : Boolean(input.password) || Boolean(previous?.hasPassword),
        createdAt: previous?.createdAt ?? now,
        updatedAt: now,
      }
      connections.set(saved.id, saved)
      return { ...saved }
    },
    async testConnection(input) { validatePreviewConnection(input) },
    async duplicateConnection(id) {
      const source = requireConnection(id)
      const duplicated = { ...source, id: randomID(), name: `${source.name} Copy`, hasPassword: false, createdAt: new Date().toISOString(), updatedAt: new Date().toISOString() }
      connections.set(duplicated.id, duplicated)
      return { ...duplicated }
    },
    async deleteConnection(id) { requireConnection(id); connected.delete(id); connections.delete(id) },
    async connect(id) { requireConnection(id); connected.add(id) },
    async disconnect(id) { requireConnection(id); connected.delete(id) },
    async isConnected(id) { return connected.has(id) },
    async listDatabases(id) { requireConnection(id); return ['sample_mflix', 'analytics', 'admin'] },
    async listCollections(id, database) { requireConnection(id); return database === 'sample_mflix' ? ['movies', 'comments', 'users'] : ['events', 'metrics'] },
    async findDocuments(input) {
      requireConnection(input.connectionId)
      const started = performance.now()
      const filter = parseObject(input.filter, 'Filter')
      const sort = parseObject(input.sort, 'Sort')
      const projection = parseObject(input.projection, 'Projection')
      if (projection._id === 0 || projection._id === false) throw new Error('Projection cannot exclude _id')
      let documents = rows(input).filter((row) => matchesFilter(parseDocument(row.document), filter))
      const total = documents.length
      const skip = input.skip >= total ? Math.floor(Math.max(0, total - 1) / input.limit) * input.limit : input.skip
      documents = sortDocuments(documents, sort).slice(skip, skip + input.limit).map((row) => projectDocument(row, projection))
      const entry: QueryHistoryEntry = {
        ...input,
        skip,
        id: randomID(),
        executedAt: new Date().toISOString(),
        durationMilliseconds: Math.max(1, Math.round(performance.now() - started)),
        resultCount: documents.length,
        total,
      }
      history = [entry, ...history].slice(0, 50)
      return { documents, count: documents.length, total, skip, limit: input.limit }
    },
    async getDocument(target, identity) {
      const row = rows(target).find((item) => item.identity === identity)
      if (!row) throw new Error('The selected document no longer exists')
      return { ...row }
    },
    async insertDocument(target, source) {
      const document = parseObject(source, 'Insert document')
      if (!('_id' in document)) document._id = `preview-${randomID()}`
      const identity = identityOf(document)
      if (rows(target).some((row) => row.identity === identity)) throw new Error('A document with this _id already exists')
      rows(target).push({ identity, document: JSON.stringify(document) })
      return { identity }
    },
    async replaceDocument(target, identity, source) {
      const collection = rows(target)
      const index = collection.findIndex((item) => item.identity === identity)
      if (index < 0) throw new Error('The selected document is stale and no longer exists')
      const replacement = parseObject(source, 'Replacement document')
      replacement._id = parseDocument(identity)._id
      collection[index] = { identity, document: JSON.stringify(replacement) }
      return { matchedCount: 1, modifiedCount: 1 }
    },
    async deleteDocument(target, identity) {
      const collection = rows(target)
      const index = collection.findIndex((item) => item.identity === identity)
      if (index < 0) throw new Error('The selected document is stale and no longer exists')
      collection.splice(index, 1)
      return { deletedCount: 1 }
    },
    async listIndexes() { return [{ name: '_id_', keys: '{"_id":1}', unique: true, sparse: false }, { name: 'status_1_score_-1', keys: '{"status":1,"score":-1}', unique: false, sparse: true }] },
    async listQueryHistory() { return history.map((entry) => ({ ...entry })) },
    async clearQueryHistory() { history = [] },
  }
}

function validatePreviewConnection(input: SaveConnectionInput) {
  if (!input.name.trim()) throw new Error('Connection name is required')
  if (!/^mongodb(?:\+srv)?:\/\//.test(input.uri)) throw new Error('MongoDB URI must start with mongodb:// or mongodb+srv://')
}

function parseDocument(source: string): Record<string, unknown> {
  return JSON.parse(source) as Record<string, unknown>
}

function parseObject(source: string, field: string): Record<string, unknown> {
  try {
    const value = parseDocument(source || '{}')
    if (!value || Array.isArray(value) || typeof value !== 'object') throw new Error()
    return value
  } catch {
    throw new Error(`${field} must be a valid Extended JSON object`)
  }
}

function collectionKey(target: CollectionTarget) {
  return `${target.connectionId}\u0000${target.database}\u0000${target.collection}`
}

function identityOf(document: Record<string, unknown>) {
  return JSON.stringify({ _id: document._id })
}

function randomID() {
  return globalThis.crypto?.randomUUID?.() ?? `${Date.now()}-${Math.random().toString(16).slice(2)}`
}

function valueAt(document: Record<string, unknown>, path: string): unknown {
  return path.split('.').reduce<unknown>((value, key) => value && typeof value === 'object' ? (value as Record<string, unknown>)[key] : undefined, document)
}

function matchesFilter(document: Record<string, unknown>, filter: Record<string, unknown>) {
  return Object.entries(filter).every(([field, expected]) => {
    const actual = valueAt(document, field)
    if (expected && typeof expected === 'object' && !Array.isArray(expected)) {
      return Object.entries(expected as Record<string, unknown>).every(([operator, operand]) => {
        if (operator === '$ne') return actual !== operand
        if (operator === '$gt') return (actual as number) > (operand as number)
        if (operator === '$gte') return (actual as number) >= (operand as number)
        if (operator === '$lt') return (actual as number) < (operand as number)
        if (operator === '$lte') return (actual as number) <= (operand as number)
        if (operator === '$in' && Array.isArray(operand)) return operand.includes(actual)
        return false
      })
    }
    return actual === expected
  })
}

function sortDocuments(documents: DocumentResult[], sort: Record<string, unknown>) {
  const fields = Object.entries(sort)
  if (fields.length === 0) return [...documents]
  return [...documents].sort((left, right) => {
    const a = parseDocument(left.document)
    const b = parseDocument(right.document)
    for (const [field, direction] of fields) {
      const av = valueAt(a, field)
      const bv = valueAt(b, field)
      if (av === bv) continue
      return (av! < bv! ? -1 : 1) * (Number(direction) < 0 ? -1 : 1)
    }
    return 0
  })
}

function projectDocument(row: DocumentResult, projection: Record<string, unknown>): DocumentResult {
  const fields = Object.entries(projection).filter(([field]) => field !== '_id')
  if (fields.length === 0) return { ...row }
  const source = parseDocument(row.document)
  const inclusive = fields.some(([, value]) => Boolean(value))
  const projected: Record<string, unknown> = inclusive ? { _id: source._id } : { ...source }
  for (const [field, value] of fields) {
    if (inclusive && value) projected[field] = valueAt(source, field)
    if (!inclusive && !value) delete projected[field]
  }
  return { identity: row.identity, document: JSON.stringify(projected) }
}

export function createBackend(): Backend {
  return runtimeAvailable() ? wailsBackend : createPreviewBackend()
}
