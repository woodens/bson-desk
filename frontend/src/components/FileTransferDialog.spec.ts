import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { ExportFile, ImportFile, PreviewImportFile } from '../../wailsjs/go/main/App'
import { main } from '../../wailsjs/go/models'
import FileTransferDialog from './FileTransferDialog.vue'

vi.mock('../../wailsjs/go/main/App', () => ({
  CancelFileTransfer: vi.fn(),
  ExportFile: vi.fn(),
  ImportFile: vi.fn(),
  PreviewImportFile: vi.fn(),
}))
vi.mock('../../wailsjs/runtime/runtime', () => ({ EventsOn: () => () => {} }))

const target = { connectionId: 'local', database: 'sample', collection: 'items' }
const query = { filter: '{"active":true}', sort: '{"name":1}', projection: '{}', skip: 100, limit: 50 }
const progress = { total: 1, processed: 1, inserted: 1, replaced: 0, skipped: 0, failed: 0, unknown: 0, written: 0 }
const preview = { id: 'sample', filename: 'items.json', format: 'json-array', total: 1, sample: ['{"name":"Fixture"}'], phrase: 'IMPORT sample.items' }

describe('FileTransferDialog', () => {
  it('requires the phrase from a preview before importing', async () => {
    vi.mocked(PreviewImportFile).mockResolvedValue(preview)
    vi.mocked(ImportFile).mockResolvedValue(main.TransferOutcome.createFrom({ progress, filename: 'items.json', canceled: false, committed: false, error: '' }))
    const wrapper = mount(FileTransferDialog, { props: { mode: 'import', target, query, connectionName: 'Local', identity: null } })
    const submit = () => wrapper.get('button[type="submit"]')
    await wrapper.get('.transfer-choose').trigger('click')
    await flushPromises()
    expect(PreviewImportFile).toHaveBeenCalledWith(target)
    expect(submit().attributes('disabled')).toBeDefined()
    await wrapper.get('input.mono-input').setValue(preview.phrase)
    expect(submit().attributes('disabled')).toBeUndefined()
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(ImportFile).toHaveBeenCalledWith(preview.id, preview.phrase, { strategy: 'skip' })
    expect(wrapper.emitted('imported')).toEqual([[target]])
  })

  it('exports all matched pages while keeping the current filter and sort', async () => {
    const wrapper = mount(FileTransferDialog, { props: { mode: 'export', target, query, connectionName: 'Local', identity: null } })
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(ExportFile).toHaveBeenCalledWith(target, {
      scope: 'query', format: 'ndjson', filter: query.filter, sort: query.sort, projection: query.projection,
      identities: [], allowFields: [], denyFields: [],
    })
  })
})
