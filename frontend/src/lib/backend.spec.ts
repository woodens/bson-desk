import { describe, expect, it } from 'vitest'
import { createPreviewBackend } from './backend'

const target = { connectionId: 'preview-local', database: 'sample_mflix', collection: 'movies' }

describe('preview backend', () => {
  it('persists connection lifecycle changes for the current preview session', async () => {
    const backend = createPreviewBackend()
    const saved = await backend.saveConnection({ name: 'Staging', uri: 'mongodb://staging:27017', password: 'secret' })
    expect((await backend.listConnections()).find((item) => item.id === saved.id)?.hasPassword).toBe(true)

    await backend.connect(saved.id)
    expect(await backend.isConnected(saved.id)).toBe(true)
    await backend.disconnect(saved.id)
    expect(await backend.isConnected(saved.id)).toBe(false)
    await backend.deleteConnection(saved.id)
    expect((await backend.listConnections()).some((item) => item.id === saved.id)).toBe(false)
  })

  it('reflects document CRUD and successful queries in history', async () => {
    const backend = createPreviewBackend()
    const inserted = await backend.insertDocument(target, '{"name":"Delta","score":77}')
    expect((await backend.getDocument(target, inserted.identity)).document).toContain('Delta')

    await backend.replaceDocument(target, inserted.identity, '{"name":"Delta updated","score":79}')
    expect((await backend.getDocument(target, inserted.identity)).document).toContain('Delta updated')
    expect((await backend.findDocuments({ ...target, filter: '{}', sort: '{}', projection: '{}', skip: 0, limit: 2 })).total).toBe(4)
    expect(await backend.listQueryHistory()).toHaveLength(1)

    await backend.deleteDocument(target, inserted.identity)
    await expect(backend.getDocument(target, inserted.identity)).rejects.toThrow('no longer exists')
  })
})
