import { computed, ref, watch } from 'vue'
import { defineStore } from 'pinia'
import { apiClient } from '@/api/client'
import { useAuthStore } from './auth'

export interface PaymentAccess {
  /** Present on grants; supplied by the authenticated server session. */
  user_id?: number
  enabled: boolean
  allowed: boolean
  exclusive_enabled: boolean
  /** Whether the administrator configured any subscription plan; absent = unknown (keep visible). */
  subscription_plans_available?: boolean
  /** Whether balance top-ups are still sold; absent = unknown (keep visible). */
  balance_recharge_available?: boolean
}

/**
 * The server answers a watch after at most 25 seconds. The extra headroom covers time the
 * request spends queued in the browser, so a healthy watch never times out on the client.
 */
export const PAYMENT_ACCESS_WATCH_TIMEOUT_MS = 45_000

/** Obsolete storage key. Remove old hints, but never use them to authorize the UI. */
export const PAYMENT_ACCESS_HINT_KEY = 'payment_access_hint'

export function isUserPaymentPath(path: string): boolean {
  const normalized = path.toLowerCase().replace(/\/+$/, '')
  return normalized === '/purchase' || normalized === '/orders' || normalized.startsWith('/payment/') ||
    normalized === '/auth/wechat/payment/callback'
}

function isPaymentAccess(value: unknown, userId: number | undefined): value is PaymentAccess {
  const candidate = value as Partial<PaymentAccess> | null
  if (!candidate || typeof candidate !== 'object') return false
  if (typeof candidate.enabled !== 'boolean' || typeof candidate.allowed !== 'boolean' ||
    typeof candidate.exclusive_enabled !== 'boolean') return false
  if (candidate.allowed && (!userId || candidate.user_id !== userId)) return false
  const plansAvailable = candidate.subscription_plans_available
  if (plansAvailable !== undefined && typeof plansAvailable !== 'boolean') return false
  const balanceAvailable = candidate.balance_recharge_available
  return balanceAvailable === undefined || typeof balanceAvailable === 'boolean'
}

const fingerprint = (value: PaymentAccess) =>
  `${value.enabled}:${value.allowed}:${value.exclusive_enabled}:${value.subscription_plans_available !== false}:${value.balance_recharge_available !== false}`

export const usePaymentAccessStore = defineStore('paymentAccess', () => {
  const auth = useAuthStore()
  const access = ref<PaymentAccess | null>(null)
  const reconfirming = ref(false)
  const ownerId = ref<number | null>(null)
  let generation = 0
  let snapshotVersion = 0
  let watchSequence = 0
  let request: Promise<PaymentAccess | null> | null = null
  let controller: AbortController | null = null
  let watchController: AbortController | null = null
  const allowed = computed(() => auth.isAuthenticated && ownerId.value === auth.user?.id &&
    access.value?.enabled === true && access.value.allowed === true && access.value.user_id === ownerId.value)

  // Permissions belong to this login only. Invalidate synchronously even if the
  // user signs back into the same account before Vue's next render.
  watch(() => auth.isAuthenticated ? auth.user?.id : null, reset, { flush: 'sync' })
  try {
    localStorage.removeItem(PAYMENT_ACCESS_HINT_KEY)
  } catch {
    // Storage is optional; no grant is ever read from it.
  }

  function invalidateAccess() {
    // Invalidate every older in-flight response, including a long-poll that could restore a grant.
    snapshotVersion++
    access.value = null
  }

  function reset() {
    generation++
    stopWatching()
    controller?.abort()
    controller = null
    request = null
    ownerId.value = null
    reconfirming.value = false
    access.value = null
  }

  function stopWatching() {
    watchController?.abort()
    watchController = null
  }

  function applyAccess(value: PaymentAccess) {
    const current = access.value
    if (current && fingerprint(current) === fingerprint(value)) return
    const modeChanged = current !== null && current.exclusive_enabled !== value.exclusive_enabled
    snapshotVersion++
    access.value = value
    if (modeChanged) window.dispatchEvent(new Event('payment-mode-changed'))
  }

  // Every watch gets its own URL. Chrome's HTTP cache makes identical in-flight GETs wait for
  // each other (up to 20 seconds), so watches from two open windows pushed each other past
  // the client timeout and the payment links disappeared every 30 seconds.
  const watchNonce = () => `${Date.now().toString(36)}${(++watchSequence).toString(36)}${Math.random().toString(36).slice(2, 8)}`

  async function waitForChange(): Promise<boolean> {
    if (!auth.isAuthenticated || !access.value || ownerId.value !== auth.user?.id) return (await refresh()) !== null
    stopWatching()
    const previous = access.value
    const requestGeneration = generation
    const requestSnapshotVersion = snapshotVersion
    const requestOwner = auth.user?.id
    const watcher = new AbortController()
    watchController = watcher
    const isCurrent = () => !watcher.signal.aborted && generation === requestGeneration &&
      snapshotVersion === requestSnapshotVersion
    try {
      const { data } = await apiClient.get<unknown>('/payment/access', {
        params: { watch: fingerprint(previous), nonce: watchNonce() },
        signal: watcher.signal,
        timeout: PAYMENT_ACCESS_WATCH_TIMEOUT_MS,
      })
      if (!isCurrent() || auth.user?.id !== requestOwner) return true
      if (!isPaymentAccess(data, requestOwner)) {
        invalidateAccess()
        return false
      }
      applyAccess(data)
      return true
    } catch {
      // A cancelled watch is superseded, but a failed live check cannot confirm the grant.
      if (isCurrent()) invalidateAccess()
      return false
    } finally {
      if (watchController === watcher) watchController = null
    }
  }

  async function refresh(force = false): Promise<PaymentAccess | null> {
    if (force) {
      // Re-entry, policy changes and resource 404s need a decision newer than any in-flight check.
      generation++
      stopWatching()
      controller?.abort()
      controller = null
      request = null
    }
    if (!auth.isAuthenticated || !auth.user) {
      reset()
      return null
    }
    if (ownerId.value !== auth.user.id) reset()
    if (request) return request
    ownerId.value = auth.user.id
    reconfirming.value = force
    const requestGeneration = generation
    const requestSnapshotVersion = snapshotVersion
    const requestOwner = auth.user.id
    controller = new AbortController()
    const signal = controller.signal
    const pending = (async () => {
      try {
        const { data } = await apiClient.get<unknown>('/payment/access', { signal })
        if (generation !== requestGeneration || auth.user?.id !== requestOwner) return null
        if (snapshotVersion !== requestSnapshotVersion) return access.value
        if (!isPaymentAccess(data, requestOwner)) {
          invalidateAccess()
          return null
        }
        applyAccess(data)
        return data
      } catch {
        if (generation === requestGeneration && snapshotVersion === requestSnapshotVersion) invalidateAccess()
        return null
      } finally {
        if (generation === requestGeneration) {
          reconfirming.value = false
          request = null
          controller = null
        }
      }
    })()
    request = pending
    return pending
  }

  function deny() {
    reset()
    ownerId.value = auth.user?.id ?? null
    access.value = { enabled: true, allowed: false, exclusive_enabled: true }
  }

  return { access, allowed, reconfirming, refresh, waitForChange, stopWatching, reset, deny }
})
