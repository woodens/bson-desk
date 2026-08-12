import { describe, expect, it, vi } from 'vitest'
import { useCollectionWorkspace } from './useCollectionWorkspace'
import type { Backend, DocumentResult } from '../lib/types'

function backend(): Backend {
  return {
    listConnections: vi.fn(), saveConnection: vi.fn(), testConnection: vi.fn(), duplicateConnection: vi.fn(), deleteConnection: vi.fn(), connect: vi.fn(), disconnect: vi.fn(), isConnected: vi.fn(), listDatabases: vi.fn(), listCollections: vi.fn(),
    findDocuments: vi.fn().mockResolvedValue({ documents: [], count: 0, total: 0, skip: 0, limit: 100 }),
    getDocument: vi.fn(), insertDocument: vi.fn(), replaceDocument: vi.fn(), deleteDocument: vi.fn(), listIndexes: vi.fn(), listQueryHistory: vi.fn(), clearQueryHistory: vi.fn(),
  } as Backend
}

function deferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((done) => { resolve = done })
  return { promise, resolve }
}

describe('useCollectionWorkspace', () => {
  it('restores query state per collection', () => {
    const workspace = useCollectionWorkspace(backend())
    workspace.openCollection({ connectionId: 'c', database: 'db', collection: 'a' })
    workspace.session.value!.filter = '{"name":"A"}'
    workspace.session.value!.inspectorMode = 'json'
    workspace.openCollection({ connectionId: 'c', database: 'db', collection: 'b' })
    workspace.session.value!.filter = '{"name":"B"}'
    workspace.openCollection({ connectionId: 'c', database: 'db', collection: 'a' })
    expect(workspace.session.value!.filter).toBe('{"name":"A"}')
    expect(workspace.session.value!.inspectorMode).toBe('json')
  })

  it('keeps the previous page after a query error', async () => {
    const api = backend()
    vi.mocked(api.findDocuments).mockResolvedValueOnce({ documents: [{ identity: '{"_id":"a"}', document: '{"name":"first"}' }], count: 1, total: 1, skip: 0, limit: 100 }).mockRejectedValueOnce(new Error('bad filter'))
    const workspace = useCollectionWorkspace(api)
    workspace.openCollection({ connectionId: 'c', database: 'db', collection: 'a' })
    await workspace.runQuery()
    await workspace.runQuery()
    expect(workspace.page.value?.documents[0].document).toContain('first')
    expect(workspace.queryError.value).toContain('bad filter')
  })

  it('ignores a stale inspector response', async () => {
    const first = deferred<DocumentResult>()
    const second = deferred<DocumentResult>()
    const api = backend()
    vi.mocked(api.getDocument).mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise)
    const workspace = useCollectionWorkspace(api)
    workspace.openCollection({ connectionId: 'c', database: 'db', collection: 'a' })
    const a = workspace.selectDocument('{"_id":"a"}')
    const b = workspace.selectDocument('{"_id":"b"}')
    second.resolve({ identity: '{"_id":"b"}', document: '{"_id":"b"}' })
    await b
    first.resolve({ identity: '{"_id":"a"}', document: '{"_id":"a"}' })
    await a
    expect(workspace.selectedDocument.value?.identity).toContain('"b"')
  })
})
