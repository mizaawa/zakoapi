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
          <button class="base" type="button" :aria-label="t('home.start.copyAddress')" @click="copyToClipboard(base)">
            <code>{{ base }}</code><Icon name="copy" size="sm" />
          </button>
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
          <button type="button" :title="t('home.start.copyCode')" :aria-label="t('home.start.copyCode')" @click="copyToClipboard(example)"><Icon name="copy" size="sm" /></button>
        </div>
        <pre :key="protocol + language" tabindex="0"><code>{{ example }}</code></pre>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useClipboard } from '@/composables/useClipboard'
import { sanitizeUrl } from '@/utils/url'
import ProviderIcon from '@/components/user/monitor/ProviderIcon.vue'
import Icon from '@/components/icons/Icon.vue'

const props = defineProps<{ baseUrl: string; loggedIn: boolean }>()
const { t } = useI18n()
const { copyToClipboard } = useClipboard()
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
li:not(:last-child)::after { content: ''; position: absolute; left: .94rem; top: 2.3rem; bottom: .4rem; border-left: 1px dashed var(--md-sys-color-outline); }
li::before { content: counter(step); position: absolute; left: 0; top: -.12rem; display: grid; place-items: center; border: 1px solid #c48d2340; width: 2rem; height: 2rem; border-radius: 50%; background: var(--md-sys-color-surface-container); font: 700 .9rem ui-monospace, monospace; }
li a, strong { font-size: 1.05rem; font-weight: 700; }
li a:hover { text-decoration: underline; text-underline-offset: .3rem; }
p { font-size: .9rem; line-height: 1.7; color: var(--md-sys-color-on-surface-variant); margin-top: .35rem; }
button { display: inline-flex; align-items: center; justify-content: center; gap: .45rem; transition: background .18s, color .18s; }
.base { margin-top: .65rem; max-width: 100%; background: var(--md-sys-color-surface); border: 1px solid #92743945; padding: .54rem .7rem; font-size: .8rem; border-radius: .65rem; text-align: left; }
.base code { overflow-wrap: anywhere; }
.base:hover { border-color: var(--md-sys-color-primary); }
.terminal-container { min-width: 0; background: var(--md-sys-color-surface); padding: .55rem; border: 1px solid #80612430; box-shadow: 0 18px 36px -24px #56340647; border-radius: 1.45rem; }
.protocols, .code-header, .code-header div { display: flex; align-items: center; gap: .3rem; }
.protocols { padding: .2rem .25rem .75rem; flex-wrap: wrap; }
.protocols button { border-radius: 2rem; padding: .65rem 1rem; font-size: .88rem; font-weight: 600; }
.protocols button:hover, .protocols button[aria-pressed=true] { background: var(--md-sys-color-surface-container); }
.code-panel { border-radius: 1rem; overflow: hidden; background: #29271f; color: #fff6da; }
.code-header { padding: .55rem .8rem; justify-content: space-between; border-bottom: 1px solid #ffffff20; }
.code-header button { color: #d0cbbd; font-size: .79rem; padding: .5rem .7rem; border-radius: .45rem; }
.code-header button:hover, .code-header [aria-pressed=true] { color: #ffe583; background: #fff9dc15; }
pre { margin: 0; min-height: 17rem; overflow: auto; padding: 1.35rem; font: .82rem/1.8 ui-monospace, SFMono-Regular, Consolas, monospace; white-space: pre-wrap; overflow-wrap: anywhere; }
@media (max-width: 800px) { .start { grid-template-columns: minmax(0, 1fr); scroll-margin-top: 8rem; } }
@media (max-width: 480px) { .protocols { gap: .1rem; } .protocols button { gap: .3rem; padding: .55rem .45rem; font-size: .77rem; } pre { padding: 1rem; font-size: .75rem; } .code-header button { padding: .45rem; } }
</style>
