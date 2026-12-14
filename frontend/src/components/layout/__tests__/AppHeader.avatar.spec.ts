import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { reactive } from 'vue'
import { createI18n } from 'vue-i18n'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import AppHeader from '../AppHeader.vue'

const stores = vi.hoisted(() => ({
  app: {} as Record<string, unknown>,
  auth: {} as Record<string, unknown>,
}))

vi.mock('@/stores', () => ({
  useAppStore: () => stores.app,
  useAuthStore: () => stores.auth,
}))
vi.mock('@/stores/adminSettings', () => ({
  useAdminSettingsStore: () => ({ customMenuItems: [] }),
}))

const AVATAR = 'data:image/webp;base64,UklGRg=='
const NEXT_AVATAR = 'data:image/png;base64,iVBORw=='

let wrapper: VueWrapper | undefined

async function renderHeader(user: Record<string, unknown>, auth: Record<string, unknown> = {}) {
  stores.app = reactive({ contactInfo: '', docUrl: '', cachedPublicSettings: null, toggleMobileSidebar: vi.fn() })
  stores.auth = reactive({ user, isAdmin: false, isSimpleMode: false, logout: vi.fn(), ...auth })
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:pathMatch(.*)*', component: { template: '<div />' } }],
  })
  await router.push('/dashboard')
  const i18n = createI18n({ legacy: false, locale: 'en', messages: {}, missingWarn: false, fallbackWarn: false })
  wrapper = mount(AppHeader, {
    global: {
      plugins: [router, i18n],
      stubs: { AnnouncementBell: true, LocaleSwitcher: true, SubscriptionProgressMini: true, Icon: true },
    },
  })
  await flushPromises()
  return wrapper
}

function baseUser(overrides: Record<string, unknown> = {}) {
  return { id: 7, username: 'miza', email: 'miza@example.com', role: 'admin', balance: 12, ...overrides }
}

afterEach(() => {
  wrapper?.unmount()
  wrapper = undefined
})

describe('AppHeader avatar', () => {
  it('shows the saved avatar image', async () => {
    const header = await renderHeader(baseUser({ avatar_url: AVATAR }))

    const image = header.get('[data-testid="header-avatar-image"]')
    expect(image.attributes('src')).toBe(AVATAR)
    expect(image.attributes('referrerpolicy')).toBe('no-referrer')
    expect(header.find('[data-testid="header-avatar-initials"]').exists()).toBe(false)
  })

  it('shows the initials when the user has no avatar', async () => {
    const header = await renderHeader(baseUser({ avatar_url: null }))

    expect(header.find('[data-testid="header-avatar-image"]').exists()).toBe(false)
    expect(header.get('[data-testid="header-avatar-initials"]').text()).toBe('MI')
  })

  it('picks up an avatar that arrives with a later profile refresh', async () => {
    const header = await renderHeader(baseUser())

    stores.auth.user = baseUser({ avatar_url: AVATAR })
    await flushPromises()

    expect(header.get('[data-testid="header-avatar-image"]').attributes('src')).toBe(AVATAR)
  })

  it('falls back to the initials when the image cannot load and retries a new avatar', async () => {
    const header = await renderHeader(baseUser({ avatar_url: AVATAR }))

    await header.get('[data-testid="header-avatar-image"]').trigger('error')

    expect(header.find('[data-testid="header-avatar-image"]').exists()).toBe(false)
    expect(header.get('[data-testid="header-avatar-initials"]').text()).toBe('MI')

    stores.auth.user = baseUser({ avatar_url: NEXT_AVATAR })
    await flushPromises()

    expect(header.get('[data-testid="header-avatar-image"]').attributes('src')).toBe(NEXT_AVATAR)
  })
})

describe('AppHeader account menu', () => {
  it('no longer offers to replay the onboarding tour, even for admins in standard mode', async () => {
    const header = await renderHeader(baseUser({ role: 'admin' }), { isAdmin: true, isSimpleMode: false })

    await header.get('[data-testid="header-user-trigger"]').trigger('click')

    const menu = header.get('.dropdown')
    expect(menu.text()).toContain('nav.profile')
    expect(menu.text()).toContain('nav.logout')
    expect(menu.text()).not.toContain('onboarding.restartTour')
    // Only the logout group keeps a divider below the links; no empty group is left behind.
    expect(menu.findAll(':scope > .border-t')).toHaveLength(1)
  })
})

describe('AppHeader pill layout', () => {
  const headerSource = readFileSync(resolve(dirname(fileURLToPath(import.meta.url)), '../AppHeader.vue'), 'utf8')
  const rule = (selector: string) => {
    const escaped = selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
    const match = headerSource.match(new RegExp(`${escaped}\\s*\\{([^}]+)\\}`))
    if (!match) throw new Error(`Missing rule: ${selector}`)
    return match[1]
  }

  it('centres the avatar with an equal inset on the top, bottom and left of the account pill', () => {
    expect(rule('.header-pill')).toContain('height: 2.5rem')
    expect(rule('.header-plain-menu > .menu-trigger.header-user-trigger')).toContain('padding: 0.25rem;')
    const avatar = rule('.header-avatar')
    expect(avatar).toContain('width: 2rem')
    expect(avatar).toContain('height: 2rem')
    // (2.5rem pill - 2rem avatar) / 2 = 0.25rem, the same as the left padding.
  })

  it('gives balance, language and account pills the same height and control fill', () => {
    expect(rule('.header-pill')).toContain('background: var(--control-surface)')
    expect(rule('.header-plain-menu > :deep(.locale-trigger)')).toContain('height: 2.5rem')
    expect(rule('.header-plain-menu > :deep(.locale-trigger)')).toContain('background-color: var(--control-surface)')
    expect(headerSource).not.toContain('useOnboardingStore')
  })

  it('renders the account trigger and balance as header pills', async () => {
    const header = await renderHeader(baseUser())
    expect(header.get('[data-testid="header-user-trigger"]').classes()).toContain('header-pill')
    expect(header.get('[data-testid="header-balance"]').classes()).toContain('header-pill')
    expect(header.get('[data-testid="header-avatar"]').classes()).toContain('header-avatar')
  })
})
