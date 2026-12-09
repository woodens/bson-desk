import { flushPromises, mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import { ExportToolFile, PreviewToolFile, RunToolFile } from '../../wailsjs/go/main/App'
import { main } from '../../wailsjs/go/models'
import DatabaseToolsDialog from './DatabaseToolsDialog.vue'

vi.mock('../../wailsjs/go/main/App', () => ({
  CancelFileTransfer: vi.fn(),
  ExportToolFile: vi.fn(),
  PreviewToolFile: vi.fn(),
  RunToolFile: vi.fn(),
}))

const target = { connectionId: 'local', database: 'sample', collection: 'items' }
const preview = {
  id: 'preview', preview: { filename: 'sample.archive', bytes: 42, digest: 'hash', phrase: 'RESTORE sample', output: 'would restore items' },
}

it('requires a fresh preview after enabling destructive restore and executes it once', async () => {
  vi.mocked(PreviewToolFile).mockResolvedValueOnce(main.ToolFilePreview.createFrom(preview)).mockResolvedValueOnce(main.ToolFilePreview.createFrom({
    ...preview, id: 'new', preview: { ...preview.preview, phrase: 'RESTORE DROP sample' },
  }))
  vi.mocked(RunToolFile).mockResolvedValue(main.ToolFileOutcome.createFrom({
    filename: 'sample.archive', error: '', result: { canceled: false, output: 'restored', exitCode: 0 },
  }))
  const wrapper = mount(DatabaseToolsDialog, { props: { target, connectionName: 'Local', tool: 'mongorestore' } })
  const choose = () => wrapper.get('.transfer-choose').trigger('click')
  const submit = () => wrapper.get('button[type="submit"]')
  await choose()
  await flushPromises()
  expect(PreviewToolFile).toHaveBeenCalledWith('local', expect.objectContaining({ sourceDatabase: 'sample', drop: false }))
  await wrapper.get('input.mono-input').setValue('RESTORE sample')
  expect(submit().attributes('disabled')).toBeUndefined()
  await wrapper.get('input[type="checkbox"]').setValue(true)
  expect(submit().attributes('disabled')).toBeDefined()
  await wrapper.get('form').trigger('submit')
  expect(RunToolFile).not.toHaveBeenCalled()
  await choose()
  await flushPromises()
  expect(PreviewToolFile).toHaveBeenLastCalledWith('local', expect.objectContaining({ drop: true }))
  await wrapper.get('input.mono-input').setValue('RESTORE DROP sample')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(RunToolFile).toHaveBeenCalledExactlyOnceWith('new', 'RESTORE DROP sample')
  expect(wrapper.emitted('changed')).toEqual([[{ ...target, collection: '' }]])
  expect(wrapper.text()).toContain('restored')
})

it('allows CSV field selection only for the collection on the pinned server', async () => {
  const wrapper = mount(DatabaseToolsDialog, { props: { target, connectionName: 'Local', tool: 'mongoexport' } })
  await wrapper.get('select').setValue('csv')
  expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeDefined()
  await wrapper.get('input[name="fields"]').setValue('_id,name')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(ExportToolFile).toHaveBeenCalledWith('local', expect.objectContaining({
    database: 'sample', collection: 'items', fields: '_id,name', format: 'csv',
  }))
})

it('keeps a literal collection and requires explicit database scope for a backup', async () => {
  const wrapper = mount(DatabaseToolsDialog, { props: { target: { ...target, collection: 'items ' }, connectionName: 'Local', tool: 'mongodump' } })
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(ExportToolFile).toHaveBeenLastCalledWith('local', expect.objectContaining({ collection: 'items ' }))
  await wrapper.get('input[name="collection"]').setValue('')
  await wrapper.get('form').trigger('submit')
  expect(ExportToolFile).toHaveBeenLastCalledWith('local', expect.objectContaining({ collection: 'items ' }))
  await wrapper.get('select').setValue('database')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(ExportToolFile).toHaveBeenLastCalledWith('local', expect.objectContaining({ collection: '' }))
  wrapper.unmount()
})
