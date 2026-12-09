import { describe, expect, it, vi } from 'vitest'
import { useCollectionWorkspace } from './useCollectionWorkspace'
import type { Backend, DocumentResult, Page } from '../lib/types'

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

  it('clears the previous document while the next selected row loads and after an error', async () => {
    const failed = deferred<DocumentResult>()
    const api = backend()
    vi.mocked(api.getDocument)
      .mockResolvedValueOnce({ identity: 'a', document: '{"_id":"a"}' })
      .mockReturnValueOnce(failed.promise.then(() => { throw new Error('Document is gone') }))
    const workspace = useCollectionWorkspace(api)
    workspace.openCollection({ connectionId: 'c', database: 'db', collection: 'a' })
    await workspace.selectDocument('a')

    const selecting = workspace.selectDocument('b')
    expect.soft(workspace.selectedDocument.value).toBeNull()
    failed.resolve({ identity: 'b', document: '{}' })
    await selecting
    expect.soft(workspace.selectedDocument.value).toBeNull()
    expect(workspace.session.value?.selectedIdentity).toBe('b')
    expect(workspace.inspectorError.value).toBe('Document is gone')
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

  it('opens one tab per collection and keeps each tab\'s results', async () => {
    const api = backend()
    vi.mocked(api.findDocuments).mockResolvedValueOnce({ documents: [{ identity: 'a', document: '{"n":"a"}' }], count: 1, total: 1, skip: 0, limit: 100 }).mockResolvedValueOnce({ documents: [{ identity: 'b', document: '{"n":"b"}' }], count: 1, total: 1, skip: 0, limit: 100 })
    const workspace = useCollectionWorkspace(api)
    workspace.openCollection({ connectionId: 'c', database: 'db', collection: 'a' })
    await workspace.runQuery()
    workspace.openCollection({ connectionId: 'c', database: 'db', collection: 'b' })
    await workspace.runQuery()
    expect(workspace.tabs.value).toHaveLength(2)
    workspace.openCollection({ connectionId: 'c', database: 'db', collection: 'a' })
    expect(workspace.page.value?.documents[0].document).toContain('"a"')
    expect(api.findDocuments).toHaveBeenCalledTimes(2)
  })

  it('closes tabs and falls back to a neighbouring tab', () => {
    const workspace = useCollectionWorkspace(backend())
    for (const collection of ['a', 'b', 'c']) workspace.openCollection({ connectionId: 'one', database: 'db', collection })
    workspace.openCollection({ connectionId: 'two', database: 'db', collection: 'd' })
    workspace.closeCollection({ connectionId: 'two', database: 'db', collection: 'd' })
    expect(workspace.tabs.value).toHaveLength(3)
    expect(workspace.target.value?.collection).toBe('c')
    workspace.closeConnection('one')
    expect(workspace.tabs.value).toHaveLength(0)
    expect(workspace.target.value).toBeNull()
  })

  it('keeps a slow query in the tab that started it', async () => {
    const slow = deferred<Page>()
    const api = backend()
    vi.mocked(api.findDocuments).mockReturnValueOnce(slow.promise)
    const workspace = useCollectionWorkspace(api)
    workspace.openCollection({ connectionId: 'c', database: 'db', collection: 'a' })
    const pending = workspace.runQuery()
    workspace.openCollection({ connectionId: 'c', database: 'db', collection: 'b' })
    slow.resolve({ documents: [{ identity: 'a', document: '{"n":"a"}' }], count: 1, total: 1, skip: 0, limit: 100 })
    await pending
    expect(workspace.page.value).toBeNull()
    workspace.openCollection({ connectionId: 'c', database: 'db', collection: 'a' })
    expect(workspace.page.value?.documents[0].document).toContain('"a"')
  })

  it('closes other tabs and every tab', () => {
    const workspace = useCollectionWorkspace(backend())
    for (const collection of ['a', 'b', 'c']) workspace.openCollection({ connectionId: 'one', database: 'db', collection })
    workspace.closeOtherCollections({ connectionId: 'one', database: 'db', collection: 'b' })
    expect(workspace.tabs.value.map((tab) => tab.collection)).toEqual(['b'])
    expect(workspace.target.value?.collection).toBe('b')
    workspace.closeAllCollections()
    expect(workspace.tabs.value).toHaveLength(0)
    expect(workspace.target.value).toBeNull()
  })
})
