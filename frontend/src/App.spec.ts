import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';
import App from './App.vue';

describe('App', () => {
  it('renders the explorer and document workspace without deferred controls', () => {
    const wrapper = mount(App);

    expect.soft(wrapper.find('[data-testid="explorer"]').exists()).toBe(true);
    expect.soft(wrapper.find('[data-testid="document-workspace"]').exists()).toBe(true);
    expect.soft(wrapper.text()).not.toContain('Import');
    expect.soft(wrapper.text()).not.toContain('Export');
  });
});
