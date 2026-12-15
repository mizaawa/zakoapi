<template>
  <div class="catalog">
    <header v-if="!embedded" class="intro">
      <div>
        <h1>{{ t('modelPlaza.title') }}</h1>
        <p>{{ t('modelPlaza.description') }}</p>
      </div>
      <span v-if="!isAuthenticated" class="hint"><Icon name="infoCircle" size="sm" />{{ t('modelPlaza.anonymousHint') }}</span>
    </header>
    <div v-if="descriptionHtml" class="plaza-notice" role="note" data-testid="plaza-notice">
      <span class="plaza-notice-icon" aria-hidden="true"><Icon name="megaphone" size="sm" /></span>
      <div class="plaza-description" v-html="descriptionHtml"></div>
    </div>
    <div v-if="loading" class="state" role="status">
      <span class="spinner" aria-hidden="true"></span>{{ t('modelPlaza.loading') }}
    </div>
    <div v-else-if="error" class="state" role="alert">
      {{ t('modelPlaza.loadFailed') }}
      <button type="button" @click="$emit('retry')"><Icon name="refresh" size="sm" />{{ t('modelPlaza.retry') }}</button>
    </div>
    <template v-else-if="orderedGroups.length">
      <PlazaFilterBar
        v-model:platform="selectedPlatform" v-model:group-id="selectedGroupId" v-model:rate="selectedRate" v-model:search="searchQuery"
        :platforms="platforms" :groups="groupOptions" :rates="rates" @reset="resetFilters"
      />
      <div class="results">
        <span role="status">{{ t('modelPlaza.summary', { groups: filteredGroups.length, models: modelTotal }) }}</span>
        <button v-if="filteredGroups.length" type="button" data-testid="toggle-all" @click="toggleAll">
          {{ t(allExpanded ? 'modelPlaza.collapseAll' : 'modelPlaza.expandAll') }}
          <Icon :name="allExpanded ? 'chevronUp' : 'chevronDown'" size="sm" />
        </button>
      </div>
      <div v-if="filteredGroups.length" class="group-list">
        <PlazaGroupSection v-for="g in filteredGroups" :key="g.id" :group="g" :open="expanded.has(g.id)" @toggle="setExpanded(g.id, $event)" />
      </div>
      <div v-else class="state">
        {{ t('modelPlaza.noSearchResult') }}
        <button type="button" @click="resetFilters">{{ t('common.reset') }}</button>
      </div>
    </template>
    <div v-else class="state">{{ t('modelPlaza.empty') }}</div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import Icon from '@/components/icons/Icon.vue'
import PlazaFilterBar from './PlazaFilterBar.vue'
import PlazaGroupSection from './PlazaGroupSection.vue'
import type { ModelPlazaGroup, ModelPlazaResponse } from '@/api/modelPlaza'
import { useAuthStore } from '@/stores/auth'

defineEmits<{ retry: [] }>()
const props = defineProps<{
  response: ModelPlazaResponse | null
  loading: boolean
  error?: boolean
  /** 后台内嵌形态(AppLayout 内):隐藏页头。 */
  embedded?: boolean
}>()

const { t } = useI18n()
const authStore = useAuthStore()
const isAuthenticated = computed(() => authStore.isAuthenticated)

const selectedPlatform = ref<string>('all')
const selectedGroupId = ref<number | 'all'>('all')
const selectedRate = ref<number | 'all'>('all')
const searchQuery = ref('')

const expanded = ref(new Set<number>())

function resetFilters() {
  searchQuery.value = ''
  selectedGroupId.value = 'all'
  selectedRate.value = 'all'
  selectedPlatform.value = 'all'
}

function setExpanded(id: number, open: boolean) {
  if (open) expanded.value.add(id)
  else expanded.value.delete(id)
}

const descriptionHtml = computed(() => {
  const md = props.response?.description?.trim()
  if (!md) return ''
  return DOMPurify.sanitize(marked.parse(md) as string)
})

/** 生效倍率 = 用户专属倍率 ?? 分组默认倍率。 */
function effectiveRate(g: ModelPlazaGroup): number {
  return g.user_rate_multiplier ?? g.rate_multiplier
}

/**
 * 分组按管理员在分组管理里设定的排序展示;同序(或旧接口未返回排序)时保持服务端顺序。
 */
const orderedGroups = computed(() =>
  (props.response?.groups ?? [])
    .map((group, index) => ({ group, index }))
    .sort((a, b) => (a.group.sort_order ?? 0) - (b.group.sort_order ?? 0) || a.index - b.index)
    .map(({ group }) => group)
)

const platforms = computed(() =>
  [...new Set(orderedGroups.value.map((g) => g.platform).filter(Boolean))].sort()
)

const groupOptions = computed(() =>
  orderedGroups.value.map((g) => ({
    id: g.id,
    name: g.name,
    platform: g.platform,
    rate: g.image_workbench_enabled || g.video_workbench_enabled ? null : effectiveRate(g)
  }))
)

/** 全量生效倍率;当前组合下不可用的项由 FilterBar 置灰而非隐藏。 */
const rates = computed(() =>
  [...new Set(groupOptions.value.map(g => g.rate).filter((rate): rate is number => rate !== null))].sort((a, b) => a - b)
)

/** 数据刷新后选中的倍率可能不复存在,重置为全部。 */
watch(rates, (list) => {
  if (selectedRate.value !== 'all' && !list.includes(selectedRate.value)) {
    selectedRate.value = 'all'
  }
})

const filteredGroups = computed(() => {
  let groups = orderedGroups.value
  if (selectedPlatform.value !== 'all') {
    groups = groups.filter((g) => g.platform === selectedPlatform.value)
  }
  if (selectedGroupId.value !== 'all') {
    groups = groups.filter((g) => g.id === selectedGroupId.value)
  }
  if (selectedRate.value !== 'all') {
    groups = groups.filter((g) => !g.image_workbench_enabled && !g.video_workbench_enabled && effectiveRate(g) === selectedRate.value)
  }
  // 模型名搜索:分组内只留命中的模型,整组无命中则隐藏该分组。
  const q = searchQuery.value.trim().toLowerCase()
  if (q) {
    groups = groups
      .map((g) => ({ ...g, models: g.models.filter((m) => m.name.toLowerCase().includes(q)) }))
      .filter((g) => g.models.length > 0)
  }
  return groups
})

const modelTotal = computed(() => filteredGroups.value.reduce((sum, g) => sum + g.models.length, 0))
const allExpanded = computed(() => filteredGroups.value.every(g => expanded.value.has(g.id)))
function toggleAll() {
  const open = !allExpanded.value
  for (const group of filteredGroups.value) setExpanded(group.id, open)
}

watch(groupOptions, (groups) => {
  if (selectedGroupId.value !== 'all' && !groups.some(g => g.id === selectedGroupId.value)) selectedGroupId.value = 'all'
  if (selectedPlatform.value !== 'all' && !platforms.value.includes(selectedPlatform.value)) selectedPlatform.value = 'all'
})
</script>

<style scoped>
.catalog { min-width: 0; color: var(--md-sys-color-on-surface); }
.intro, .results { display: flex; gap: .75rem; justify-content: space-between; flex-wrap: wrap; align-items: center; }
.intro { margin-bottom: 1.6rem; align-items: end; }
.intro h1 { display: inline-block; position: relative; isolation: isolate; font-size: clamp(2rem, 4vw, 2.65rem); font-weight: 780; letter-spacing: -.035em; line-height: 1.25; }
.intro h1::after { content: ''; position: absolute; inset: auto -.1rem .12em 0; height: .25em; background: var(--md-sys-color-surface-container-high); z-index: -1; transform: rotate(-1deg); border-radius: .5em; }
.intro p, .hint, .results, .state { color: var(--md-sys-color-on-surface-variant); }
.intro p { margin-top: .65rem; font-size: .95rem; }
.hint, button, .state { display: flex; gap: .5rem; align-items: center; }
.hint { font-size: .82rem; padding: .375rem .75rem; border-radius: 999px; background: var(--theme-fill); }
.hint svg { flex: none; color: #976800; }
.results { padding: 1.15rem .1rem .75rem; font-size: .85rem; }
button { font-weight: 600; color: var(--md-sys-color-on-primary-container); padding: .5rem .8rem; border-radius: .7rem; }
button:hover, .state button { background: var(--md-sys-color-surface-container); }
.group-list { display: grid; grid-template-columns: minmax(0,1fr); gap: 1rem; }
.state { min-height: 15rem; flex-direction: column; justify-content: center; gap: 1rem; font-size: .93rem; }
.spinner { width: 1.75rem; height: 1.75rem; border: 3px solid var(--theme-spinner-track); border-top-color: var(--theme-spinner-arc); border-radius: 50%; animation: spin .8s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }
@keyframes arrive { from { opacity: 0; transform: translateY(12px); } }
@media (prefers-reduced-motion: no-preference) { .intro h1 { animation: arrive .55s ease-out backwards; } .intro p { animation: arrive .55s .1s ease-out backwards; } }
/* Admin notice: a paper card with a megaphone badge, matching the home page panels. */
.plaza-notice {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  align-items: start;
  gap: .875rem;
  margin: 0 0 1.35rem;
  padding: 1rem 1.25rem;
  border-radius: 1.25rem;
  background: var(--md-sys-color-surface);
  box-shadow: var(--theme-elevation-1);
}
.plaza-notice-icon {
  display: inline-grid;
  place-items: center;
  width: 2rem;
  height: 2rem;
  border-radius: 999px;
  background: var(--theme-fill);
  color: #976800;
}
/* The top padding centres the first 1.7em line on the 2rem badge. */
.plaza-description {
  min-width: 0;
  overflow-x: auto;
  overflow-wrap: anywhere;
  padding-top: calc((2rem - 1.7em) / 2);
  font-size: .9rem;
  line-height: 1.7;
  color: #4a412c;
}
.plaza-description > :deep(:first-child) { margin-top: 0; }
.plaza-description > :deep(:last-child) { margin-bottom: 0; }
.plaza-description :deep(:is(h1, h2, h3, h4)) {
  margin: .875rem 0 .25rem;
  font-weight: 700;
  line-height: 1.45;
  letter-spacing: -.01em;
  color: var(--md-sys-color-on-surface);
}
.plaza-description :deep(h1) { font-size: 1.0625rem; }
.plaza-description :deep(h2) { font-size: 1rem; }
.plaza-description :deep(:is(h3, h4)) { font-size: .9375rem; }
.plaza-description :deep(p) { margin: 0 0 .5rem; }
.plaza-description :deep(strong) { font-weight: 650; color: var(--md-sys-color-on-surface); }
.plaza-description :deep(a) {
  font-weight: 600;
  color: #7e5600;
  text-decoration: underline;
  text-decoration-color: rgb(233 184 36 / .7);
  text-decoration-thickness: 1.5px;
  text-underline-offset: 3px;
  transition: color 150ms ease, text-decoration-color 150ms ease;
}
.plaza-description :deep(a:hover) { color: var(--md-sys-color-on-surface); text-decoration-color: var(--md-sys-color-primary); }
.plaza-description :deep(ul) { margin: 0 0 .5rem; padding-left: 1.25rem; list-style: disc; }
.plaza-description :deep(ol) { margin: 0 0 .5rem; padding-left: 1.25rem; list-style: decimal; }
.plaza-description :deep(li) { padding-left: .125rem; }
.plaza-description :deep(li + li) { margin-top: .25rem; }
.plaza-description :deep(li::marker) { color: #976800; font-weight: 700; }
.plaza-description :deep(code) {
  padding: .1em .4em;
  border-radius: .375rem;
  background: var(--theme-fill);
  color: #65460b;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: .85em;
}
.plaza-description :deep(pre) {
  margin: .5rem 0;
  padding: .75rem 1rem;
  overflow-x: auto;
  border-radius: .75rem;
  background: var(--theme-fill);
}
.plaza-description :deep(pre code) { padding: 0; background: transparent; }
.plaza-description :deep(blockquote) { margin: .5rem 0; padding-left: 1rem; color: var(--md-sys-color-on-surface-variant); }
.plaza-description :deep(hr) { margin: .75rem 0; border: 0; border-top: 1px solid var(--theme-line); }
.plaza-description :deep(img) { max-width: 100%; border-radius: .75rem; }
@media (min-width: 640px) {
  .plaza-notice { gap: 1rem; padding: 1.125rem 1.5rem; }
}
</style>
