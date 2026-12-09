import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import DocumentGrid from './DocumentGrid.vue'

describe('DocumentGrid', () => {
  it('navigates bounded pages and selects by backend identity', async () => {
    const documents = Array.from({ length: 25 }, (_, index) => ({ identity: `{"_id":${index}}`, document: `{"name":"Item ${index}"}` }))
    const wrapper = mount(DocumentGrid, { props: { documents, columns: ['name'], columnWidths: {}, sort: '{}', total: 73, skip: 25, limit: 25, selectedIdentity: null, loading: false } })
    expect(wrapper.text()).toContain('2 / 3')
    await wrapper.get('[data-action="previous"]').trigger('click')
    await wrapper.get('[data-action="next"]').trigger('click')
    expect(wrapper.emitted('page')).toEqual([[0], [50]])
    await wrapper.get('tbody tr').trigger('click')
    expect(wrapper.emitted('select')?.[0]).toEqual([documents[0].identity])
  })

  it('cycles sort direction from the column header and opens a cell menu', async () => {
    const documents = [{ identity: '{"_id":1}', document: '{"_id":1,"name":"Item"}' }]
    const wrapper = mount(DocumentGrid, { props: { documents, columns: ['_id', 'name'], columnWidths: { name: 240 }, sort: '{"name":1}', total: 1, skip: 0, limit: 25, selectedIdentity: null, loading: false } })
    expect(wrapper.findAll('col')[2].attributes('style')).toContain('240px')
    expect(wrapper.findAll('th')[2].attributes('aria-sort')).toBe('ascending')
    await wrapper.findAll('.column-sort')[1].trigger('click')
    expect(wrapper.emitted('sort')?.[0]).toEqual(['name'])
    await wrapper.findAll('tbody td')[2].trigger('contextmenu', { clientX: 12, clientY: 34 })
    expect(wrapper.emitted('select')?.[0]).toEqual([documents[0].identity])
    expect(wrapper.emitted('menu')?.[0][0]).toMatchObject({ column: 'name', value: 'Item', x: 12, y: 34 })
  })

  it('edits a scalar cell inline and keeps the original type', async () => {
    const documents = [{ identity: '{"_id":1}', document: '{"_id":1,"name":"Item","score":98}' }]
    const wrapper = mount(DocumentGrid, { props: { documents, columns: ['_id', 'name', 'score'], columnWidths: {}, sort: '{}', total: 1, skip: 0, limit: 25, selectedIdentity: null, loading: false } })
    const scoreCell = wrapper.findAll('tbody td')[3]
    await scoreCell.trigger('dblclick')
    const input = scoreCell.get('input')
    await input.setValue('42')
    await input.trigger('keydown', { key: 'Enter' })
    expect(wrapper.emitted('commitCell')?.[0][0]).toEqual({ identity: documents[0].identity, column: 'score', value: 42 })
    expect(wrapper.emitted('open')).toBeUndefined()
  })

  it('refuses a non-numeric edit on Enter but abandons it on blur', async () => {
    const documents = [{ identity: '{"_id":1}', document: '{"_id":1,"score":98}' }]
    const wrapper = mount(DocumentGrid, { props: { documents, columns: ['_id', 'score'], columnWidths: {}, sort: '{}', total: 1, skip: 0, limit: 25, selectedIdentity: null, loading: false } })
    const cell = wrapper.findAll('tbody td')[2]
    await cell.trigger('dblclick')
    await cell.get('input').setValue('not a number')
    await cell.get('input').trigger('keydown', { key: 'Enter' })
    expect.soft(wrapper.emitted('commitCell')).toBeUndefined()
    expect.soft(cell.get('input').classes()).toContain('invalid')
    await cell.get('input').trigger('blur')
    expect.soft(wrapper.find('.cell-input').exists()).toBe(false)
    expect.soft(wrapper.emitted('commitCell')).toBeUndefined()
  })

  it('falls back to the full editor for _id and for nested values', async () => {
    const documents = [{ identity: '{"_id":1}', document: '{"_id":1,"profile":{"team":"Data"}}' }]
    const wrapper = mount(DocumentGrid, { props: { documents, columns: ['_id', 'profile'], columnWidths: {}, sort: '{}', total: 1, skip: 0, limit: 25, selectedIdentity: null, loading: false } })
    await wrapper.findAll('tbody td')[1].trigger('dblclick')
    await wrapper.findAll('tbody td')[2].trigger('dblclick')
    expect.soft(wrapper.emitted('open')).toHaveLength(2)
    expect.soft(wrapper.find('.cell-input').exists()).toBe(false)
  })
})
