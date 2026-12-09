import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import QueryBar from './QueryBar.vue'

describe('QueryBar', () => {
  it('returns to the first page when the page size changes', async () => {
    const wrapper = mount(QueryBar, { props: { modelValue: { filter: '{}', sort: '{}', projection: '{}', skip: 100, limit: 100 }, loading: false } })
    await wrapper.get('select').setValue('250')
    expect(wrapper.emitted('update:modelValue')?.[0]?.[0]).toMatchObject({ skip: 0, limit: 250 })
  })

  it('emits advanced query options from one surface', async () => {
    const wrapper = mount(QueryBar, { props: { modelValue: { filter: '{}', sort: '{}', projection: '{}', skip: 0, limit: 25 }, loading: false } })
    await wrapper.get('[data-action="advanced"]').trigger('click')
    await wrapper.get('textarea[name="sort"]').setValue('{"year":-1}')
    await wrapper.get('textarea[name="projection"]').setValue('{"title":1}')
    expect(wrapper.emitted('update:modelValue')?.at(-1)?.[0]).toMatchObject({ projection: '{"title":1}' })
    await wrapper.get('[data-action="run"]').trigger('click')
    expect(wrapper.emitted('run')).toHaveLength(1)
  })
})
