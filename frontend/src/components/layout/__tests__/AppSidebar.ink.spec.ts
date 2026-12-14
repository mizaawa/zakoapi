import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { createMemoryHistory, createRouter, type Router } from 'vue-router'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useAuthStore } from '@/stores/auth'
import AppSidebar from '../AppSidebar.vue'

// jsdom has no layout, so rows get a fake 40px height with a 2px gap, in DOM order.
const ROW_HEIGHT = 40
const ROW_STEP = 42

function rowTop(path: string): number {
  const rows = Array.from(document.querySelectorAll<HTMLElement>('[data-nav-path]'))
  return rows.findIndex((row) => row.dataset.navPath === path) * ROW_STEP
}

function fakeLayout() {
  return vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (this: Element) {
    const el = this as HTMLElement
    const path = el.dataset?.navPath
    if (path) return new DOMRect(0, rowTop(path), 220, ROW_HEIGHT)
    if (el.classList.contains('sidebar-track')) return new DOMRect(0, 0, 220, 900)
    return new DOMRect(0, 0, 0, 0)
  })
}

function setReducedMotion(reduce: boolean) {
  vi.stubGlobal('matchMedia', (query: string) => ({
    matches: reduce && query.includes('reduce'),
    media: query,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
  }))
}

enableAutoUnmount(afterEach)

async function mountSidebar({ router, pinia }: { router: Router; pinia: Pinia }) {
  const wrapper = mount(AppSidebar, {
    attachTo: document.body,
    global: {
      plugins: [pinia, router, createI18n({ legacy: false, locale: 'en', messages: {}, missingWarn: false, fallbackWarn: false })],
      stubs: { VersionBadge: true },
    },
  })
  await flushPromises()
  return {
    wrapper,
    track: wrapper.get('.sidebar-track').element as HTMLElement,
    ink: wrapper.get('.sidebar-indicator').element as HTMLElement,
  }
}

async function setup(path: string) {
  const pinia = createPinia()
  setActivePinia(pinia)
  useAuthStore(pinia).$patch({ user: { id: 1, role: 'user' } as never })
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:pathMatch(.*)*', component: { render: () => null } }],
  })
  await router.push(path)
  return { router, pinia }
}

function endTransition(ink: HTMLElement, propertyName: string) {
  const event = new Event('transitionend')
  Object.defineProperty(event, 'propertyName', { value: propertyName })
  ink.dispatchEvent(event)
}

beforeEach(() => {
  localStorage.clear()
  setReducedMotion(false)
})

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
})

describe('AppSidebar sliding ink', () => {
  it('rests on the active row without a moving block', async () => {
    fakeLayout()
    const { track, ink } = await mountSidebar(await setup('/usage'))
    expect(track.classList.contains('is-sliding')).toBe(false)
    expect(ink.classList.contains('is-visible')).toBe(false)
  })

  it('slides from the old active row to the new one, then hands back to the row', async () => {
    fakeLayout()
    const env = await setup('/usage')
    const { router } = env
    const { track, ink, wrapper } = await mountSidebar(env)

    await router.push('/keys')
    await flushPromises()

    expect(track.classList.contains('is-sliding')).toBe(true)
    expect(track.classList.contains('is-arriving')).toBe(true)
    expect(ink.classList.contains('is-moving')).toBe(true)
    expect(ink.classList.contains('is-visible')).toBe(true)
    expect(ink.style.transform).toBe(`translate3d(0px, ${rowTop('/keys')}px, 0)`)
    expect(ink.style.height).toBe(`${ROW_HEIGHT}px`)
    expect(wrapper.get('.sidebar-link-active').attributes('data-nav-path')).toBe('/keys')

    endTransition(ink, 'transform')
    expect(track.classList.contains('is-sliding')).toBe(false)
    expect(ink.classList.contains('is-visible')).toBe(false)
    expect(ink.classList.contains('is-moving')).toBe(false)
  })

  it('settles even when the transition never reports back', async () => {
    vi.useFakeTimers()
    try {
      fakeLayout()
      const env = await setup('/usage')
      const { track } = await mountSidebar(env)
      await env.router.push('/profile')
      await flushPromises()
      expect(track.classList.contains('is-sliding')).toBe(true)
      vi.advanceTimersByTime(400)
      expect(track.classList.contains('is-sliding')).toBe(false)
    } finally {
      vi.useRealTimers()
    }
  })

  it('fades out where it was when the new page has no row in the list', async () => {
    fakeLayout()
    const env = await setup('/usage')
    const { track, ink } = await mountSidebar(env)

    await env.router.push('/somewhere-else')
    await flushPromises()

    expect(ink.classList.contains('is-fading')).toBe(true)
    expect(ink.classList.contains('is-moving')).toBe(false)
    expect(ink.style.transform).toBe(`translate3d(0px, ${rowTop('/usage')}px, 0)`)
    // Opacity ends a fade; a stray opacity event during a slide must not cut it short.
    endTransition(ink, 'opacity')
    expect(track.classList.contains('is-sliding')).toBe(false)
  })

  it('continues the slide in the sidebar the next page mounts', async () => {
    fakeLayout()
    const env = await setup('/usage')
    const first = await mountSidebar(env)
    const fromTop = rowTop('/usage')
    // RouterView swaps the page before the old sidebar re-renders, so the old
    // sidebar still shows its active row when it unmounts.
    first.wrapper.unmount()
    await env.router.push('/profile')

    const second = await mountSidebar(env)
    expect(second.track.classList.contains('is-sliding')).toBe(true)
    expect(second.ink.classList.contains('is-moving')).toBe(true)
    expect(second.ink.style.transform).toBe(`translate3d(0px, ${rowTop('/profile')}px, 0)`)
    expect(fromTop).not.toBe(rowTop('/profile'))
  })

  it('shortens the trip under reduced motion but still moves', async () => {
    setReducedMotion(true)
    const layout = fakeLayout()
    const env = await setup('/dashboard')
    const { ink } = await mountSidebar(env)

    const placed: string[] = []
    const style = ink.style
    const setter = vi.spyOn(style, 'transform', 'set')
    setter.mockImplementation((value: string) => { placed.push(value) })

    await env.router.push('/profile')
    await flushPromises()

    const target = rowTop('/profile')
    expect(target).toBeGreaterThan(48)
    // Starts one 48px step above the target instead of at the far-away dashboard row.
    expect(placed).toEqual([`translate3d(0px, ${target - 48}px, 0)`, `translate3d(0px, ${target}px, 0)`])
    expect(ink.classList.contains('is-moving')).toBe(true)
    expect(ink.classList.contains('is-visible')).toBe(true)
    layout.mockRestore()
  })
})
