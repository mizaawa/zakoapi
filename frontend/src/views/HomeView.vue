<template>
  <div v-if="hasHomeContent" class="min-h-screen">
    <iframe
      v-if="isHomeContentUrl"
      :src="homeContent.trim()"
      class="h-screen w-full border-0"
      allowfullscreen
    ></iframe>
    <div v-else v-html="homeContent"></div>
  </div>

  <div
    v-else-if="compactHomeEnabled"
    data-testid="compact-home"
    class="compact-home-page flex min-h-screen flex-col"
  >
    <header class="compact-header px-4 py-4 sm:px-6">
      <nav class="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-3 sm:gap-4">
        <div class="flex min-w-0 flex-1 items-center gap-3">
          <img
            :src="siteLogo || '/logo.svg'"
            alt="Logo"
            class="h-10 w-10 shrink-0 rounded-2xl object-contain"
          />
          <span class="min-w-0 truncate text-base font-semibold">{{ siteName }}</span>
        </div>
        <div class="flex max-w-full shrink-0 flex-wrap items-center justify-end gap-2">
          <LocaleSwitcher />
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="compact-icon-button"
            :title="t('home.viewDocs')"
          >
            <Icon name="book" size="md" />
          </a>
          <router-link
            :to="isAuthenticated ? dashboardPath : '/login'"
            class="compact-primary-button"
          >
            {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
          </router-link>
        </div>
      </nav>
    </header>

    <main class="flex min-w-0 flex-1 items-center justify-center px-4 py-16 sm:px-6">
      <div class="compact-card">
        <div class="compact-logo">
          <img
            :src="siteLogo || '/logo.svg'"
            alt="Logo"
          />
        </div>
        <h1 class="compact-title">{{ siteName }}</h1>
        <p class="compact-subtitle">
          {{ siteSubtitle }}
        </p>
        <router-link
          :to="isAuthenticated ? dashboardPath : '/login'"
          class="compact-primary-button compact-cta"
        >
          {{ isAuthenticated ? t('home.goToDashboard') : t('home.login') }}
          <Icon name="arrowRight" size="sm" :stroke-width="2" />
        </router-link>
      </div>
    </main>

    <footer class="compact-footer px-4 py-5 text-center text-sm sm:px-6">
      &copy; {{ currentYear }} {{ siteName }}
    </footer>
  </div>

  <div v-else class="landing-page" data-testid="default-home">
    <PublicHeader />
    <main>
      <section class="hero" aria-labelledby="hero-title" data-testid="home-hero">
        <div class="hero-art" aria-hidden="true">
          <svg viewBox="0 0 1440 460" preserveAspectRatio="xMidYMid slice" fill="none">
            <g v-for="side in [0, 1]" :key="side" :transform="side ? 'translate(1440 455) scale(-1 -1)' : undefined">
              <path v-for="n in 9" :key="n" :d="`M-30 ${116 + 15*n} C125 ${65 + n*16} 108 ${323 + 5*n} 282 ${263 + n*8} S395 ${196 + n*12} 461 211`" stroke="currentColor" :opacity="0.43 - n*.032" />
              <circle cx="212" cy="284" r="6" fill="#efba24" stroke="#fffbe8" stroke-width="3" />
              <path d="M295 117q0 17 17 17-17 0-17 17 0-17-17-17 17 0 17-17" fill="#e8b531" />
            </g>
          </svg>
        </div>
        <div class="hero-inner">
          <p class="eyebrow"><Icon name="sparkles" size="sm" />{{ siteSubtitle }}</p>
          <h1 :key="siteName" id="hero-title">{{ siteName }}</h1>
          <h2>{{ t('home.heroSubtitle') }}</h2>
          <p class="description">{{ t('home.heroDescription') }}</p>
          <div class="hero-actions">
            <RouterLink :to="isAuthenticated ? dashboardPath : '/login'" class="primary">
              {{ isAuthenticated ? t('home.goToDashboard') : t('home.getStarted') }} <Icon name="arrowRight" size="sm" />
            </RouterLink>
            <RouterLink v-if="plazaEnabled" to="/model-plaza" class="secondary">
              <Icon name="cube" size="sm" />{{ t('home.start.plaza') }}
            </RouterLink>
            <a v-else-if="docUrl" :href="docUrl" class="secondary" target="_blank" rel="noopener noreferrer"><Icon name="book" size="sm" />{{ t('home.viewDocs') }}</a>
            <a v-else class="secondary" href="#quick-start">{{ t('home.start.quick') }} ↓</a>
          </div>
        </div>
        <div class="ecosystem" :class="{ paused }">
          <div class="strip">
            <div class="track">
              <ul v-for="i in 2" :key="i" :aria-hidden="i === 2">
                <li v-for="brand in providers" :key="brand.id">
                  <ProviderIcon :provider="brand.id" :size="25" :style="{ color: brand.color }" />
                  {{ brand.name }}
                </li>
              </ul>
            </div>
          </div>
          <button type="button" :aria-label="t(paused ? 'home.start.play' : 'home.start.pause')" @click="paused = !paused">
            <svg viewBox="0 0 16 16" width="14" height="14" fill="currentColor" aria-hidden="true"><path :d="paused ? 'M4 2L14 8L4 14Z' : 'M4 3h3v10H4zM9 3h3v10H9z'" /></svg>
          </button>
        </div>
      </section>
      <div class="content">
        <PricePreview v-if="canPreviewPrices" />
        <QuickStart :base-url="appStore.cachedPublicSettings?.api_base_url || appStore.apiBaseUrl || ''" :logged-in="isAuthenticated" />
        <section class="comparison-section">
          <h2>{{ t('home.comparison.title') }}</h2>
        <div class="comparison" data-testid="home-comparison">
          <table class="comparison-table">
            <thead>
              <tr>
                <th scope="col" class="comparison-feature-head">{{ t('home.comparison.headers.feature') }}</th>
                <th scope="col">{{ t('home.comparison.headers.official') }}</th>
                <th scope="col" class="comparison-us">{{ t('home.comparison.headers.us') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in comparisonRows" :key="row">
                <th scope="row">{{ t(`home.comparison.items.${row}.feature`) }}</th>
                <td>
                  <span class="comparison-mark is-official" aria-hidden="true"><Icon name="x" size="xs" :stroke-width="2.5" /></span>
                  {{ t(`home.comparison.items.${row}.official`) }}
                </td>
                <td class="comparison-us">
                  <span class="comparison-mark is-us" aria-hidden="true"><Icon name="check" size="xs" :stroke-width="2.5" /></span>
                  {{ t(`home.comparison.items.${row}.us`) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        </section>
      </div>
    </main>
    <footer>
      <span>© {{ currentYear }} {{ siteName }}</span>
      <nav>
        <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
        <a href="https://github.com/Wei-Shaw/sub2api" target="_blank" rel="noopener noreferrer" data-testid="home-upstream-github-footer">GitHub ↗</a>
      </nav>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore, useAuthStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import ProviderIcon from '@/components/user/monitor/ProviderIcon.vue'
import PublicHeader from '@/components/landing/PublicHeader.vue'
import PricePreview from '@/components/landing/PricePreview.vue'
import QuickStart from '@/components/landing/QuickStart.vue'
import { sanitizeUrl } from '@/utils/url'

const { t } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()

const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', {
  allowRelative: true,
  allowDataUrl: true
}))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || 'AI API Gateway Platform')
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || ''))
const homeContent = computed(() => appStore.cachedPublicSettings?.home_content || '')
const hasHomeContent = computed(() => homeContent.value.trim().length > 0)
const compactHomeEnabled = computed(() => appStore.cachedPublicSettings?.compact_home_enabled === true)
const isHomeContentUrl = computed(() => {
  const content = homeContent.value.trim()
  return content.startsWith('http://') || content.startsWith('https://')
})

const paused = ref(false)
const plazaEnabled = computed(() => appStore.cachedPublicSettings?.model_plaza_enabled === true)
const canPreviewPrices = computed(() => plazaEnabled.value &&
  (isAuthenticated.value || appStore.cachedPublicSettings?.model_plaza_require_auth !== true))
const providers = [
  { id: 'openai', name: 'OpenAI', color: '#253e35' },
  { id: 'anthropic', name: 'Claude', color: '#cc623e' },
  { id: 'gemini', name: 'Gemini', color: '#4579de' },
  { id: 'grok', name: 'Grok', color: '#292926' }
]
const comparisonRows = ['pricing', 'models', 'management', 'stability', 'control'] as const
const isAuthenticated = computed(() => authStore.isAuthenticated)
const isAdmin = computed(() => authStore.isAdmin)
const dashboardPath = computed(() => isAdmin.value ? '/admin/dashboard' : '/dashboard')
const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  document.documentElement.classList.remove('dark')
  authStore.checkAuth()
  if (!appStore.publicSettingsLoaded) {
    appStore.fetchPublicSettings()
  }
})
</script>

<style scoped>
.compact-home-page, .landing-page {
  min-height: 100vh;
  background: var(--md-sys-color-background);
  color: var(--md-sys-color-on-surface);
}
/* ---------- Compact home ---------- */
.compact-home-page {
  background:
    radial-gradient(42rem 28rem at 50% 38%, rgb(255 231 138 / 0.55), transparent 70%),
    var(--md-sys-color-background);
}

.compact-header,
.compact-footer {
  border-color: var(--md-sys-color-outline);
}

.compact-header { border-bottom-width: 1px; }
.compact-footer { border-top-width: 1px; color: var(--md-sys-color-on-surface-variant); }

.compact-card {
  display: flex;
  min-width: 0;
  max-width: 36rem;
  flex-direction: column;
  align-items: center;
  text-align: center;
}

.compact-logo {
  display: grid;
  width: 6rem;
  height: 6rem;
  margin-bottom: 1.75rem;
  place-items: center;
  border-radius: 2rem;
  background: var(--md-sys-color-surface);
  box-shadow:
    0 0 0 6px rgb(255 243 189 / 0.9),
    0 22px 40px -22px rgb(126 86 0 / 0.55);
}

.compact-logo img {
  width: 4.5rem;
  height: 4.5rem;
  border-radius: 1.5rem;
  object-fit: contain;
}

.compact-title {
  font-size: clamp(2.5rem, 1.75rem + 3vw, 3.5rem);
  font-weight: 800;
  line-height: 1.1;
  letter-spacing: -0.02em;
  overflow-wrap: anywhere;
}

.compact-subtitle {
  max-width: 30rem;
  margin-top: 1.125rem;
  font-size: 1.0625rem;
  line-height: 1.7;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  color: var(--md-sys-color-on-surface-variant);
}

.compact-cta {
  gap: 0.5rem;
  margin-top: 2rem;
  padding: 0.875rem 1.75rem;
  font-size: 0.9375rem;
}

.compact-cta:hover {
  transform: translateY(-2px);
}

.compact-icon-button {
  display: inline-flex;
  width: 2.75rem;
  height: 2.75rem;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  color: var(--md-sys-color-on-surface-variant);
  transition: background-color 180ms ease, color 180ms ease;
}

.compact-icon-button:hover { background: var(--md-sys-color-surface-container); color: var(--md-sys-color-on-surface); }

.compact-primary-button {
  display: inline-flex;
  min-height: 2.75rem;
  align-items: center;
  justify-content: center;
  border-radius: 1rem;
  background: var(--md-sys-color-primary);
  color: var(--md-sys-color-on-primary);
  font-size: 0.875rem;
  font-weight: 600;
  transition: opacity 180ms ease, transform 180ms ease, box-shadow 180ms ease;
}

.compact-primary-button { padding: 0.625rem 1.125rem; }
.compact-primary-button:hover { opacity: 0.86; }

/* A paper grid fades into the page; only the technical linework is decorative. */
.hero { position: relative; isolation: isolate; text-align: center; padding: clamp(4rem, 7vw, 6.5rem) 1.25rem 3.5rem; }
.hero::before, .hero-art { position: absolute; inset: 0; pointer-events: none; z-index: -1; }
.hero::before { content: ''; background: linear-gradient(#ad832015 1px, transparent 1px), linear-gradient(90deg, #ad832015 1px, transparent 1px), radial-gradient(ellipse at 50% 25%, #ffe99573, transparent 64%); background-size: 44px 44px, 44px 44px, auto; background-position: center top; mask-image: linear-gradient(black, transparent 92%); }
.hero-art { overflow: hidden; mask-image: linear-gradient(to right, black 5%, transparent 35% 65%, black 95%); color: #c89b23; }
.hero-art svg { width: 100%; height: 82%; }
.hero-inner { margin: auto; max-width: 58rem; overflow-wrap: anywhere; text-wrap: balance; }
.eyebrow { display: inline-flex; align-items: center; gap: .45rem; max-width: 100%; font-size: .83rem; font-weight: 600; letter-spacing: .025em; color: #78540e; }
.eyebrow :deep(svg) { color: #b57c00; flex: none; }
.hero h1 { margin: .85rem auto 0; font-size: clamp(3.1rem, 7.6vw, 6.25rem); line-height: 1.1; letter-spacing: -.055em; font-weight: 820; }
.hero h2 { font-size: clamp(1.35rem, 3.1vw, 2.4rem); font-weight: 700; line-height: 1.35; margin: 1.15rem auto 0; letter-spacing: -.035em; }
.description { color: var(--md-sys-color-on-surface-variant); font-size: clamp(.98rem, 1.5vw, 1.12rem); line-height: 1.85; max-width: 41rem; margin: .85rem auto 0; }
.hero-actions { display: flex; flex-wrap: wrap; gap: .85rem; justify-content: center; margin-top: 2rem; }
.hero-actions a { border-radius: 5rem; display: inline-flex; gap: .6rem; align-items: center; justify-content: center; min-height: 3.15rem; padding: 0 1.7rem; font-size: .96rem; font-weight: 650; transition: transform .2s, box-shadow .2s; }
.primary { background: var(--md-sys-color-primary); color: var(--md-sys-color-on-primary); box-shadow: inset 0 1px 1px #fff6, 0 7px 16px -8px #b47e0070; }
.secondary { border: 1px solid #8263154d; background: var(--md-sys-color-surface); }
.hero-actions a:hover { transform: translateY(-2px); box-shadow: 0 9px 22px -12px #775300aa; }
.ecosystem { margin: clamp(3rem, 5vw, 4.5rem) auto 0; display: flex; gap: .6rem; max-width: 46rem; align-items: center; }
.strip { overflow: hidden; flex: 1; mask-image: linear-gradient(90deg, transparent, black 10% 90%, transparent); }
.track, .track ul, .track li { display: flex; align-items: center; }
.track { width: max-content; animation: slide 30s linear infinite; }
.paused .track, .strip:hover .track { animation-play-state: paused; }
.track li { gap: .65rem; justify-content: center; min-width: 11.5rem; color: #524933; font-size: 1.27rem; font-weight: 650; letter-spacing: -.035em; }
.ecosystem button { width: 2rem; height: 2rem; display: grid; place-items: center; border-radius: 50%; background: #9870220c; color: #79643b; }
.ecosystem button:hover { background: var(--md-sys-color-surface-container); }
.content, .landing-page footer { width: min(calc(100% - 3rem), 69rem); margin-inline: auto; }
.content > section { border-top: 1px solid #93711e36; padding-block: clamp(3rem, 5.5vw, 5rem); }
.comparison-section h2 { font-size: clamp(1.6rem, 3vw, 2rem); font-weight: 750; letter-spacing: -.04em; }
.comparison { margin-top: 1.6rem; border-radius: 1.25rem; overflow: hidden; border: 1px solid #93711e36; }
.comparison-table { width: 100%; text-align: left; background: var(--md-sys-color-surface); font-size: .93rem; }
.comparison-table :is(th,td) { padding: 1rem 1.3rem; border-bottom: 1px solid #93711e20; }
.comparison-table td { color: var(--md-sys-color-on-surface-variant); }
.comparison-table :deep(svg) { display: inline; width: 1rem; height: 1rem; vertical-align: middle; margin-right: .4rem; }
.comparison-table .comparison-us { color: var(--md-sys-color-on-primary-container); background: #ffefac65; font-weight: 600; }
.landing-page footer, footer nav { display: flex; flex-wrap: wrap; gap: 1.3rem; }
.landing-page footer { border-top: 1px solid #93711e36; padding: 1.6rem 0; justify-content: space-between; font-size: .87rem; color: var(--md-sys-color-on-surface-variant); }
footer a:hover { text-decoration: underline; }
@keyframes slide { to { transform: translateX(-50%); } }
@keyframes lift { from { opacity: 0; transform: translateY(1.3rem) scale(.975); } to { opacity: 1; transform: none; } }
@media (prefers-reduced-motion: no-preference) {
  .hero-inner > *, .compact-title, .compact-subtitle { animation: lift .74s cubic-bezier(.2,.8,.18,1) backwards; }
  .hero h1 { animation-delay: .09s; }
  .hero h2, .compact-subtitle { animation-delay: .2s; }
  .description { animation-delay: .3s; }
  .hero-actions { animation-delay: .38s; }
}
@media (prefers-reduced-motion: reduce) {
  .track { animation: none; width: 100%; }
  .strip { mask-image: none; }
  .track ul:first-child { flex-wrap: wrap; width: 100%; row-gap: 1.1rem; }
  .track li { min-width: 50%; }
  .track ul:nth-child(2), .ecosystem button { display: none; }
}
@media (max-width: 640px) {
  .hero { padding: 3.5rem 1rem 2.5rem; }
  .hero-art { display: none; }
  .hero-actions a { padding: 0 1.18rem; font-size: .9rem; min-height: 2.95rem; }
  .content, .landing-page footer { width: calc(100% - 2rem); }
  .comparison-table { font-size: .83rem; table-layout: fixed; }
  .comparison-table :is(th,td) { padding: .85rem .65rem; overflow-wrap: anywhere; }
  .comparison-table :deep(svg) { display: none; }
  .comparison-feature-head { width: 24%; }
  .track li { font-size: 1.1rem; }
}
</style>
