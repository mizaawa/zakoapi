<template>
  <div class="catalog">
    <header v-if="!embedded" class="intro">
      <div>
        <h1>{{ t('modelPlaza.title') }}</h1>
        <p>{{ t('modelPlaza.description') }}</p>
      </div>
      <span v-if="!isAuthenticated" class="hint"><Icon name="infoCircle" size="sm" />{{ t('modelPlaza.anonymousHint') }}</span>
    </header>
    <div v-if="descriptionHtml" class="plaza-description" v-html="descriptionHtml"></div>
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
.hint { font-size: .82rem; }
.results { padding: 1.15rem .1rem .75rem; font-size: .85rem; }
button { font-weight: 600; color: var(--md-sys-color-on-primary-container); padding: .5rem .8rem; border-radius: .7rem; }
button:hover, .state button { background: var(--md-sys-color-surface-container); }
.group-list { display: grid; grid-template-columns: minmax(0,1fr); gap: 1rem; }
.state { min-height: 15rem; flex-direction: column; justify-content: center; gap: 1rem; font-size: .93rem; }
.spinner { width: 1.75rem; height: 1.75rem; border: 3px solid var(--md-sys-color-surface-container); border-top-color: #b68100; border-radius: 50%; animation: spin .8s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }
@keyframes arrive { from { opacity: 0; transform: translateY(12px); } }
@media (prefers-reduced-motion: no-preference) { .intro h1 { animation: arrive .55s ease-out backwards; } .intro p { animation: arrive .55s .1s ease-out backwards; } }
.plaza-description { overflow-x: auto; overflow-wrap: anywhere; border-left: 3px solid var(--md-sys-color-primary); margin: 0 0 1.35rem; padding: .7rem 1rem; background: #fff4c77a; border-radius: 0 .7rem .7rem 0; font-size: .9rem; line-height: 1.7; }
.plaza-description :deep(h1),
.plaza-description :deep(h2),
.plaza-description :deep(h3) {
  @apply mb-2 mt-3 font-semibold text-gray-900 first:mt-0 dark:text-white;
}

.plaza-description :deep(p) {
  @apply mb-2 text-gray-700 last:mb-0 dark:text-dark-200;
}

.plaza-description :deep(a) {
  @apply text-primary-700 underline underline-offset-4 hover:text-primary-800 dark:text-primary-300;
}

.plaza-description :deep(ul) {
  @apply mb-2 list-disc pl-5;
}

.plaza-description :deep(ol) {
  @apply mb-2 list-decimal pl-5;
}

.plaza-description :deep(li) {
  @apply mb-0.5 text-gray-700 dark:text-dark-200;
}

.plaza-description :deep(code) {
  @apply rounded bg-gray-100 px-1.5 py-0.5 font-mono text-xs dark:bg-dark-800;
}

.plaza-description :deep(blockquote) {
  @apply my-2 border-l-4 border-primary-300 pl-3 text-gray-600 dark:border-dark-600 dark:text-dark-300;
}
</style>
