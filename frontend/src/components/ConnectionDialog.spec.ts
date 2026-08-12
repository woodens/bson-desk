import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import ConnectionDialog from './ConnectionDialog.vue'

describe('ConnectionDialog', () => {
  it('renders bounded credentials and keeps the dialog open on errors', () => {
    const wrapper = mount(ConnectionDialog, { props: { open: true, profile: null, busy: false, testing: false, testSucceeded: false, error: 'Authentication failed' } })
    expect(wrapper.get('input[name="uri"]')).toBeTruthy()
    expect(wrapper.get('input[name="username"]')).toBeTruthy()
    expect(wrapper.get('input[name="password"][type="password"]')).toBeTruthy()
    expect(wrapper.get('input[name="authenticationDatabase"]')).toBeTruthy()
    expect(wrapper.get('[role="dialog"]').isVisible()).toBe(true)
    expect(wrapper.get('[role="alert"]').text()).toContain('Authentication failed')
  })
})
