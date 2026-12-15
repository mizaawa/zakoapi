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
              <circle cx="212" cy="284" r="6" fill="#e9b824" stroke="#fffbe8" stroke-width="3" />
              <path d="M295 117q0 17 17 17-17 0-17 17 0-17-17-17 17 0 17-17" fill="#d9ad3c" />
            </g>
          </svg>
        </div>
        <div class="hero-inner" :style="heroTitle.style">
          <p class="eyebrow"><Icon name="sparkles" size="sm" />{{ siteSubtitle }}</p>
          <h1 :key="siteName" id="hero-title" class="hero-title" data-testid="hero-title">
            <span class="sr-only">{{ siteName }}</span>
            <span class="title-ink" aria-hidden="true"><template v-for="(token, index) in heroTitle.tokens" :key="index"><template v-if="token.space">{{ ' ' }}</template><span v-else class="title-word"><span
              v-for="glyph in token.glyphs"
              :key="glyph.index"
              class="title-slot"
              :class="{ 'is-last': glyph.index === heroTitle.count - 1 }"
              :style="{ '--i': glyph.index }"
            ><span class="title-char">{{ glyph.text }}</span></span></span></template></span>
          </h1>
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
        <div class="ecosystem">
          <div class="strip">
            <div class="track">
              <ul v-for="i in 2" :key="i" :aria-hidden="i === 2">
                <li v-for="brand in providers" :key="brand.id">
                  <ProviderIcon :provider="brand.id" :size="28" :style="{ color: brand.color }" />
                  {{ brand.name }}
                </li>
              </ul>
            </div>
          </div>
        </div>
        <AgentMarquee />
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
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore, useAuthStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import ProviderIcon from '@/components/user/monitor/ProviderIcon.vue'
import PublicHeader from '@/components/landing/PublicHeader.vue'
import PricePreview from '@/components/landing/PricePreview.vue'
import QuickStart from '@/components/landing/QuickStart.vue'
import AgentMarquee from '@/components/landing/AgentMarquee.vue'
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

// The site name types in one character at a time. Each Latin word is an
// inline-block so it only breaks between letters when it cannot fit on a line;
// CJK characters stay separate so they wrap like ordinary text.
interface TitleGlyph { text: string, index: number }
interface TitleToken { space: boolean, glyphs: TitleGlyph[] }
type GraphemeSegmenter = new (locale?: string, options?: { granularity: 'grapheme' }) => { segment(input: string): Iterable<{ segment: string }> }
const CJK = /[\u2e80-\u9fff\uac00-\ud7af\uf900-\ufaff\uff00-\uffef]/
const TITLE_TYPING_BUDGET_MS = 1300
const TITLE_MAX_STEP_MS = 95

function splitGraphemes(text: string): string[] {
  const Segmenter = (Intl as unknown as { Segmenter?: GraphemeSegmenter }).Segmenter
  return Segmenter ? Array.from(new Segmenter(undefined, { granularity: 'grapheme' }).segment(text), part => part.segment) : Array.from(text)
}

const heroTitle = computed(() => {
  const tokens: TitleToken[] = []
  let count = 0
  for (const part of siteName.value.trim().split(/(\s+)/)) {
    if (!part) continue
    if (/^\s+$/.test(part)) {
      tokens.push({ space: true, glyphs: [] })
      continue
    }
    let word: TitleGlyph[] = []
    for (const text of splitGraphemes(part)) {
      const glyph = { text, index: count++ }
      if (!CJK.test(text)) {
        word.push(glyph)
        continue
      }
      if (word.length) tokens.push({ space: false, glyphs: word })
      tokens.push({ space: false, glyphs: [glyph] })
      word = []
    }
    if (word.length) tokens.push({ space: false, glyphs: word })
  }
  // Long names type faster so the whole title lands within the same budget.
  const step = Math.round(Math.min(TITLE_MAX_STEP_MS, TITLE_TYPING_BUDGET_MS / Math.max(count, 1)))
  return { tokens, count, style: { '--n': Math.max(count - 1, 1), '--step': `${step}ms`, '--type-total': `${step * count}ms` } }
})

const plazaEnabled = computed(() => appStore.cachedPublicSettings?.model_plaza_enabled === true)
const canPreviewPrices = computed(() => plazaEnabled.value &&
  (isAuthenticated.value || appStore.cachedPublicSettings?.model_plaza_require_auth !== true))
const providers = [
  { id: 'openai', name: 'OpenAI', color: '#253e35' },
  { id: 'anthropic', name: 'Claude', color: '#cc623e' },
  { id: 'gemini', name: 'Gemini', color: '#4579de' },
  { id: 'grok', name: 'Grok', color: '#292926' },
  { id: 'deepseek', name: 'DeepSeek', color: '#4d6bfe' },
  { id: 'kimi', name: 'Kimi', color: '#16191e' },
  { id: 'minimax', name: 'MiniMax', color: '#f23f5d' },
  { id: 'muse', name: 'Muse', color: '#0082fb' },
  { id: 'glm', name: 'GLM', color: '#3859ff' }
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
/* A warm, low-saturation glow sits behind the card; header and footer are
   separated by spacing, not hairlines. */
.compact-home-page {
  background:
    radial-gradient(40rem 26rem at 50% 38%, rgb(241 226 174 / 0.5), transparent 70%),
    var(--md-sys-color-background);
}

.compact-footer { color: var(--md-sys-color-on-surface-variant); }

.compact-card {
  display: flex;
  min-width: 0;
  max-width: 36rem;
  flex-direction: column;
  align-items: center;
  text-align: center;
}

/* Paper tile on a fill ring, lifted by the console's soft warm shadow. */
.compact-logo {
  display: grid;
  width: 6rem;
  height: 6rem;
  margin-bottom: 1.75rem;
  place-items: center;
  border-radius: 2rem;
  background: var(--md-sys-color-surface);
  box-shadow:
    0 0 0 6px var(--theme-fill),
    0 1px 3px rgb(86 52 6 / 0.05),
    0 24px 44px -22px rgb(86 52 6 / 0.36);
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

/* Icon buttons share the control fill. */
.compact-icon-button {
  display: inline-flex;
  width: 2.75rem;
  height: 2.75rem;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  background: var(--theme-fill);
  color: var(--md-sys-color-on-surface-variant);
  transition: background-color 180ms ease, color 180ms ease;
}

.compact-icon-button:hover { background: var(--theme-fill-hover); color: var(--md-sys-color-on-surface); }

/* Primary actions are an ink pill, as in the console. */
.compact-primary-button {
  display: inline-flex;
  min-height: 2.75rem;
  align-items: center;
  justify-content: center;
  padding: 0.625rem 1.125rem;
  border-radius: 999px;
  background: var(--md-sys-color-on-surface);
  color: var(--md-sys-color-surface);
  font-size: 0.875rem;
  font-weight: 600;
  transition: background-color 180ms ease, transform 180ms ease, box-shadow 180ms ease;
}

.compact-primary-button:hover {
  background: var(--theme-ink-hover);
  box-shadow: 0 9px 22px -14px rgb(63 52 32 / 0.6);
}

/* A faint paper grid and a warm glow fade into the page; only the technical
   linework is decorative. */
.hero { position: relative; isolation: isolate; text-align: center; padding: clamp(4rem, 7vw, 6.5rem) 1.25rem 3.5rem; }
.hero::before, .hero-art { position: absolute; inset: 0; pointer-events: none; z-index: -1; }
.hero::before { content: ''; background: linear-gradient(rgb(147 113 30 / .05) 1px, transparent 1px), linear-gradient(90deg, rgb(147 113 30 / .05) 1px, transparent 1px), radial-gradient(ellipse at 50% 24%, rgb(241 226 174 / .55), rgb(246 236 204 / .2) 42%, transparent 66%); background-size: 44px 44px, 44px 44px, auto; background-position: center top; mask-image: linear-gradient(black, transparent 92%); }
.hero-art { overflow: hidden; mask-image: linear-gradient(to right, black 5%, transparent 35% 65%, black 95%); color: #bfa264; opacity: .85; }
.hero-art svg { width: 100%; height: 82%; }
.hero-inner { margin: auto; max-width: 58rem; overflow-wrap: anywhere; text-wrap: balance; }
.eyebrow { display: inline-flex; align-items: center; gap: .45rem; max-width: 100%; font-size: .83rem; font-weight: 600; letter-spacing: .025em; color: #7e5600; }
.eyebrow :deep(svg) { color: #976800; flex: none; }
/* The name reads as one word in ink fading to gold ink, set on a soft,
   low-opacity swash. Base styles are the finished state; motion only
   animates into it. */
.hero h1 { margin: .85rem auto 0; font-size: clamp(3.1rem, 7.6vw, 6.25rem); line-height: 1.12; letter-spacing: -.05em; font-weight: 850; color: var(--md-sys-color-on-surface); }
.title-ink { padding: 0 .08em; background: linear-gradient(90deg, rgb(236 210 130 / .5), rgb(241 226 174 / .55) 45%, rgb(241 226 174 / .12)) no-repeat 0 88% / 100% .2em; -webkit-box-decoration-break: clone; box-decoration-break: clone; border-radius: .1em; }
.title-word, .title-slot, .title-char { display: inline-block; }
.title-slot { position: relative; color: color-mix(in oklab, #3f3420 calc(100% - var(--i) / var(--n) * 72%), #976800); }
/* The caret lives on the untransformed slot so it stays crisp while the glyph pops. */
.title-slot::after { content: ''; position: absolute; top: .16em; bottom: .12em; right: -.04em; width: .06em; border-radius: 1em; background: var(--md-sys-color-primary); opacity: 0; pointer-events: none; }
.hero h2 { font-size: clamp(1.35rem, 3.1vw, 2.4rem); font-weight: 700; line-height: 1.35; margin: 1.15rem auto 0; letter-spacing: -.035em; }
.description { color: var(--md-sys-color-on-surface-variant); font-size: clamp(.98rem, 1.5vw, 1.12rem); line-height: 1.85; max-width: 41rem; margin: .85rem auto 0; }
.hero-actions { display: flex; flex-wrap: wrap; gap: .85rem; justify-content: center; margin-top: 2rem; }
.hero-actions a { border-radius: 999px; display: inline-flex; gap: .6rem; align-items: center; justify-content: center; min-height: 3.15rem; padding: 0 1.7rem; font-size: .96rem; font-weight: 650; transition: background-color .2s, transform .2s, box-shadow .2s; }
/* Ink primary, fill secondary, no hairlines. */
.primary { background: var(--md-sys-color-on-surface); color: var(--md-sys-color-surface); box-shadow: 0 1px 2px rgb(63 52 32 / .12), 0 10px 22px -14px rgb(63 52 32 / .55); }
.primary:hover { background: var(--theme-ink-hover); box-shadow: 0 1px 2px rgb(63 52 32 / .12), 0 14px 26px -14px rgb(63 52 32 / .6); }
.secondary { background: var(--theme-fill); color: var(--md-sys-color-on-surface); }
.secondary:hover { background: var(--theme-fill-hover); }
.hero-actions a:hover { transform: translateY(-2px); }
.ecosystem { margin: clamp(3rem, 5vw, 4.5rem) auto 0; max-width: 58rem; }
/* Vertical padding leaves room for the pill shadows inside the clipped strip. */
.strip { overflow: hidden; flex: 1; padding-block: .25rem .75rem; mask-image: linear-gradient(90deg, transparent, black 10% 90%, transparent); }
.track, .track ul, .track li { display: flex; align-items: center; }
/* Two identical lists sit side by side; shifting by exactly one list (-50%)
   lands the second copy where the first began, so the loop has no seam. Each
   item carries its own trailing gap so both halves measure the same. The strip
   scrolls in every motion mode. */
.track { width: max-content; animation: slide 36s linear infinite reverse; }
/* AI platforms: large bare marks with their names, no pill, one size step
   above the client pills below. */
.track li { flex: none; gap: .65rem; margin-right: 2.8rem; white-space: nowrap; color: #524933; font-size: 1.22rem; font-weight: 650; letter-spacing: -.035em; }
.content, .landing-page footer { width: min(calc(100% - 3rem), 69rem); margin-inline: auto; }
/* Sections are split by spacing and a faint rule that fades at both ends. */
.content > section, .landing-page footer { background: linear-gradient(90deg, transparent, rgb(147 113 30 / .14) 18% 82%, transparent) top / 100% 1px no-repeat; }
.content > section { padding-block: clamp(3rem, 5.5vw, 5rem); }
.comparison-section h2 { font-size: clamp(1.6rem, 3vw, 2rem); font-weight: 750; letter-spacing: -.04em; }
/* A paper panel like the console tables; "us" is the filled column. */
.comparison { margin-top: 1.6rem; border-radius: 1.5rem; overflow: hidden; background: var(--md-sys-color-surface); box-shadow: var(--theme-elevation-1); }
.comparison-table { width: 100%; text-align: left; font-size: .93rem; }
.comparison-table :is(th,td) { padding: 1rem 1.3rem; border-bottom: 1px solid var(--theme-line); }
.comparison-table tbody tr:last-child :is(th,td) { border-bottom: 0; }
.comparison-table thead th { background: #fbf6e6; color: var(--md-sys-color-on-surface-variant); font-size: .8rem; font-weight: 650; letter-spacing: .02em; }
.comparison-table tbody th { font-weight: 600; }
.comparison-table td { color: var(--md-sys-color-on-surface-variant); }
.comparison-table .comparison-us { background: var(--theme-fill); color: #7e5600; font-weight: 600; }
.comparison-table thead .comparison-us { background: var(--theme-fill-hover); }
.comparison-mark { display: inline-grid; place-items: center; width: 1.25rem; height: 1.25rem; margin-right: .5rem; border-radius: 999px; vertical-align: -.28rem; }
.comparison-mark :deep(svg) { width: .75rem; height: .75rem; }
.comparison-mark.is-official { background: var(--theme-fill-hover); color: #857a60; }
/* Gold marks the advantage as a small dot, never a large fill. */
.comparison-mark.is-us { background: var(--md-sys-color-primary); color: var(--md-sys-color-on-surface); }
.landing-page footer, footer nav { display: flex; flex-wrap: wrap; gap: 1.3rem; }
.landing-page footer { padding: 1.6rem 0; justify-content: space-between; font-size: .87rem; color: var(--md-sys-color-on-surface-variant); }
footer a { transition: color .18s; }
footer a:hover { color: #7e5600; text-decoration: underline; text-decoration-color: rgb(126 86 0 / .4); text-underline-offset: .25em; }
@keyframes slide { to { transform: translateX(-50%); } }
@keyframes lift { from { opacity: 0; transform: translateY(1.3rem) scale(.975); } to { opacity: 1; transform: none; } }
@keyframes lift-soft { from { opacity: 0; transform: translateY(.35rem); } to { opacity: 1; transform: none; } }
/* Each character fades in while rising past its line and settling back. */
@keyframes type-in {
  0% { opacity: 0; transform: translateY(.42em) scale(.55) rotate(-7deg); filter: blur(.1em); }
  55% { opacity: 1; transform: translateY(-.08em) scale(1.08) rotate(1.5deg); filter: blur(0); }
  80% { transform: translateY(.02em) scale(.985); }
  100% { opacity: 1; transform: none; filter: none; }
}
@keyframes type-in-soft {
  0% { opacity: 0; transform: translateY(.1em); filter: blur(.06em); }
  100% { opacity: 1; transform: none; filter: none; }
}
@keyframes caret-pass { from, to { opacity: 1; } }
@keyframes caret-blink { 0%, 48% { opacity: 1; } 52%, 100% { opacity: 0; } }
@keyframes swash { from { background-size: 0% .2em; } }
/* Entrance motion runs in every mode. Under reduced motion the fades, typing
   and swash stay and only the travel shrinks. */
.hero-inner > *, .compact-title, .compact-subtitle { animation: lift .74s cubic-bezier(.2,.8,.18,1) backwards; }
/* The title animates per character instead of lifting as a block. */
.hero h1 { animation: none; }
.title-char { animation: type-in .64s cubic-bezier(.22,1,.36,1) calc(.12s + var(--i) * var(--step)) both; }
.title-slot::after { animation: caret-pass var(--step) linear calc(.12s + var(--i) * var(--step)); }
.title-slot.is-last::after { animation: caret-blink .9s linear calc(.12s + var(--i) * var(--step)) 3; }
.title-ink { animation: swash .7s cubic-bezier(.65,0,.35,1) calc(.3s + var(--type-total)) both; }
.hero h2 { animation-delay: calc(.16s + var(--type-total) * .55); }
.compact-subtitle { animation-delay: .2s; }
.description { animation-delay: calc(.26s + var(--type-total) * .55); }
.hero-actions { animation-delay: calc(.34s + var(--type-total) * .55); }
@media (prefers-reduced-motion: reduce) {
  .hero-inner > *, .compact-title, .compact-subtitle { animation-name: lift-soft; }
  .title-char { animation-name: type-in-soft; }
  .hero-actions a:hover, .compact-cta:hover { transform: translateY(-1px); }
}
@media (max-width: 640px) {
  .hero { padding: 3.5rem 1rem 2.5rem; }
  .hero-art { display: none; }
  .hero-actions a { padding: 0 1.18rem; font-size: .9rem; min-height: 2.95rem; }
  .content, .landing-page footer { width: calc(100% - 2rem); }
  .comparison-table { font-size: .83rem; table-layout: fixed; }
  .comparison-table :is(th,td) { padding: .85rem .65rem; overflow-wrap: anywhere; }
  .comparison-mark { display: none; }
  .comparison-feature-head { width: 24%; }
  .track li { font-size: 1.1rem; margin-right: 2rem; }
  .track li :deep(svg) { width: 24px; height: 24px; }
}
</style>
