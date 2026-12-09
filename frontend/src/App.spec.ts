import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App.vue'

const api = vi.hoisted(() => ({
  listConnections: vi.fn(),
  saveConnection: vi.fn(),
  testConnection: vi.fn(),
  duplicateConnection: vi.fn(),
  deleteConnection: vi.fn(),
  connect: vi.fn(),
  disconnect: vi.fn(),
  isConnected: vi.fn(),
  listDatabases: vi.fn(),
  listCollections: vi.fn(),
  findDocuments: vi.fn(),
  getDocument: vi.fn(),
  insertDocument: vi.fn(),
  replaceDocument: vi.fn(),
  deleteDocument: vi.fn(),
  listIndexes: vi.fn(),
  listQueryHistory: vi.fn(),
  clearQueryHistory: vi.fn(),
}))

vi.mock('./lib/backend', () => ({ createBackend: () => api }))

const profile = {
  id: 'local',
  name: 'Local MongoDB',
  uri: 'mongodb://127.0.0.1:27017',
  hasPassword: false,
  createdAt: '2026-08-12T00:00:00Z',
  updatedAt: '2026-08-12T00:00:00Z',
}

describe('App', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    api.listConnections.mockResolvedValue([])
    api.isConnected.mockResolvedValue(false)
    api.listDatabases.mockResolvedValue([])
  })

  it('renders the explorer and document workspace without deferred controls', () => {
    const wrapper = mount(App)

    expect.soft(wrapper.find('[data-testid="explorer"]').exists()).toBe(true)
    expect.soft(wrapper.find('[data-testid="document-workspace"]').exists()).toBe(true)
    expect.soft(wrapper.text()).not.toContain('Import')
    expect.soft(wrapper.text()).not.toContain('Export')
  })

  it('keeps the connection dialog open when save succeeds but connect fails', async () => {
    api.listConnections.mockResolvedValue([profile])
    api.saveConnection.mockResolvedValue(profile)
    api.connect.mockRejectedValue(new Error('Authentication failed'))
    const wrapper = mount(App)
    await flushPromises()

    await wrapper.get('[aria-label="New connection"]').trigger('click')
    await wrapper.get('input[name="name"]').setValue('Local MongoDB')
    await wrapper.get('.connection-dialog').trigger('submit')
    await flushPromises()

    expect(wrapper.get('[role="dialog"]').isVisible()).toBe(true)
    expect(wrapper.get('[role="alert"]').text()).toContain('Authentication failed')
  })

  it('keeps the confirmed document fixed when the background selection changes', async () => {
    api.listConnections.mockResolvedValue([profile])
    api.isConnected.mockResolvedValue(true)
    api.listDatabases.mockResolvedValue(['sample'])
    api.listCollections.mockResolvedValue(['items'])
    const documents = ['a', 'b'].map((id) => ({
      identity: JSON.stringify({ _id: id }),
      document: JSON.stringify({ _id: id }),
    }))
    api.findDocuments.mockResolvedValue({ documents, count: 2, total: 2, skip: 0, limit: 100 })
    api.getDocument.mockImplementation(async (_target, identity) => documents.find((row) => row.identity === identity))
    const wrapper = mount(App)
    await flushPromises()
    await wrapper.get('.database-node').trigger('click')
    await flushPromises()
    await wrapper.get('.collection-node').trigger('click')
    await flushPromises()
    const [first, second] = wrapper.findAll('.data-grid tbody tr')
    await first.trigger('click')
    await flushPromises()
    await wrapper.get('[data-action="delete-document"]').trigger('click')
    await second.trigger('click')
    await flushPromises()

    expect.soft(wrapper.get('.delete-identity').text()).toBe(documents[0].identity)
    await wrapper.get('.confirm-dialog [data-action="confirm"]').trigger('click')
    await flushPromises()
    expect(api.deleteDocument).toHaveBeenCalledWith({ connectionId: 'local', database: 'sample', collection: 'items' }, documents[0].identity)
    wrapper.unmount()
  })

  it('keeps a database-tools menu on the connection where it was opened', async () => {
    vi.stubGlobal('go', { main: { App: { PreviewScriptFile: vi.fn() } } })
    const other = { ...profile, id: 'other', name: 'Other MongoDB' }
    api.listConnections.mockResolvedValue([profile, other])
    api.isConnected.mockResolvedValue(true)
    api.listDatabases.mockResolvedValue(['sample'])
    const wrapper = mount(App)
    try {
      await flushPromises()
      await wrapper.get('.database-node').trigger('contextmenu')
      await wrapper.findAll('.connection-select')[1].trigger('click')
      await flushPromises()
      await wrapper.findAll('[role="menuitem"]').find((item) => item.text() === 'mongorestore')?.trigger('click')
      expect(wrapper.get('[role="dialog"]').text()).toContain('Local MongoDB / sample')
    } finally {
      wrapper.unmount()
      vi.unstubAllGlobals()
    }
  })
})
