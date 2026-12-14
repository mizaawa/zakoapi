import { describe, expect, it, vi } from 'vitest'
import { createPinia } from 'pinia'
import { mount } from '@vue/test-utils'
import ModelPlazaContent from '../ModelPlazaContent.vue'
import PlazaFilterBar from '../PlazaFilterBar.vue'
import PlazaGroupSection from '../PlazaGroupSection.vue'
import type { ModelPlazaGroup } from '@/api/modelPlaza'

const copy = vi.hoisted(() => vi.fn())
vi.mock('@/composables/useClipboard', () => ({ writeClipboardText: copy }))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key
    })
  }
})

function group(overrides: Partial<ModelPlazaGroup> = {}): ModelPlazaGroup {
  return {
    id: 42,
    name: 'Custom group',
    description: '',
    platform: 'composite',
    subscription_type: 'standard',
    rate_multiplier: 0.5,
    peak_rate_enabled: false,
    peak_start: '',
    peak_end: '',
    peak_rate_multiplier: 1,
    is_exclusive: false,
    image_rate_independent: false,
    image_rate_multiplier: 1,
    video_rate_independent: false,
    video_rate_multiplier: 1,
    models: [{
      name: 'vendor-chat-model',
      platform: 'custom',
      pricing: {
        billing_mode: 'token',
        input_price: 2e-6,
        output_price: 8e-6,
        cache_write_price: null,
        cache_read_price: null,
        image_input_price: null,
        image_output_price: null,
        per_request_price: null,
        intervals: []
      },
      official_pricing: null
    }],
    ...overrides
  }
}

function mountContent(groups: ModelPlazaGroup[], description = '') {
  return mount(ModelPlazaContent, {
    props: { response: { description, groups }, loading: false },
    global: {
      plugins: [createPinia()],
      stubs: {
        GroupBadge: { template: '<span>{{ name }}</span>', props: ['name'] },
        teleport: true,
        PlatformIcon: true,
        Icon: true
      }
    }
  })
}

describe('ModelPlazaContent', () => {
  it.each(['composite', 'custom'])('renders Custom prices for the %s group platform', async (platform) => {
    const wrapper = mountContent([group({ platform })])

    await wrapper.get('[data-testid="group-toggle"]').trigger('click')

    const cells = wrapper.findAll('tbody tr td')
    expect(cells[0].text()).toContain('vendor-chat-model')
    expect(cells[1].text()).toBe('$1.00')
    expect(cells[2].text()).toBe('$4.00')
    expect(cells[4].text()).toBe('-')
    expect(cells.at(-1)!.text()).toBe('0.5x')
  })

  it('keeps the Custom group available when selecting its platform', async () => {
    const custom = group()
    const ordinary = group({
      id: 43,
      name: 'OpenAI group',
      platform: 'openai',
      models: [{ ...custom.models[0], name: 'gpt-test', platform: 'openai' }]
    })
    const wrapper = mountContent([custom, ordinary])
    const filters = wrapper.getComponent(PlazaFilterBar)

    expect(filters.props('platforms')).toEqual(['composite', 'openai'])
    const customPlatform = filters.findAll('button').find((button) => button.text() === 'Custom')!
    expect(customPlatform.attributes('disabled')).toBeUndefined()
    await customPlatform.trigger('click')

    const sections = wrapper.findAllComponents(PlazaGroupSection)
    expect(sections).toHaveLength(1)
    expect(sections[0].props('group')).toEqual(custom)
  })

  it('lists groups in the admin sort order instead of by rate', () => {
    const wrapper = mountContent([
      group({ id: 1, name: 'Cheap', rate_multiplier: 0.2, sort_order: 30 }),
      group({ id: 2, name: 'Pinned', rate_multiplier: 3, sort_order: 10 }),
      group({ id: 3, name: 'Middle', rate_multiplier: 1, sort_order: 20 }),
      group({ id: 4, name: 'Middle twin', rate_multiplier: 0.5, sort_order: 20 })
    ])

    const names = wrapper.findAllComponents(PlazaGroupSection).map((section) => section.props('group').name)
    expect(names).toEqual(['Pinned', 'Middle', 'Middle twin', 'Cheap'])
    const groupChips = wrapper.getComponent(PlazaFilterBar).props('groups').map((item: { name: string }) => item.name)
    expect(groupChips).toEqual(['Pinned', 'Middle', 'Middle twin', 'Cheap'])
  })

  it('retains Custom pricing when searching for its model', async () => {
    const custom = group()
    const wrapper = mountContent([
      custom,
      group({
        id: 43,
        name: 'OpenAI group',
        platform: 'openai',
        models: [{ ...custom.models[0], name: 'gpt-test', platform: 'openai' }]
      })
    ])

    await wrapper.get('input[type="text"]').setValue('vendor-chat')
    await wrapper.get('[data-testid="group-toggle"]').trigger('click')

    expect(wrapper.findAllComponents(PlazaGroupSection)).toHaveLength(1)
    expect(wrapper.findAll('tbody tr')).toHaveLength(1)
    expect(wrapper.text()).toContain('vendor-chat-model')
    expect(wrapper.text()).toContain('$1.00')
    expect(wrapper.text()).toContain('$4.00')
  })

  it('filters by effective rate, expands matched groups, copies IDs and resets', async () => {
    const wrapper = mountContent([
      group({ id: 1, platform: 'openai', user_rate_multiplier: 0.35 }),
      group({ id: 2, platform: 'anthropic', rate_multiplier: 2 })
    ])
    expect(wrapper.find('select').exists()).toBe(false)
    await wrapper.get('.rate-picker .select-trigger').trigger('click')
    const rates = wrapper.findAll('.plaza-menu-rates [role=option]')
    expect(rates[1].text()).toContain('0.35×')
    await rates[1].trigger('click')
    expect(wrapper.get('.rate-picker .select-trigger').text()).toContain('0.35×')
    expect(wrapper.findAllComponents(PlazaGroupSection)).toHaveLength(1)
    await wrapper.get('[data-testid="toggle-all"]').trigger('click')
    await wrapper.get('.pz-model button').trigger('click')
    expect(copy).toHaveBeenCalledWith('vendor-chat-model')
    await wrapper.get('.reset').trigger('click')
    expect(wrapper.findAllComponents(PlazaGroupSection)).toHaveLength(2)
    await wrapper.get('[data-testid="toggle-all"]').trigger('click')
    expect(wrapper.findAll('table')).toHaveLength(2)
    await wrapper.get('[data-testid="toggle-all"]').trigger('click')
    expect(wrapper.find('table').exists()).toBe(false)
    await wrapper.get('.group-picker .select-trigger').trigger('click')
    await wrapper.findAll('.plaza-menu-groups [role=option]')[2].trigger('click')
    expect(wrapper.getComponent(PlazaGroupSection).props('group').id).toBe(2)
    await wrapper.get('input').setValue('no match')
    expect(wrapper.text()).toContain('modelPlaza.noSearchResult')
    await wrapper.get('input').trigger('keydown.esc')
    expect(wrapper.findAllComponents(PlazaGroupSection)).toHaveLength(1)
  })

  it('searches custom menu items and disables conflicting rates and groups', async () => {
    const wrapper = mountContent(Array.from({ length: 6 }, (_, n) => group({
      id: n + 1, name: `Group ${n + 1}`, platform: n === 0 ? 'openai' : 'gemini', rate_multiplier: n === 0 ? 0.5 : 1
    })))
    await wrapper.get('[data-filter=openai]').trigger('click')
    const groupTrigger = wrapper.get('.group-picker .select-trigger')
    await groupTrigger.trigger('click')
    const menu = wrapper.get('.plaza-menu-groups')
    expect(menu.findAll('[aria-disabled=true]')).toHaveLength(5)
    await menu.get('input').setValue('gemini')
    expect(menu.findAll('[role=option]')).toHaveLength(5)
    await menu.get('[role=option]').trigger('click')
    expect(groupTrigger.attributes('aria-expanded')).toBe('true')
    await menu.get('input').setValue('Group 1')
    expect(menu.get('.factor').text()).toBe('0.5×')
    await menu.get('[role=option]').trigger('click')
    expect(groupTrigger.text()).toContain('Group 1')
    expect(wrapper.get('[data-filter=gemini]').attributes('disabled')).toBeDefined()
    await wrapper.get('.rate-picker .select-trigger').trigger('click')
    expect(wrapper.findAll('.plaza-menu-rates [aria-disabled=true]')).toHaveLength(1)
    await wrapper.get('.plaza-menu-rates').trigger('keydown', { key: 'Escape' })
    expect(wrapper.find('[role=listbox]').exists()).toBe(false)
    await wrapper.get('.reset').trigger('click')
    expect(wrapper.findAllComponents(PlazaGroupSection)).toHaveLength(6)
  })

  it('distinguishes composite from custom when both are configured', () => {
    const wrapper = mountContent([group(), group({ id: 43, platform: 'custom' })])
    expect(wrapper.get('[data-filter=custom]').text()).toBe('Custom')
    expect(wrapper.get('[data-filter=composite]').text()).toBe('modelPlaza.filters.combined')
  })

  it('shows the admin notice as a card with a megaphone badge and sanitised markdown', () => {
    const wrapper = mountContent([group()], '## Heads up\n\nRead the [docs](https://example.com) and use `gpt-x`.<script>alert(1)</script><img src=x onerror="alert(1)">')
    const notice = wrapper.get('[data-testid="plaza-notice"]')
    expect(notice.attributes('role')).toBe('note')
    expect(notice.get('.plaza-notice-icon').attributes('aria-hidden')).toBe('true')
    expect(notice.get('.plaza-notice-icon icon-stub').attributes('name')).toBe('megaphone')
    const body = notice.get('.plaza-description')
    expect(body.get('h2').text()).toBe('Heads up')
    expect(body.get('a').attributes('href')).toBe('https://example.com')
    expect(body.get('code').text()).toBe('gpt-x')
    expect(body.find('script').exists()).toBe(false)
    expect(body.get('img').attributes('onerror')).toBeUndefined()

    expect(mountContent([group()], '   ').find('[data-testid="plaza-notice"]').exists()).toBe(false)
  })

  it('shows a retry action on error and omits the rate filter for media groups', async () => {
    const wrapper = mountContent([group({ image_workbench_enabled: true })])
    expect(wrapper.findAll('.select-trigger')).toHaveLength(1)
    expect(wrapper.find('.rate-picker').exists()).toBe(false)
    await wrapper.setProps({ error: true })
    await wrapper.get('[role="alert"] button').trigger('click')
    expect(wrapper.emitted('retry')).toHaveLength(1)
  })
})
