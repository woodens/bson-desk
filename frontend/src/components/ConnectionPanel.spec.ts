import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import ConnectionPanel from './ConnectionPanel.vue'
import type { ConnectionStatus, ConnectionView } from '../lib/types'

function connection(status: ConnectionStatus): ConnectionView {
  return { id: 'local', name: 'Local MongoDB', uri: 'mongodb://127.0.0.1:27017', hasPassword: false, createdAt: '', updatedAt: '', status }
}

describe('ConnectionPanel', () => {
  it('connects on double-click when idle', async () => {
    const wrapper = mount(ConnectionPanel, { props: { connections: [connection('idle')], activeConnectionId: null } })
    await wrapper.get('.connection-select').trigger('dblclick')
    expect(wrapper.emitted('connect')?.[0]).toEqual(['local'])
  })

  it('leaves an already connected or in-flight connection alone', async () => {
    for (const status of ['connected', 'connecting'] as const) {
      const wrapper = mount(ConnectionPanel, { props: { connections: [connection(status)], activeConnectionId: 'local' } })
      await wrapper.get('.connection-select').trigger('dblclick')
      expect(wrapper.emitted('connect')).toBeUndefined()
    }
  })
})
