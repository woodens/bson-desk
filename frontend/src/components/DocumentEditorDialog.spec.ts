import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import DocumentEditorDialog from './DocumentEditorDialog.vue'

describe('DocumentEditorDialog', () => {
  it('shows immutable identity separately in edit mode', () => {
    const wrapper = mount(DocumentEditorDialog, { props: { open: true, mode: 'edit', identity: '{"_id":"a"}', document: '{"name":"A"}', busy: false, error: '' } })
    expect(wrapper.get('.immutable-identity').text()).toContain('{"_id":"a"}')
    expect(wrapper.get('textarea').element.value).toBe('{"name":"A"}')
  })
})
