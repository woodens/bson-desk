import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import QueryHistory from './QueryHistory.vue'
import type { QueryHistoryEntry } from '../lib/types'

describe('QueryHistory', () => {
  it('restores without querying until rerun is explicit', async () => {
    const entry: QueryHistoryEntry = { id: 'history-1', connectionId: 'c', database: 'db', collection: 'items', filter: '{"active":true}', sort: '{}', projection: '{}', skip: 0, limit: 25, executedAt: '2026-08-12T00:00:00Z', durationMilliseconds: 8, resultCount: 25, total: 73 }
    const wrapper = mount(QueryHistory, { props: { entries: [entry], selectedId: null, loading: false, error: '' } })
    await wrapper.get('[data-entry-id="history-1"]').trigger('click')
    expect(wrapper.emitted('restore')).toEqual([[entry]])
    expect(wrapper.emitted('rerun')).toBeUndefined()
    await wrapper.get('[data-action="rerun"]').trigger('click')
    expect(wrapper.emitted('rerun')).toEqual([[entry]])
  })
})
