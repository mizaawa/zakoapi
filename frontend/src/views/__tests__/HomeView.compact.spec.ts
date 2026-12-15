import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'

import HomeView from '../HomeView.vue'

const { appStore, authStore, copy, getModelPlaza } = vi.hoisted(() => ({
  copy: vi.fn(),
  getModelPlaza: vi.fn(),
  appStore: {
    cachedPublicSettings: {} as Record<string, unknown>,
    siteName: 'Fallback site',
    siteLogo: '',
    docUrl: '',
    publicSettingsLoaded: true,
    fetchPublicSettings: vi.fn(),
  },
  authStore: {
    isAuthenticated: false,
    isAdmin: false,
    user: null as { email?: string; avatar_url?: string | null } | null,
    checkAuth: vi.fn(),
  },
}))

vi.mock('@/composables/useClipboard', () => ({ writeClipboardText: copy }))
vi.mock('@/api/modelPlaza', () => ({ getModelPlaza }))

vi.mock('@/stores', () => ({
  useAppStore: () => appStore,
  useAuthStore: () => authStore,
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

function mountHome(settings: Record<string, unknown> = {}) {
  appStore.cachedPublicSettings = {
    site_name: 'Test site',
    site_subtitle: 'Test subtitle',
    ...settings,
  }

  return mount(HomeView, {
    global: {
      stubs: {
        RouterLink: RouterLinkStub,
        LocaleSwitcher: { template: '<div data-testid="locale-switcher" />' },
        Icon: { template: '<span data-testid="icon" />' },
      },
    },
  })
}

function compactDestination(wrapper: ReturnType<typeof mountHome>) {
  return wrapper.get('[data-testid="compact-home"]').findComponent(RouterLinkStub).props('to')
}

describe('HomeView compact mode', () => {
  beforeEach(() => {
    authStore.isAuthenticated = false
    authStore.isAdmin = false
    authStore.user = null
    authStore.checkAuth.mockClear()
    appStore.fetchPublicSettings.mockClear()
    localStorage.clear()
    vi.spyOn(window, 'matchMedia').mockReturnValue({ matches: false } as MediaQueryList)
  })

  it('renders custom HTML ahead of compact mode', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      home_content: '<section id="custom-home">Custom home</section>',
    })

    expect(wrapper.get('#custom-home').text()).toBe('Custom home')
    expect(wrapper.find('[data-testid="compact-home"]').exists()).toBe(false)
  })

  it('renders custom URL content ahead of compact mode', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      home_content: ' https://example.com/home ',
    })

    expect(wrapper.get('iframe').attributes('src')).toBe('https://example.com/home')
    expect(wrapper.find('[data-testid="compact-home"]').exists()).toBe(false)
  })

  it('treats whitespace-only custom content as empty and selects compact mode', () => {
    const wrapper = mountHome({ compact_home_enabled: true, home_content: ' \n\t ' })

    expect(wrapper.get('[data-testid="compact-home"]').text()).toContain('Test site')
  })

  it.each([undefined, false])('selects the default home when compact mode is %s', (enabled) => {
    const settings = enabled === undefined ? {} : { compact_home_enabled: enabled }
    const wrapper = mountHome(settings)

    expect(wrapper.find('[data-testid="compact-home"]').exists()).toBe(false)
    expect(wrapper.find('.terminal-container').exists()).toBe(true)
  })

  it('compares the platform with official subscriptions row by row', () => {
    const wrapper = mountHome()

    const table = wrapper.get('[data-testid="home-comparison"] table')
    expect(table.findAll('thead th').map(th => th.text())).toEqual([
      'home.comparison.headers.feature',
      'home.comparison.headers.official',
      'home.comparison.headers.us',
    ])
    const rows = table.findAll('tbody tr')
    expect(rows.map(row => row.get('th').text())).toEqual([
      'home.comparison.items.pricing.feature',
      'home.comparison.items.models.feature',
      'home.comparison.items.management.feature',
      'home.comparison.items.stability.feature',
      'home.comparison.items.control.feature',
    ])
    expect(rows[0].findAll('td').map(td => td.text())).toEqual([
      'home.comparison.items.pricing.official',
      'home.comparison.items.pricing.us',
    ])
  })

  it('links the public home only to the upstream GitHub repository', () => {
    const wrapper = mountHome()

    expect(wrapper.get('[data-testid="home-upstream-github"]').attributes('href'))
      .toBe('https://github.com/Wei-Shaw/sub2api')
    expect(wrapper.get('[data-testid="home-upstream-github-footer"]').attributes('href'))
      .toBe('https://github.com/Wei-Shaw/sub2api')
    expect(wrapper.html()).not.toContain('github.com/mizaawa/zayuapi')
  })

  it('switches protocols and languages and copies the configured endpoint or displayed code', async () => {
    copy.mockResolvedValue(true)
    const view = mountHome({ api_base_url: 'https://gateway.example/api/v1/' })
    expect(view.get('pre').text()).toContain('https://gateway.example/api/v1/responses')
    const protocols = view.findAll('.protocols button')
    await protocols[1].trigger('click')
    expect(view.get('pre').text()).toContain('anthropic-version')
    await view.get('.base').trigger('click')
    expect(copy).toHaveBeenCalledWith('https://gateway.example/api/v1')
    await flushPromises()
    expect(view.get('.base [role="status"]').text()).toBe('common.copied')
    await protocols[2].trigger('click')
    await view.findAll('.code-header button')[1].trigger('click')
    expect(view.get('pre').text()).toContain('requests.post')
    expect(view.get('pre').text()).toContain('/v1beta/models/')
    await view.findAll('.code-header button')[2].trigger('click')
    expect(view.get('pre').text()).toContain('process.env.API_KEY')
    await view.get('[aria-label="home.start.copyCode"]').trigger('click')
    expect(copy).toHaveBeenLastCalledWith(view.get('pre').text())
    expect(view.find('.ecosystem button').exists()).toBe(false)
    expect(view.findAllComponents(RouterLinkStub).some(l => l.props('to') === '/model-plaza')).toBe(false)
  })

  it('scrolls every model brand in two identical lists so the loop has no seam', () => {
    const view = mountHome()
    const lists = view.findAll('.ecosystem .track ul')
    expect(lists).toHaveLength(2)
    const names = (list: (typeof lists)[number]) => list.findAll('li').map(item => item.text())
    expect(names(lists[0])).toEqual(['OpenAI', 'Claude', 'Gemini', 'Grok', 'DeepSeek', 'Kimi', 'MiniMax', 'Muse', 'GLM'])
    expect(names(lists[1])).toEqual(names(lists[0]))
    expect(lists[0].attributes('aria-hidden')).toBe('false')
    expect(lists[1].attributes('aria-hidden')).toBe('true')
    expect(lists[0].findAll('li svg path').length).toBeGreaterThanOrEqual(9)
    expect(view.find('.ecosystem button').exists()).toBe(false)
  })

  it('scrolls two agent rows that alternate direction with the model strip', () => {
    const view = mountHome()
    const section = view.get('[data-testid="home-agents"]')
    expect(section.get('h2').text()).toBe('home.agents.title')
    const rows = ['primary', 'secondary'].map(key => section.get(`[data-testid="agent-row-${key}"]`))
    expect(section.findAll('[data-testid^="agent-row-"]')).toHaveLength(2)
    expect(rows.map(row => row.classes().find(c => c.startsWith('is-')))).toEqual(['is-primary', 'is-secondary'])
    expect(rows.map(row => row.get('.lane-track').classes().includes('reverse'))).toEqual([false, true])
    const durations = rows.map(row => row.get('.lane-track').attributes('style'))
    expect(new Set(durations).size).toBe(2)
    for (const row of rows) {
      const lists = row.findAll('ul')
      expect(lists).toHaveLength(2)
      expect(lists[1].text()).toBe(lists[0].text())
      expect(row.attributes('aria-hidden')).toBe('true')
    }
    expect(rows[0].text()).toContain('Claude Code')
    expect(section.get('.sr-only').text()).toContain('Cherry Studio')
  })

  it('types the site name one character at a time while keeping it readable as a whole', () => {
    const view = mountHome({ site_name: 'Zako API 杂鱼' })
    const title = view.get('[data-testid="hero-title"]')
    expect(title.get('.sr-only').text()).toBe('Zako API 杂鱼')
    expect(title.get('.title-ink').attributes('aria-hidden')).toBe('true')
    const glyphs = title.findAll('.title-char').map(glyph => glyph.text())
    expect(glyphs).toEqual(['Z', 'a', 'k', 'o', 'A', 'P', 'I', '杂', '鱼'])
    expect(title.findAll('.title-word').map(word => word.text())).toEqual(['Zako', 'API', '杂', '鱼'])
    const slots = title.findAll('.title-slot')
    expect(slots.map(slot => slot.attributes('style'))).toEqual(glyphs.map((_, index) => `--i: ${index};`))
    expect(slots.filter(slot => slot.classes('is-last')).map(slot => slot.text())).toEqual(['鱼'])
    const timing = view.get('.hero-inner').attributes('style')
    expect(timing).toContain('--step: 95ms')
    expect(timing).toContain('--type-total: 855ms')
  })

  it('speeds up typing for long site names to keep the same total duration', () => {
    const view = mountHome({ site_name: 'A'.repeat(40) })
    expect(view.get('.hero-inner').attributes('style')).toContain('--step: 33ms')
  })

  it('keeps a login-only plaza reachable without requesting prices as a guest', async () => {
    getModelPlaza.mockClear()
    const view = mountHome({ model_plaza_enabled: true, model_plaza_require_auth: true })
    await flushPromises()
    expect(getModelPlaza).not.toHaveBeenCalled()
    expect(view.findAllComponents(RouterLinkStub).some(l => l.props('to') === '/model-plaza')).toBe(true)
  })

  it('previews only flat rates with the personal multiplier and correct currency', async () => {
    const pricing = { billing_mode: 'token', input_price: 2e-6, output_price: 8e-6, intervals: [] }
    getModelPlaza.mockResolvedValueOnce({ groups: [{
      name: 'Group A', rate_multiplier: 2, user_rate_multiplier: 0.5,
      models: [
        { name: 'Model A', pricing, pricing_currency: { discounted_cny: true } },
        { name: 'Tiered', pricing: { ...pricing, intervals: [{}] } },
        { name: 'No price', pricing: null }
      ]
    }] })
    const view = mountHome({ model_plaza_enabled: true })
    await flushPromises()
    expect(view.get('[aria-labelledby="preview-title"]').text()).toContain('¥1.00')
    expect(view.text()).toContain('¥4.00')
    expect(view.text()).not.toContain('Tiered')
    expect(view.text()).not.toContain('No price')
    expect(view.findAllComponents(RouterLinkStub).some(l => l.props('to') === '/model-plaza')).toBe(true)
  })

  it('links unauthenticated visitors to login', () => {
    expect(compactDestination(mountHome({ compact_home_enabled: true }))).toBe('/login')
  })

  it('links authenticated users to their dashboard', () => {
    authStore.isAuthenticated = true

    expect(compactDestination(mountHome({ compact_home_enabled: true }))).toBe('/dashboard')
  })

  it('links administrators to the admin dashboard', () => {
    authStore.isAuthenticated = true
    authStore.isAdmin = true

    const wrapper = mountHome({ compact_home_enabled: true })
    expect(compactDestination(wrapper)).toBe('/admin/dashboard')
    expect(authStore.checkAuth).toHaveBeenCalledOnce()
    expect(appStore.fetchPublicSettings).not.toHaveBeenCalled()
  })
})

describe('HomeView landing header', () => {
  beforeEach(() => {
    authStore.isAuthenticated = true
    authStore.isAdmin = false
    localStorage.clear()
    vi.spyOn(window, 'matchMedia').mockReturnValue({ matches: false } as MediaQueryList)
  })

  it('shows the saved avatar next to the dashboard link', async () => {
    authStore.user = { email: 'miza@example.com', avatar_url: 'data:image/webp;base64,UklGRg==' }

    const avatar = mountHome().get('[data-testid="landing-avatar"]')
    const image = avatar.get('img')
    expect(image.attributes('src')).toBe('data:image/webp;base64,UklGRg==')

    await image.trigger('error')
    expect(avatar.find('img').exists()).toBe(false)
    expect(avatar.text()).toBe('M')
  })

  it('shows the initial when there is no avatar', () => {
    authStore.user = { email: 'miza@example.com', avatar_url: null }

    const avatar = mountHome().get('[data-testid="landing-avatar"]')
    expect(avatar.find('img').exists()).toBe(false)
    expect(avatar.text()).toBe('M')
  })

  it('lifts the sticky header with a shadow only after the page scrolls', async () => {
    const header = mountHome().get('[data-testid="public-header"]')
    expect(header.classes()).not.toContain('is-scrolled')

    Object.defineProperty(window, 'scrollY', { configurable: true, value: 120 })
    window.dispatchEvent(new Event('scroll'))
    await flushPromises()
    expect(header.classes()).toContain('is-scrolled')

    Object.defineProperty(window, 'scrollY', { configurable: true, value: 0 })
    window.dispatchEvent(new Event('scroll'))
    await flushPromises()
    expect(header.classes()).not.toContain('is-scrolled')
  })
})
