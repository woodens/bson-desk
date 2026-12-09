import { flushPromises, mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import { ApproveScriptStep, DumpScriptFile, PreviewScriptFile, RunScriptFile } from '../../wailsjs/go/main/App'
import { main } from '../../wailsjs/go/models'
import ScriptFileDialog from './ScriptFileDialog.vue'

const handlers = vi.hoisted(() => ({ step: (_value: unknown) => {} }))
vi.mock('../../wailsjs/go/main/App', () => ({
  ApproveScriptStep: vi.fn(), CancelFileTransfer: vi.fn(), DumpScriptFile: vi.fn(),
  PreviewScriptFile: vi.fn(), RunScriptFile: vi.fn(),
}))
vi.mock('../../wailsjs/runtime/runtime', () => ({
  EventsOn: (_event: string, onStep: (value: unknown) => void) => { handlers.step = onStep; return () => {} },
}))

const target = { connectionId: 'local', database: 'sample', collection: 'items' }
const phrase = 'RUN SCRIPT 0123456789ab'

it('keeps preview read-only and only approves steps for the confirmed script', async () => {
  vi.mocked(PreviewScriptFile).mockResolvedValue(main.ScriptFilePreview.createFrom({
    id: 'preview', plan: { source: 'db.items.drop()', steps: [{ line: 1, source: 'db.items.drop()', warnings: ['drop'] }], filename: 'test.js', phrase, digest: '0123456789ab' },
  }))
  let finish!: (value: main.ScriptFileOutcome) => void
  vi.mocked(RunScriptFile).mockReturnValue(new Promise((resolve) => { finish = resolve }))
  const wrapper = mount(ScriptFileDialog, { props: { target, mode: 'script-run', connectionName: 'Local' } })
  await wrapper.get('.transfer-choose').trigger('click')
  await flushPromises()
  expect(PreviewScriptFile).toHaveBeenCalledWith(target)
  expect(wrapper.text()).toContain('drop')
  await wrapper.get('form').trigger('submit')
  expect(RunScriptFile).not.toHaveBeenCalled()
  await wrapper.get('input.mono-input').setValue(phrase)
  await wrapper.get('form').trigger('submit')
  expect(RunScriptFile).toHaveBeenCalledExactlyOnceWith('preview', phrase, true)
  handlers.step({ id: 'previous', index: 0 })
  await wrapper.vm.$nextTick()
  expect(wrapper.find('[data-step-approval]').exists()).toBe(false)
  handlers.step({ id: 'preview', index: 0, output: '' })
  await wrapper.vm.$nextTick()
  await wrapper.get('[data-step-approval]').trigger('click')
  expect(ApproveScriptStep).toHaveBeenCalledExactlyOnceWith('preview', 0)
  finish(main.ScriptFileOutcome.createFrom({ error: '', result: { output: 'done', exitCode: 0, canceled: false, stepsCompleted: 1 } }))
  await flushPromises()
  expect(wrapper.emitted('changed')).toEqual([[{ ...target, collection: '' }]])
  expect(wrapper.text()).toContain('done')
  wrapper.unmount()
})

it('defaults to structure-only script export', async () => {
  const wrapper = mount(ScriptFileDialog, { props: { target, mode: 'script-dump', connectionName: 'Local' } })
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(DumpScriptFile).toHaveBeenCalledExactlyOnceWith(target, false)
  await wrapper.get('select').setValue('data')
  await wrapper.get('form').trigger('submit')
  expect(DumpScriptFile).toHaveBeenLastCalledWith(target, true)
  wrapper.unmount()
})
