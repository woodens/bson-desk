import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import DocumentGrid from './DocumentGrid.vue'

describe('DocumentGrid', () => {
  it('navigates bounded pages and selects by backend identity', async () => {
    const documents = Array.from({ length: 25 }, (_, index) => ({ identity: `{"_id":${index}}`, document: `{"name":"Item ${index}"}` }))
    const wrapper = mount(DocumentGrid, { props: { documents, total: 73, skip: 25, limit: 25, selectedIdentity: null, loading: false } })
    expect(wrapper.text()).toContain('2 / 3')
    await wrapper.get('[data-action="previous"]').trigger('click')
    await wrapper.get('[data-action="next"]').trigger('click')
    expect(wrapper.emitted('page')).toEqual([[0], [50]])
    await wrapper.get('tbody tr').trigger('click')
    expect(wrapper.emitted('select')?.[0]).toEqual([documents[0].identity])
  })
})
