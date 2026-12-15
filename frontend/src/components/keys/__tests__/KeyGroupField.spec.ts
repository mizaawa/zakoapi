import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'

import type { Group } from '@/types'
import KeyGroupField from '../KeyGroupField.vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key })
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ cachedPublicSettings: { server_utc_offset: '+08:00' } })
}))

const group = (overrides: Partial<Group> = {}) => ({
  id: 1,
  name: 'Codex Pro',
  platform: 'openai',
  rate_multiplier: 1.5,
  subscription_type: 'standard',
  peak_rate_enabled: false,
  peak_start: '',
  peak_end: '',
  peak_rate_multiplier: 1,
  ...overrides
}) as Group

describe('KeyGroupField', () => {
  it('asks for a group until one is chosen', () => {
    const wrapper = mount(KeyGroupField, { props: { open: false } })

    expect(wrapper.text()).toContain('keys.selectGroup')
    expect(wrapper.find('[data-test="key-group-field-glyph"]').exists()).toBe(false)
    expect(wrapper.attributes('aria-haspopup')).toBe('dialog')
    expect(wrapper.attributes('aria-expanded')).toBe('false')
  })

  it('shows the platform glyph, name and a rate pill for the chosen group', () => {
    const wrapper = mount(KeyGroupField, { props: { open: true, group: group() } })

    expect(wrapper.get('.kgf-name').text()).toBe('Codex Pro')
    expect(wrapper.get('[data-test="key-group-field-glyph"]').attributes('style')).toContain('--kgf-accent')
    expect(wrapper.get('[data-test="key-group-field-rate"]').text()).toBe('1.5xadmin.groups.rateLabel')
    expect(wrapper.attributes('aria-expanded')).toBe('true')
  })

  it('strikes the list rate beside a personal rate and flags peak, subscription and blocked groups', () => {
    const wrapper = mount(KeyGroupField, {
      props: {
        open: false,
        blocked: true,
        userRate: 0.8,
        group: group({
          subscription_type: 'subscription',
          peak_rate_enabled: true,
          peak_start: '14:00',
          peak_end: '18:00',
          peak_rate_multiplier: 2
        })
      }
    })

    const rate = wrapper.get('[data-test="key-group-field-rate"]')
    expect(rate.get('.kgf-rate-old').text()).toBe('1.5x')
    expect(rate.text()).toContain('0.8x')
    expect(wrapper.get('.kgf-peak').text()).toBe('14:00-18:00 ×2 (UTC+08:00)')
    expect(wrapper.get('.kgf-tag').text()).toBe('groups.subscription')
    expect(wrapper.get('.kgf-blocked').text()).toBe('common.groupBlocked')
  })
})
