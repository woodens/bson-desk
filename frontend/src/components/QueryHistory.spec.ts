import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import QueryHistory from './QueryHistory.vue'
import type { QueryHistoryEntry } from '../lib/types'

const entry: QueryHistoryEntry = { id: 'history-1', connectionId: 'c', database: 'db', collection: 'items', filter: '{"active":true}', sort: '{}', projection: '{}', skip: 0, limit: 25, executedAt: '2026-08-12T00:00:00Z', durationMilliseconds: 8, resultCount: 25, total: 73 }

function panel() {
  return mount(QueryHistory, { props: { entries: [entry], selectedId: null, loading: false, error: '' } })
}

describe('QueryHistory', () => {
  it('treats a row click as selection only, so the list survives for a double-click', async () => {
    const wrapper = panel()
    await wrapper.get('[data-entry-id="history-1"]').trigger('click')
    expect.soft(wrapper.emitted('select')).toEqual([['history-1']])
    expect.soft(wrapper.emitted('restore')).toBeUndefined()
    expect.soft(wrapper.emitted('rerun')).toBeUndefined()
  })

  it('reruns on double-click and on the explicit button', async () => {
    const wrapper = panel()
    await wrapper.get('[data-entry-id="history-1"]').trigger('dblclick')
    expect(wrapper.emitted('rerun')).toEqual([[entry]])
    await wrapper.get('[data-action="rerun"]').trigger('click')
    expect(wrapper.emitted('rerun')).toHaveLength(2)
  })

  it('restores without running from the restore button', async () => {
    const wrapper = panel()
    await wrapper.get('[title="Restore query"]').trigger('click')
    expect.soft(wrapper.emitted('restore')).toEqual([[entry]])
    expect.soft(wrapper.emitted('rerun')).toBeUndefined()
  })
})
