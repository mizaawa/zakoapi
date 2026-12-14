// The sidebar only hides admin entries; the router is what keeps a regular user
// out. These checks walk every route record so a new admin page cannot ship
// without the guard, and every admin link the sidebar renders must point at one.
import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'

type Next = ReturnType<typeof vi.fn>
type Guard = (to: Record<string, unknown>, from: Record<string, unknown>, next: Next) => Promise<void>
interface RouteRecord {
  path: string
  name?: string
  redirect?: string
  meta?: Record<string, unknown>
}

const harness = vi.hoisted(() => ({ guard: null as Guard | null, routes: [] as RouteRecord[] }))

const authStore = vi.hoisted(() => ({
  checkAuth: vi.fn(),
  isAuthenticated: true,
  isAdmin: false,
  isSimpleMode: false,
  hasPendingAuthSession: false,
}))

vi.mock('vue-router', () => ({
  createWebHistory: vi.fn(() => ({})),
  createRouter: vi.fn((options: { routes?: RouteRecord[] }) => {
    harness.routes = options.routes ?? []
    return {
      beforeEach: vi.fn((guard: Guard) => { harness.guard = guard }),
      afterEach: vi.fn(),
      onError: vi.fn(),
    }
  }),
}))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => authStore }))
vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ siteName: 'Sub2API', backendModeEnabled: false, publicSettingsLoaded: true, cachedPublicSettings: {}, fetchPublicSettings: vi.fn() }),
}))
vi.mock('@/stores/adminSettings', () => ({
  useAdminSettingsStore: () => ({ loaded: true, resourceLibraryEnabled: true, fetch: vi.fn() }),
}))
vi.mock('@/stores/adminCompliance', () => ({
  useAdminComplianceStore: () => ({ initialized: true, fetchStatus: vi.fn(), requireAcknowledgement: vi.fn() }),
}))
vi.mock('@/stores/paymentAccess', async (importOriginal) => ({
  ...await importOriginal<typeof import('@/stores/paymentAccess')>(),
  usePaymentAccessStore: () => ({ refresh: vi.fn(), reset: vi.fn() }),
}))
vi.mock('@/composables/useNavigationLoading', () => ({
  useNavigationLoadingState: () => ({ startNavigation: vi.fn(), endNavigation: vi.fn(), isLoading: { value: false } }),
}))
vi.mock('@/composables/useRoutePrefetch', () => ({
  useRoutePrefetch: () => ({ triggerPrefetch: vi.fn(), cancelPendingPrefetch: vi.fn(), resetPrefetchState: vi.fn() }),
}))

const sidebarSource = readFileSync(resolve(dirname(fileURLToPath(import.meta.url)), '../AppSidebar.vue'), 'utf8')

async function navigate(route: RouteRecord) {
  const next = vi.fn()
  await harness.guard!(
    { path: route.path, fullPath: route.path, name: route.name, params: {}, query: {}, hash: '', meta: route.meta ?? {} },
    {},
    next,
  )
  return next
}

const adminPages = () => harness.routes.filter((route) => route.path.startsWith('/admin') && !route.redirect)

describe('admin routes behind the sidebar', () => {
  beforeAll(async () => {
    await import('@/router')
  })

  beforeEach(() => {
    authStore.isAuthenticated = true
    authStore.isAdmin = false
  })

  it('marks every admin page as admin-only', () => {
    expect(adminPages().length).toBeGreaterThan(20)
    for (const route of adminPages()) {
      expect({ path: route.path, requiresAdmin: route.meta?.requiresAdmin }).toEqual({ path: route.path, requiresAdmin: true })
    }
  })

  it('sends a signed-in regular user from any admin URL to their own dashboard', async () => {
    for (const route of adminPages()) {
      const next = await navigate(route)
      expect({ path: route.path, calls: next.mock.calls }).toEqual({ path: route.path, calls: [['/dashboard']] })
    }
  })

  it('lets an administrator through', async () => {
    authStore.isAdmin = true
    const route = adminPages().find((record) => record.path === '/admin/users')!
    const next = await navigate(route)
    expect(next).toHaveBeenCalledWith()
  })

  it('points every admin link in the sidebar at a guarded route', () => {
    const linked = [...sidebarSource.matchAll(/path: '(\/admin\/[^']+)'/g)].map((match) => match[1])
    expect(linked.length).toBeGreaterThan(20)
    const guarded = new Set(adminPages().map((route) => route.path))
    // Expand-only groups use their path as a key and do not navigate.
    const keysOnly = new Set(['/admin/channels', '/admin/security-audit', '/admin/affiliates'])
    for (const path of linked.filter((p) => !keysOnly.has(p))) {
      expect({ path, guarded: guarded.has(path) }).toEqual({ path, guarded: true })
    }
  })
})
