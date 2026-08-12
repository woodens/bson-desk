import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import DocumentInspector from './DocumentInspector.vue'

describe('DocumentInspector', () => {
  it('switches between a BSON-aware tree and raw Extended JSON', async () => {
    const document = { identity: '{"_id":"a"}', document: '{"_id":"a","when":{"$date":"2026-08-12T00:00:00Z"}}' }
    const wrapper = mount(DocumentInspector, { props: { document, mode: 'tree', loading: false, error: '', open: true } })
    expect(wrapper.get('[data-testid="document-tree"]').text()).toContain('when')
    expect(wrapper.get('[data-testid="document-tree"]').text()).toContain('date')
    await wrapper.setProps({ mode: 'json' })
    expect(wrapper.get('pre').text()).toContain('$date')
  })
})
