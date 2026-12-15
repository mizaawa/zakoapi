<template>
  <header class="public-header" :class="{ 'is-scrolled': scrolled }" data-testid="public-header">
    <nav>
      <RouterLink to="/home" class="brand" :aria-label="siteName">
        <img :src="logo || '/logo.svg'" alt="" width="36" height="36" />
        <span>{{ siteName }}</span>
      </RouterLink>
      <div class="destinations">
        <RouterLink to="/home" :aria-current="!plaza ? 'page' : undefined">{{ t('home.start.home') }}</RouterLink>
        <RouterLink v-if="plaza || settings?.model_plaza_enabled" to="/model-plaza" :aria-current="plaza ? 'page' : undefined">{{ t('modelPlaza.title') }}</RouterLink>
        <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }} <span aria-hidden="true">↗</span></a>
      </div>
      <div class="tools">
        <a v-if="!plaza" href="https://github.com/Wei-Shaw/sub2api" target="_blank" rel="noopener noreferrer" data-testid="home-upstream-github" :aria-label="t('home.viewOnGithub')" class="source">
          <svg viewBox="0 0 24 24" width="19" height="19" aria-hidden="true"><path fill="currentColor" d="M12 2C6.477 2 2 6.477 2 12c0 4.42 2.865 8.17 6.839 9.49.5.092.682-.217.682-.482 0-.237-.008-.866-.013-1.7-2.782.604-3.369-1.34-3.369-1.34-.454-1.156-1.11-1.464-1.11-1.464-.908-.62.069-.608.069-.608 1.003.07 1.531 1.03 1.531 1.03.892 1.529 2.341 1.087 2.91.831.092-.646.35-1.086.636-1.336-2.22-.253-4.555-1.11-4.555-4.943 0-1.091.39-1.984 1.029-2.683-.103-.253-.446-1.27.098-2.647 0 0 .84-.269 2.75 1.025A9.578 9.578 0 0112 6.836c.85.004 1.705.114 2.504.336 1.909-1.294 2.747-1.025 2.747-1.025.546 1.377.203 2.394.1 2.647.64.699 1.028 1.592 1.028 2.683 0 3.842-2.339 4.687-4.566 4.935.359.309.678.919.678 1.852 0 1.336-.012 2.415-.012 2.743 0 .267.18.578.688.48C19.138 20.167 22 16.418 22 12c0-5.523-4.477-10-10-10z" /></svg>
        </a>
        <LocaleSwitcher />
        <RouterLink class="account" :to="destination">
          <span v-if="auth.isAuthenticated" class="avatar" data-testid="landing-avatar">
            <img v-if="avatar" :src="avatar" alt="" @error="onError" />
            <template v-else>{{ auth.user?.email?.charAt(0).toUpperCase() || '•' }}</template>
          </span>
          {{ auth.isAuthenticated ? t(plaza ? 'modelPlaza.nav.backToDashboard' : 'home.dashboard') : t('home.login') }}
          <Icon v-if="!auth.isAuthenticated" name="arrowRight" size="sm" />
        </RouterLink>
      </div>
    </nav>
  </header>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useEventListener } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useAppStore, useAuthStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAvatarImage } from '@/composables/useAvatarImage'
import { sanitizeUrl } from '@/utils/url'

const props = defineProps<{ plaza?: boolean }>()
const { t } = useI18n()
const app = useAppStore()
const auth = useAuthStore()
const settings = computed(() => app.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || app.siteName || 'Sub2API')
const logo = computed(() => sanitizeUrl(settings.value?.site_logo || app.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const docUrl = computed(() => sanitizeUrl(settings.value?.doc_url || app.docUrl || ''))
const destination = computed(() => {
  if (auth.isAuthenticated) return auth.isAdmin ? '/admin/dashboard' : '/dashboard'
  return props.plaza ? { path: '/login', query: { redirect: '/model-plaza' } } : '/login'
})
const { src: avatar, onError } = useAvatarImage(() => auth.user?.avatar_url)

// The bar has no hairline; it gains a soft shadow once content passes under it.
const scrolled = ref(false)
const syncScrolled = () => { scrolled.value = window.scrollY > 4 }
useEventListener(window, 'scroll', syncScrolled, { passive: true })
syncScrolled()
</script>

<style scoped>
/* Sticky translucent bar: no hairline, a soft shadow appears on scroll. */
.public-header { position: sticky; top: 0; z-index: 30; background: color-mix(in srgb, var(--md-sys-color-background) 86%, transparent); backdrop-filter: blur(18px) saturate(1.1); box-shadow: 0 0 0 transparent; transition: box-shadow .25s ease, background-color .25s ease; }
.public-header.is-scrolled { background: color-mix(in srgb, var(--md-sys-color-background) 80%, transparent); box-shadow: 0 1px 2px rgb(86 52 6 / .04), 0 12px 28px -20px rgb(86 52 6 / .32); }
nav { margin: auto; max-width: 76rem; padding: 0 1.5rem; min-height: 4.5rem; display: flex; align-items: center; gap: 2.5rem; }
.brand, .tools, .destinations, .account, .source { display: flex; align-items: center; }
.brand { gap: .65rem; min-width: 0; font-size: 1.15rem; font-weight: 800; letter-spacing: -.03em; }
.brand img { flex: none; height: 2.25rem; object-fit: contain; border-radius: .7rem; }
.brand span { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.destinations { gap: 1.65rem; font-size: .92rem; font-weight: 550; color: var(--md-sys-color-on-surface-variant); white-space: nowrap; }
.destinations a { transition: color .18s; }
.destinations [aria-current], .destinations a:hover { color: var(--md-sys-color-on-surface); }
/* The current page is marked by a short gold underline, an accent only. */
.destinations [aria-current] { text-decoration: underline solid var(--md-sys-color-primary) 2px; text-underline-offset: .55rem; }
.tools { gap: .6rem; flex: none; margin-left: auto; }
/* Icon buttons share the control fill, like the locale switcher beside it. */
.source { justify-content: center; width: 2.25rem; height: 2.25rem; border-radius: 999px; background: var(--theme-fill); color: var(--md-sys-color-on-surface-variant); transition: background-color .18s, color .18s; }
.source:hover { background: var(--theme-fill-hover); color: var(--md-sys-color-on-surface); }
/* Dashboard / login is the ink primary pill. */
.account { font-size: .875rem; font-weight: 650; gap: .45rem; border-radius: 999px; padding: .6rem 1.1rem; color: var(--md-sys-color-surface); background: var(--md-sys-color-on-surface); box-shadow: 0 1px 2px rgb(63 52 32 / .12); transition: background-color .2s, box-shadow .2s; }
.account:hover { background: var(--theme-ink-hover); box-shadow: 0 1px 2px rgb(63 52 32 / .12), 0 9px 22px -14px rgb(63 52 32 / .6); }
.avatar { margin: -.2rem 0 -.2rem -.55rem; display: grid; place-items: center; height: 1.7rem; width: 1.7rem; overflow: hidden; border-radius: 50%; background: var(--md-sys-color-primary); color: var(--md-sys-color-on-surface); font-weight: 700; }
.avatar img { width: 100%; height: 100%; object-fit: cover; }
@media (max-width: 760px) {
  nav { padding: .7rem 1rem; flex-wrap: wrap; gap: .7rem; }
  .brand { flex: 1; }
  .tools { gap: .25rem; }
  .account { padding: .55rem .8rem; font-size: .8rem; }
  .destinations { order: 3; width: 100%; gap: 1.35rem; font-size: .83rem; padding: .1rem 0 .35rem; }
  .source { display: none; }
}
</style>
