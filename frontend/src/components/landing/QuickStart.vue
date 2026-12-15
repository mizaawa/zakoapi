<template>
  <section id="quick-start" class="start" aria-labelledby="quick-title">
    <div>
      <h2 id="quick-title">{{ t('home.start.title') }}</h2>
      <ol>
        <li>
          <RouterLink :to="loggedIn ? '/keys' : { path: '/login', query: { redirect: '/keys' } }">{{ t('home.start.key') }} <span aria-hidden="true">↗</span></RouterLink>
          <p>{{ t('home.start.keyText') }}</p>
        </li>
        <li>
          <strong>{{ t('home.start.address') }}</strong>
          <p>{{ t('home.start.addressText') }}</p>
          <InlineCopy class="base" :text="base" :label="t('home.start.copyAddress')">
            <code>{{ base }}</code>
          </InlineCopy>
        </li>
        <li><strong>{{ t('home.start.request') }}</strong><p>{{ t('home.start.requestText') }}</p></li>
      </ol>
    </div>
    <div class="terminal-container">
      <div class="protocols" role="group" :aria-label="t('home.start.protocol')">
        <button v-for="p in protocols" :key="p.id" type="button" :aria-pressed="protocol === p.id" @click="protocol = p.id">
          <ProviderIcon :provider="p.id" :size="17" />{{ p.label }}
        </button>
      </div>
      <div class="code-panel">
        <div class="code-header">
          <div role="group" :aria-label="t('home.start.language')">
            <button v-for="lang in languages" :key="lang" type="button" :aria-pressed="language === lang" @click="language = lang">{{ lang }}</button>
          </div>
          <InlineCopy :text="example" :label="t('home.start.copyCode')" />
        </div>
        <pre :key="protocol + language" tabindex="0"><code>{{ example }}</code></pre>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import InlineCopy from '@/components/common/InlineCopy.vue'
import { sanitizeUrl } from '@/utils/url'
import ProviderIcon from '@/components/user/monitor/ProviderIcon.vue'

const props = defineProps<{ baseUrl: string; loggedIn: boolean }>()
const { t } = useI18n()
const protocols = [
  { id: 'openai', label: 'OpenAI' }, { id: 'anthropic', label: 'Anthropic' }, { id: 'gemini', label: 'Gemini' }
] as const
const languages = ['cURL', 'Python', 'JavaScript'] as const
const protocol = ref<typeof protocols[number]['id']>('openai')
const language = ref<typeof languages[number]>('cURL')
const base = computed(() => {
  const url = new URL(sanitizeUrl(props.baseUrl) || window.location.origin)
  const root = url.origin + url.pathname.replace(/\/+$/, '').replace(/\/v1(?:beta)?$/, '')
  return root + (protocol.value === 'gemini' ? '/v1beta' : '/v1')
})
const example = computed(() => {
  const gemini = protocol.value === 'gemini'
  const claude = protocol.value === 'anthropic'
  const path = gemini ? '/models/gemini-3.5-flash:generateContent' : claude ? '/messages' : '/responses'
  const endpoint = base.value + path
  const payload = gemini ? { contents: [{ parts: [{ text: 'Hello!' }] }] }
    : claude ? { model: 'claude-sonnet-5-5', max_tokens: 256, messages: [{ role: 'user', content: 'Hello!' }] }
      : { model: 'gpt-6.3-astra', input: 'Hello!' }
  const key = gemini ? 'x-goog-api-key' : claude ? 'x-api-key' : 'Authorization'
  const prefix = gemini || claude ? '' : 'Bearer '
  const json = JSON.stringify(payload)
  if (language.value === 'Python') {
    return `import os, requests\n\nresponse = requests.post(\n    ${JSON.stringify(endpoint)},\n    headers={\n        "${key}": "${prefix}" + os.environ["API_KEY"],${claude ? '\n        "anthropic-version": "2023-06-01",' : ''}\n    },\n    json=${json},\n    timeout=60,\n)\nprint(response.json())`
  }
  if (language.value === 'JavaScript') {
    return `const response = await fetch(${JSON.stringify(endpoint)}, {\n  method: "POST",\n  headers: {\n    "Content-Type": "application/json",\n    "${key}": "${prefix}" + process.env.API_KEY,${claude ? '\n    "anthropic-version": "2023-06-01",' : ''}\n  },\n  body: JSON.stringify(${json})\n})\nconsole.log(await response.json())`
  }
  return [
    `curl '${endpoint.replace(/'/g, '%27')}'`,
    `  -H "${key}: ${prefix}$API_KEY"`,
    ...(claude ? ["  -H 'anthropic-version: 2023-06-01'"] : []),
    "  -H 'Content-Type: application/json'",
    `  -d '${JSON.stringify(payload, null, 2)}'`
  ].join(' \\\n')
})
</script>

<style scoped>
.start { display: grid; grid-template-columns: minmax(0, .82fr) minmax(0, 1.18fr); gap: clamp(2rem, 6vw, 6rem); scroll-margin-top: 6rem; align-items: center; }
h2 { font-size: clamp(1.6rem, 3vw, 2rem); font-weight: 750; letter-spacing: -.04em; }
ol { margin-top: 2rem; counter-reset: step; }
li { position: relative; padding: 0 0 1.75rem 3rem; counter-increment: step; }
li:last-child { padding-bottom: 0; }
li:not(:last-child)::after { content: ''; position: absolute; left: .94rem; top: 2.3rem; bottom: .4rem; border-left: 1px dashed rgb(147 113 30 / .3); }
/* Step numbers sit on a filled dot in gold ink. */
li::before { content: counter(step); position: absolute; left: 0; top: -.12rem; display: grid; place-items: center; width: 2rem; height: 2rem; border-radius: 50%; background: var(--theme-fill); color: #7e5600; font: 700 .9rem ui-monospace, monospace; }
li a, strong { font-size: 1.05rem; font-weight: 700; }
li a { transition: color .18s; }
li a:hover { color: #7e5600; text-decoration: underline; text-decoration-color: rgb(126 86 0 / .4); text-underline-offset: .3rem; }
li a span { color: #976800; }
p { font-size: .9rem; line-height: 1.7; color: var(--md-sys-color-on-surface-variant); margin-top: .35rem; }
button { display: inline-flex; align-items: center; justify-content: center; gap: .45rem; transition: background-color .18s, color .18s; }
/* The endpoint copies on click; it shares the control fill. */
.base { margin-top: .65rem; max-width: 100%; background: var(--theme-fill); padding: .54rem .95rem; font-size: .8rem; border-radius: 999px; text-align: left; color: var(--md-sys-color-on-surface); }
.base code { overflow-wrap: anywhere; }
.base:hover { background: var(--theme-fill-hover); }
.base :deep(svg) { color: #976800; }
.terminal-container { min-width: 0; background: var(--md-sys-color-surface); padding: .55rem; box-shadow: var(--theme-elevation-2); border-radius: 1.5rem; }
.protocols, .code-header, .code-header div { display: flex; align-items: center; gap: .3rem; }
.protocols { padding: .2rem .25rem .75rem; flex-wrap: wrap; }
.protocols button { border-radius: 999px; padding: .65rem 1rem; font-size: .88rem; font-weight: 600; color: var(--md-sys-color-on-surface-variant); }
.protocols button:hover { background: var(--theme-fill); color: var(--md-sys-color-on-surface); }
/* The chosen protocol is an ink pill, as in the console's segmented controls. */
.protocols button[aria-pressed=true] { background: var(--md-sys-color-on-surface); color: var(--md-sys-color-surface); }
/* A warm ink code panel; the header is set apart by tone, not a rule. */
.code-panel { border-radius: 1.1rem; overflow: hidden; background: #2a2419; color: #f6efd8; }
.code-header { padding: .5rem .7rem; justify-content: space-between; background: #342c1f; }
.code-header button { color: #d0cbbd; font-size: .79rem; padding: .45rem .8rem; border-radius: 999px; }
.code-header button:hover { color: #f6efd8; background: rgb(255 254 248 / .08); }
.code-header [aria-pressed=true], .code-header [aria-pressed=true]:hover { color: var(--md-sys-color-on-surface); background: var(--theme-fill); }
/* The shared dark focus ring is too faint on ink, so focus turns gold here. */
.code-panel :focus-visible { outline-color: var(--md-sys-color-primary); }
pre:focus-visible { outline-offset: -2px; }
pre { margin: 0; min-height: 17rem; overflow: auto; padding: 1.35rem; font: .82rem/1.8 ui-monospace, SFMono-Regular, Consolas, monospace; white-space: pre-wrap; overflow-wrap: anywhere; }
@media (max-width: 800px) { .start { grid-template-columns: minmax(0, 1fr); scroll-margin-top: 8rem; } }
@media (max-width: 480px) { .protocols { gap: .1rem; } .protocols button { gap: .3rem; padding: .55rem .45rem; font-size: .77rem; } pre { padding: 1rem; font-size: .75rem; } .code-header button { padding: .45rem; } }
</style>
