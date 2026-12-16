import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { enableAutoUnmount, flushPromises, mount, type DOMWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick } from 'vue'
import { createI18n } from 'vue-i18n'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useAdminSettingsStore } from '@/stores/adminSettings'
import AppSidebar from '../AppSidebar.vue'

const here = dirname(fileURLToPath(import.meta.url))
const componentSource = readFileSync(resolve(here, '../AppSidebar.vue'), 'utf8')
const headerSource = readFileSync(resolve(here, '../AppHeader.vue'), 'utf8')
const layoutSource = readFileSync(resolve(here, '../AppLayout.vue'), 'utf8')
const styleSource = readFileSync(resolve(here, '../../../style.css'), 'utf8')
const scopedStyle = componentSource.slice(componentSource.indexOf('<style scoped>'))

// Every admin entry the sidebar can show. Each must stay out of a regular user's DOM.
const ADMIN_PATHS = [
  '/admin/dashboard', '/admin/operations', '/admin/ops', '/admin/users', '/admin/upstream', '/admin/groups',
  '/admin/channels/pricing', '/admin/channels/monitor', '/admin/channels/degradation', '/admin/subscriptions',
  '/admin/accounts', '/admin/resource-library', '/admin/announcements', '/admin/proxies', '/admin/risk-control',
  '/admin/prompt-audit', '/admin/redeem', '/admin/promo-codes', '/admin/affiliates/invites',
  '/admin/affiliates/rebates', '/admin/affiliates/transfers', '/admin/orders/dashboard', '/admin/orders',
  '/admin/orders/plans', '/admin/usage', '/admin/audit-logs', '/admin/settings',
]

enableAutoUnmount(afterEach)

interface RenderOptions {
  path?: string
  role?: 'admin' | 'user'
  settings?: Record<string, unknown>
}

async function renderSidebar({ path = '/usage', role, settings }: RenderOptions = {}) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const auth = useAuthStore(pinia)
  const adminSettings = useAdminSettingsStore(pinia)
  // The sidebar asks for admin settings when an administrator is signed in; keep that offline.
  const fetchAdminSettings = vi.spyOn(adminSettings, 'fetch').mockResolvedValue()
  if (role) {
    auth.$patch({ user: { id: 1, role } as never })
    if (role === 'admin') {
      // Admin-only feature flags read these once the settings have loaded.
      adminSettings.$patch({ opsMonitoringEnabled: true, paymentEnabled: true, resourceLibraryEnabled: true } as never)
    }
  }
  const app = useAppStore(pinia)
  // Opt-in feature flags (channel monitor, affiliates, …) render once they are enabled.
  app.$patch({
    cachedPublicSettings: {
      channel_monitor_enabled: true, degradation_monitor_enabled: true, affiliate_enabled: true,
      risk_control_enabled: true, ...settings,
    } as never,
  })

  const router = createRouter({
    history: createMemoryHistory('/console'),
    routes: [{ path: '/:pathMatch(.*)*', component: { render: () => null } }],
  })
  await router.push(path)
  const i18n = createI18n({ legacy: false, locale: 'en', messages: {}, missingWarn: false, fallbackWarn: false })
  const wrapper = mount(AppSidebar, {
    attachTo: document.body,
    global: { plugins: [pinia, router, i18n], stubs: { VersionBadge: true } },
  })
  await flushPromises()
  return { wrapper, nav: wrapper.get('nav'), app, auth, router, fetchAdminSettings }
}

function hrefs(nav: DOMWrapper<Element>): string[] {
  return nav.findAll('a').map((link) => link.attributes('href') ?? '')
}

beforeEach(() => {
  localStorage.clear()
})

afterEach(() => {
  localStorage.clear()
  document.body.innerHTML = ''
})

describe('AppSidebar access control', () => {
  it.each([
    ['a regular user', 'user' as const],
    ['a visitor whose profile has not loaded', undefined],
  ])('renders no admin section, toggle or admin link for %s', async (_label, role) => {
    localStorage.setItem('sub2api-admin-panel-expanded', 'true')
    const { wrapper, nav, fetchAdminSettings } = await renderSidebar({ role })

    expect(wrapper.find('.admin-panel').exists()).toBe(false)
    expect(wrapper.find('.admin-panel-toggle').exists()).toBe(false)
    expect(wrapper.find('#sidebar-admin-rows').exists()).toBe(false)
    expect(nav.text()).not.toContain('nav.adminPanel')
    expect(hrefs(nav).filter((href) => href.includes('/admin'))).toEqual([])
    expect(wrapper.html()).not.toContain('/admin/')
    // The brand link goes to the user's own dashboard, not the admin one.
    expect(wrapper.get('.sidebar-brand-title').attributes('href')).toBe('/console/dashboard')
    expect(fetchAdminSettings).not.toHaveBeenCalled()

    // The regular menu, with its own dashboard, is what they get.
    expect(nav.get('.personal-panel-section').text()).toContain('nav.myAccount')
    expect(hrefs(nav)).toEqual(expect.arrayContaining(['/console/dashboard', '/console/keys', '/console/usage', '/console/profile']))
  })

  it('hides admin entries even while a regular user is on an /admin URL', async () => {
    const { wrapper, nav } = await renderSidebar({ role: 'user', path: '/admin/users' })
    expect(wrapper.find('.admin-panel').exists()).toBe(false)
    expect(hrefs(nav).some((href) => href.includes('/admin'))).toBe(false)
    expect(wrapper.find('.sidebar-link-active').exists()).toBe(false)
  })

  it('removes the admin section at once when the signed-in role drops to user', async () => {
    localStorage.setItem('sub2api-admin-panel-expanded', 'true')
    const { wrapper, nav, auth } = await renderSidebar({ role: 'admin', path: '/keys' })
    expect(wrapper.find('.admin-panel').exists()).toBe(true)

    auth.$patch({ user: { id: 1, role: 'user' } as never })
    await flushPromises()
    expect(wrapper.find('.admin-panel').exists()).toBe(false)
    expect(hrefs(nav).some((href) => href.includes('/admin'))).toBe(false)
  })

  it('shows regular users nothing at all in backend mode', async () => {
    const { wrapper } = await renderSidebar({ role: 'user', settings: { backend_mode_enabled: true } })
    expect(wrapper.find('.sidebar-link').exists()).toBe(false)
    expect(wrapper.find('.admin-panel').exists()).toBe(false)
  })

  it('gives administrators the admin section with every admin entry', async () => {
    localStorage.setItem('sub2api-admin-panel-expanded', 'true')
    const { wrapper, nav, fetchAdminSettings } = await renderSidebar({ role: 'admin', path: '/admin/dashboard' })

    expect(fetchAdminSettings).toHaveBeenCalled()
    expect(wrapper.get('.admin-panel-toggle').text()).toContain('nav.adminPanel')
    expect(wrapper.get('.admin-panel-toggle').attributes('aria-expanded')).toBe('true')
    expect(wrapper.get('.sidebar-brand-title').attributes('href')).toBe('/console/admin/dashboard')
    expect(hrefs(nav)).toEqual(expect.arrayContaining(ADMIN_PATHS.map((path) => `/console${path}`)))
    // The personal menu follows without its own dashboard.
    const personal = nav.get('.personal-panel-section')
    expect(personal.text()).toContain('nav.myAccount')
    expect(personal.find('a[href="/console/dashboard"]').exists()).toBe(false)
    expect(personal.find('a[href="/console/keys"]').exists()).toBe(true)
  })

  it('folds the admin rows away and remembers the choice', async () => {
    localStorage.setItem('sub2api-admin-panel-expanded', 'true')
    const { wrapper } = await renderSidebar({ role: 'admin', path: '/keys' })
    const toggle = wrapper.get('.admin-panel-toggle')
    const rows = wrapper.get('#sidebar-admin-rows')
    expect(rows.classes()).toContain('is-open')
    expect(rows.attributes('inert')).toBeUndefined()

    await toggle.trigger('click')
    expect(localStorage.getItem('sub2api-admin-panel-expanded')).toBe('false')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(rows.classes()).not.toContain('is-open')
    // Folded rows stay out of the tab order and the accessibility tree.
    expect(rows.attributes('inert')).toBeDefined()

    await toggle.trigger('click')
    expect(localStorage.getItem('sub2api-admin-panel-expanded')).toBe('true')
    expect(rows.classes()).toContain('is-open')
  })

  it('marks the folded admin toggle while the open page lives inside it', async () => {
    const { wrapper } = await renderSidebar({ role: 'admin', path: '/admin/users' })
    expect(wrapper.get('.admin-panel-toggle').classes()).toContain('has-active')
  })

  it('keeps admin-only flags off regular users even when public flags are on', async () => {
    const { nav } = await renderSidebar({ role: 'user', settings: { model_plaza_enabled: true } })
    expect(nav.find('a[href="/console/admin/resource-library"]').exists()).toBe(false)
    expect(nav.find('a[href="/console/admin/ops"]').exists()).toBe(false)
  })
})

describe('AppSidebar active row and groups', () => {
  it('gives exactly the current page the active class', async () => {
    const { nav, router } = await renderSidebar({ role: 'user', path: '/usage' })
    const active = nav.findAll('.sidebar-link-active')
    expect(active).toHaveLength(1)
    expect(active[0].attributes('href')).toBe('/console/usage')

    await router.push('/keys')
    await flushPromises()
    expect(nav.findAll('.sidebar-link-active').map((row) => row.attributes('href'))).toEqual(['/console/keys'])
  })

  it('treats nested paths as part of their menu entry', async () => {
    const { nav } = await renderSidebar({ role: 'user', path: '/keys/42' })
    expect(nav.get('.sidebar-link-active').attributes('href')).toBe('/console/keys')
  })

  it('opens the group that holds the current page and marks only the child active', async () => {
    localStorage.setItem('sub2api-admin-panel-expanded', 'true')
    const { wrapper } = await renderSidebar({ role: 'admin', path: '/admin/channels/monitor' })
    const group = wrapper.findAll('.sidebar-group').find((g) => g.text().includes('nav.channelManagement'))!
    expect(group.get('.sidebar-group-toggle').attributes('aria-expanded')).toBe('true')
    expect(group.get('.sidebar-group-toggle').classes()).toContain('is-current')
    expect(group.get('.sidebar-group-toggle').classes()).not.toContain('sidebar-link-active')
    expect(group.get('.sidebar-collapsible').classes()).toContain('is-open')
    expect(group.get('.sidebar-link-active').attributes('href')).toBe('/console/admin/channels/monitor')
  })

  it('expands and folds an expand-only group without navigating', async () => {
    localStorage.setItem('sub2api-admin-panel-expanded', 'true')
    const { wrapper, router } = await renderSidebar({ role: 'admin', path: '/admin/users' })
    const group = wrapper.findAll('.sidebar-group').find((g) => g.text().includes('nav.securityAudit'))!
    const toggle = group.get('.sidebar-group-toggle')
    const children = group.get('.sidebar-collapsible')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(children.attributes('inert')).toBeDefined()
    expect(toggle.attributes('aria-controls')).toBe(children.attributes('id'))

    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(children.classes()).toContain('is-open')
    expect(children.attributes('inert')).toBeUndefined()
    expect(router.currentRoute.value.path).toBe('/admin/users')
    expect(group.get('.sidebar-chevron').classes()).toContain('is-open')

    await toggle.trigger('click')
    expect(children.classes()).not.toContain('is-open')
  })

  it('closes the phone drawer shortly after a row is tapped', async () => {
    vi.useFakeTimers()
    try {
      const { wrapper, app } = await renderSidebar({ role: 'user', path: '/usage' })
      app.setMobileOpen(true)
      await nextTick()
      expect(wrapper.get('aside').classes()).toContain('sidebar-open')
      expect(document.querySelector('.mobile-sidebar-backdrop')).not.toBeNull()

      await wrapper.get('a[href="/console/keys"]').trigger('click')
      expect(app.mobileOpen).toBe(true)
      vi.advanceTimersByTime(160)
      expect(app.mobileOpen).toBe(false)
    } finally {
      vi.useRealTimers()
    }
  })

  it('closes the phone drawer from the scrim', async () => {
    const { wrapper, app } = await renderSidebar({ role: 'user' })
    app.setMobileOpen(true)
    await nextTick()
    ;(document.querySelector('.mobile-sidebar-backdrop') as HTMLElement).click()
    await nextTick()
    expect(app.mobileOpen).toBe(false)
    expect(wrapper.get('aside').classes()).not.toContain('sidebar-open')
  })

  it('restores the saved scroll position and saves it again on unmount', async () => {
    const { wrapper, app } = await renderSidebar({ role: 'user' })
    const nav = wrapper.get('nav').element as HTMLElement
    nav.scrollTop = 120
    wrapper.unmount()
    expect(app.sidebarScrollTop).toBe(120)
    expect(componentSource).toContain('sidebarNavRef.value.scrollTop = appStore.sidebarScrollTop')
  })
})

describe('AppSidebar frame and brand', () => {
  it('renders a separate brand block with the logo, site name and version', async () => {
    const { wrapper, app } = await renderSidebar({ role: 'user' })
    app.$patch({ siteName: 'Zako', publicSettingsLoaded: true, siteVersion: '1.2.3' })
    await nextTick()
    const brand = wrapper.get('[data-testid="sidebar-brand"]')
    expect(brand.classes()).toContain('sidebar-brand')
    expect(brand.get('.sidebar-logo img').attributes('src')).toBe('/logo.svg')
    expect(brand.get('.sidebar-brand-title').text()).toBe('Zako')
    expect(brand.find('version-badge-stub').exists()).toBe(true)
    // The brand is outside the scrolling list, so it never scrolls under anything.
    expect(wrapper.get('nav').find('[data-testid="sidebar-brand"]').exists()).toBe(false)
  })

  it('paints the brand as its own tinted block on the paper panel', () => {
    const block = (selector: string) => scopedStyle.match(new RegExp(`\\n${selector.replace('.', '\\.')} \\{([^}]+)\\}`))?.[1] ?? ''
    expect(block('.sidebar-brand')).toContain('background: var(--theme-fill);')
    expect(block('.sidebar-brand')).toContain('border-radius: 1.125rem;')
    expect(block('.sidebar-panel')).toContain('background: var(--sidebar-paper);')
    expect(block('.sidebar-panel')).toContain('border-radius: 1.5rem;')
    expect(scopedStyle).toContain('--sidebar-paper: var(--md-sys-color-surface);')
    expect(scopedStyle).toMatch(/\.sidebar-panel \{\s*box-shadow: var\(--theme-elevation-1\);/)
    expect(block('.sidebar-logo')).toContain('background: var(--sidebar-paper);')
  })

  it('has no collapse control or collapsed state anywhere', async () => {
    const { wrapper } = await renderSidebar({ role: 'admin', path: '/admin/dashboard' })
    expect(wrapper.find('.sidebar-footer').exists()).toBe(false)
    expect(wrapper.findAll('button').map((b) => b.attributes('aria-label') ?? b.text())).not.toContain('nav.collapse')
    expect(wrapper.text()).not.toContain('nav.collapse')
    expect(wrapper.text()).not.toContain('nav.expand')
    for (const source of [componentSource, layoutSource]) {
      expect(source).not.toMatch(/sidebarCollapsed|toggleSidebar|ChevronDouble|84px/)
    }
    expect(layoutSource).toContain('lg:ml-64')
    expect(Object.keys(useAppStore())).not.toEqual(expect.arrayContaining(['sidebarCollapsed']))
    expect('toggleSidebar' in useAppStore()).toBe(false)
  })

  it('drops the onboarding tour wiring', () => {
    for (const source of [componentSource, layoutSource]) {
      expect(source).not.toMatch(/onboarding|Onboarding|data-tour|replayTour/)
    }
    expect(componentSource).not.toContain('sidebar-channel-manage')
    expect(componentSource).not.toContain('sidebar-group-manage')
  })

  it('keeps the global sidebar rules to the positioning shell', () => {
    const block = styleSource.match(/\n {2}\.sidebar \{([^}]+)\}/)?.[1] ?? ''
    expect(block).toContain('position: fixed;')
    expect(block).toContain('z-index: 50;')
    expect(styleSource).not.toMatch(/\.sidebar-(link|nav|header|section)[\s{:,]/)
  })
})

describe('AppSidebar motion', () => {
  it('slides one ink block between active rows with the shared easing', () => {
    expect(componentSource).toContain('class="sidebar-indicator"')
    expect(scopedStyle).toMatch(/\.sidebar-indicator\.is-moving \{\s*transition:\s*transform 280ms var\(--sidebar-ease\)/)
    expect(scopedStyle).toContain('--sidebar-ease: cubic-bezier(0.22, 1, 0.36, 1);')
    expect(scopedStyle).toMatch(/\.sidebar-indicator\.is-fading \{\s*opacity: 0;/)
  })

  it('expands groups through grid rows and rotates the chevron', () => {
    expect(scopedStyle).toMatch(/\.sidebar-collapsible \{[^}]*grid-template-rows: 0fr;[^}]*grid-template-rows 240ms/)
    expect(scopedStyle).toMatch(/\.sidebar-collapsible\.is-open \{[^}]*grid-template-rows: 1fr;/)
    expect(scopedStyle).toMatch(/\.sidebar-chevron\.is-open \{\s*transform: rotate\(180deg\);/)
  })

  it('keeps fades and shorter movement under reduced motion instead of removing it', () => {
    const reduced = scopedStyle.slice(scopedStyle.indexOf('@media (prefers-reduced-motion: reduce)'))
    expect(reduced).not.toMatch(/transition: none|animation: none/)
    expect(reduced).toContain('opacity 200ms ease')
    expect(reduced).toContain('translate3d(-1rem, 0, 0)')
    expect(componentSource).toContain('REDUCED_MOTION_MAX_TRAVEL_PX')
  })

  it('slides the phone drawer in from the left over a fading scrim', () => {
    expect(scopedStyle).toMatch(/\.sidebar \{[^}]*transform: translate3d\(calc\(-100% - 1\.5rem\), 0, 0\);[^}]*transform 280ms/)
    expect(scopedStyle).toMatch(/\.sidebar-scrim-enter-active,\s*\.sidebar-scrim-leave-active \{\s*transition: opacity 240ms ease;/)
    expect(componentSource).toContain('mobile-sidebar-backdrop fixed inset-0 z-40 lg:hidden')
  })

  it('fades the list into the paper at its scroll edges instead of drawing a line', async () => {
    const { wrapper } = await renderSidebar({ role: 'user' })
    const nav = wrapper.get('nav')
    const el = nav.element as HTMLElement
    Object.defineProperty(el, 'scrollHeight', { configurable: true, value: 900 })
    Object.defineProperty(el, 'clientHeight', { configurable: true, value: 400 })
    el.scrollTop = 0
    await nav.trigger('scroll')
    expect(nav.classes()).toContain('has-fade-bottom')
    expect(nav.classes()).not.toContain('has-fade-top')
    el.scrollTop = 500
    await nav.trigger('scroll')
    expect(nav.classes()).toContain('has-fade-top')
    expect(nav.classes()).not.toContain('has-fade-bottom')
    expect(scopedStyle).toContain('mask-image: linear-gradient(to bottom')
  })
})

describe('Retired sidebar menus', () => {
  it('does not render a custom link or its uploaded SVG from legacy settings', async () => {
    const { nav } = await renderSidebar({
      settings: {
        model_plaza_enabled: true,
        custom_menu_items: [{
          id: 'legacy', label: 'Legacy portal', url: 'https://legacy.example/portal', visibility: 'user', sort_order: 0,
          icon_svg: '<svg xmlns="http://www.w3.org/2000/svg"><path d="M1 1h3v5"/></svg>',
        }],
      },
    })
    expect(nav.get('a[href="/console/model-plaza"]').text()).toBe('nav.modelPlaza')
    expect(nav.text()).not.toContain('Legacy portal')
    expect(nav.find('svg path[d="M1 1h3v5"]').exists()).toBe(false)
  })

  it('does not expose feature management in the administrator sidebar', () => {
    expect(componentSource).not.toContain("path: '/admin/features'")
  })
})

describe('Model Plaza navigation', () => {
  it('keeps the entry out of the header and places it between channel status and subscriptions', () => {
    expect(headerSource).not.toContain('model-plaza')
    expect(headerSource).not.toContain('modelPlazaEnabled')

    const channelStatusIndex = componentSource.indexOf("{ path: '/monitor'")
    const modelPlazaIndex = componentSource.indexOf("{ path: '/model-plaza'")
    const subscriptionsIndex = componentSource.indexOf("{ path: '/subscriptions'")

    expect(channelStatusIndex).toBeGreaterThanOrEqual(0)
    expect(modelPlazaIndex).toBeGreaterThan(channelStatusIndex)
    expect(subscriptionsIndex).toBeGreaterThan(modelPlazaIndex)
  })

  it('opens Model Plaza in the current tab and only shows the link when enabled', async () => {
    const { nav, app, router } = await renderSidebar({ role: 'user' })
    expect(nav.text()).not.toContain('nav.modelPlaza')

    app.$patch({ cachedPublicSettings: { model_plaza_enabled: true } })
    await nextTick()
    const link = nav.get<HTMLAnchorElement>('a[href="/console/model-plaza"]')
    expect(link.text()).toBe('nav.modelPlaza')
    expect(link.attributes('target')).toBeUndefined()

    await link.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/model-plaza')

    app.$patch({ cachedPublicSettings: { model_plaza_enabled: false } })
    await nextTick()
    expect(nav.find('a[href="/console/model-plaza"]').exists()).toBe(false)
  })

  it('uses the supplied interlocking-hexagon icon geometry', () => {
    expect(componentSource).toContain("viewBox: '0 0 48 48'")
    expect(componentSource).toContain("d: 'M17 40L4 33V17L17 10L30 17V29'")
    expect(componentSource).toContain("d: 'M30 8L43 15V31L30 38L17 31V19'")
    expect(componentSource).toContain("stroke: 'currentColor'")
    expect(componentSource).toContain("'stroke-width': '4'")
  })
})

describe('Degradation check navigation', () => {
  it('places the user entry between channel status and model plaza behind its feature flag', () => {
    const channelStatusIndex = componentSource.indexOf("{ path: '/monitor'")
    const degradationIndex = componentSource.indexOf("{ path: '/degradation'")
    const modelPlazaIndex = componentSource.indexOf("{ path: '/model-plaza'")

    expect(degradationIndex).toBeGreaterThan(channelStatusIndex)
    expect(modelPlazaIndex).toBeGreaterThan(degradationIndex)
    expect(componentSource).toContain('const flagDegradationMonitor = makeSidebarFlag(FeatureFlags.degradationMonitor)')
    expect(componentSource).toContain("{ path: '/degradation', label: t('nav.degradationCheck'), icon: DegradationIcon, featureFlag: flagDegradationMonitor }")
  })

  it('adds the admin entry under channel management after the channel monitor', () => {
    const monitorIndex = componentSource.indexOf("{ path: '/admin/channels/monitor'")
    const degradationIndex = componentSource.indexOf("{ path: '/admin/channels/degradation'")
    expect(degradationIndex).toBeGreaterThan(monitorIndex)
    expect(componentSource).toContain("{ path: '/admin/channels/degradation', label: t('nav.degradationMonitor'), icon: DegradationIcon, featureFlag: flagDegradationMonitor }")
  })
})

describe('AppSidebar console appearance', () => {
  it('removes the console theme toggle without changing the saved Home preference', () => {
    expect(componentSource).not.toContain('@click="toggleTheme"')
    expect(componentSource).not.toContain("localStorage.setItem('theme'")
    expect(layoutSource).toContain("document.documentElement.classList.remove('dark')")
    expect(layoutSource).not.toContain("localStorage.removeItem('theme')")
  })
})
