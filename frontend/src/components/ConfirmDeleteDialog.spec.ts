import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import ConfirmDeleteDialog from './ConfirmDeleteDialog.vue'

describe('ConfirmDeleteDialog', () => {
  it('does not confirm on cancel and confirms exact identity explicitly', async () => {
    const identity = '{"_id":"a"}'
    const wrapper = mount(ConfirmDeleteDialog, { props: { open: true, database: 'db', collection: 'items', identity, busy: false, error: '' } })
    expect(wrapper.text()).toContain('db.items')
    await wrapper.get('[data-action="cancel"]').trigger('click')
    expect(wrapper.emitted('confirm')).toBeUndefined()
    await wrapper.get('[data-action="confirm"]').trigger('click')
    expect(wrapper.emitted('confirm')).toEqual([[identity]])
  })
})
