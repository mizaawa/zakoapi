<template>
  <section class="filters" :aria-label="t('modelPlaza.title')">
    <div class="controls">
      <div class="search-box">
        <Icon name="search" size="md" />
        <input :value="search" type="text" :aria-label="t('modelPlaza.filters.modelLabel')"
          :placeholder="t('modelPlaza.filters.searchPlaceholder')"
          @input="$emit('update:search', ($event.target as HTMLInputElement).value)"
          @keydown.esc="$emit('update:search', '')" />
        <button v-if="search" type="button" :aria-label="t('modelPlaza.filters.clearSearch')" @click="$emit('update:search', '')"><Icon name="x" size="sm" /></button>
      </div>
      <label>
        <span>{{ t('modelPlaza.filters.groupLabel') }}</span>
        <select :value="groupId" :aria-label="t('modelPlaza.filters.groupLabel')" @change="$emit('update:groupId', selection($event))">
          <option value="all">{{ t('modelPlaza.filters.all') }}</option>
          <option v-for="g in groups" :key="g.id" :value="g.id" :disabled="!groupEnabled(g)">{{ g.name }}</option>
        </select>
        <Icon name="chevronDown" size="xs" />
      </label>
      <label v-if="rates.some(rateEnabled)">
        <span>{{ t('modelPlaza.filters.rateLabel') }}</span>
        <select :value="rate" :aria-label="t('modelPlaza.filters.rateLabel')" @change="$emit('update:rate', selection($event))">
          <option value="all">{{ t('modelPlaza.filters.all') }}</option>
          <option v-for="r in rates" :key="r" :value="r" :disabled="!rateEnabled(r)">{{ r }}×</option>
        </select>
        <Icon name="chevronDown" size="xs" />
      </label>
    </div>
    <div class="platforms" role="group" :aria-label="t('modelPlaza.filters.platformLabel')">
      <button v-for="p in ['all', ...platforms]" :key="p" type="button" :disabled="p !== 'all' && !platformEnabled(p)"
        :aria-pressed="platform === p" @click="$emit('update:platform', p)">
        <Icon v-if="p === 'all'" name="grid" size="sm" />
        <PlatformIcon v-else :platform="p as GroupPlatform" size="xs" />
        {{ p === 'all' ? t('modelPlaza.filters.all') : platformLabel(p) }}
      </button>
      <button type="button" class="reset" :disabled="!search && platform === 'all' && groupId === 'all' && rate === 'all'" @click="$emit('reset')">
        <Icon name="refresh" size="xs" />{{ t('common.reset') }}
      </button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { platformLabel } from '@/utils/platformColors'
import type { GroupPlatform } from '@/types'

const props = defineProps<{
  /** 数据中出现的平台(去重排序后)。 */
  platforms: string[]
  /** 全量分组(含平台与生效倍率),三个维度的置灰联动由此推导。 */
  groups: Array<{ id: number; name: string; platform: string; rate: number | null }>
  /** 全量生效倍率去重升序。 */
  rates: number[]
  platform: string
  groupId: number | 'all'
  rate: number | 'all'
  /** 模型名搜索词(纯前端过滤)。 */
  search: string
}>()

defineEmits<{
  reset: []
  'update:platform': [value: string]
  'update:groupId': [value: number | 'all']
  'update:rate': [value: number | 'all']
  'update:search': [value: string]
}>()

const { t } = useI18n()

/**
 * 三个维度互为约束(faceted):某选项可点 ⟺ 在「其他两维」当前选择下仍有分组命中。
 * 「全部」永远可点,作为解除本维约束的出口;可点项组合恒有结果,无需选择修正。
 */
function platformEnabled(p: string): boolean {
  return props.groups.some(
    (g) =>
      g.platform === p &&
      (props.groupId === 'all' || g.id === props.groupId) &&
      (props.rate === 'all' || g.rate === props.rate)
  )
}

function groupEnabled(g: { platform: string; rate: number | null }): boolean {
  return (
    (props.platform === 'all' || g.platform === props.platform) &&
    (props.rate === 'all' || g.rate === props.rate)
  )
}

function rateEnabled(r: number): boolean {
  return props.groups.some(
    (g) =>
      g.rate === r &&
      (props.platform === 'all' || g.platform === props.platform) &&
      (props.groupId === 'all' || g.id === props.groupId)
  )
}

function selection(event: Event): number | 'all' {
  const value = (event.target as HTMLSelectElement).value
  return value === 'all' ? 'all' : Number(value)
}
</script>

<style scoped>
.filters { min-width: 0; padding: 1.15rem; border: 1px solid #94702d30; border-radius: 1.2rem; background: var(--md-sys-color-surface); box-shadow: var(--theme-elevation-1); }
.controls, .platforms, .search-box, label, button { display: flex; align-items: center; }
.controls { gap: .8rem; }
.controls > * { position: relative; border: 1px solid #98712540; background: #fffcf0; border-radius: .8rem; min-height: 2.95rem; min-width: 0; padding-inline: .95rem; gap: .7rem; }
.search-box { flex: 1; }
.controls > :focus-within { border-color: #b18209; box-shadow: 0 0 0 3px #e9b82433; }
.controls :is(input, select) { flex: 1; width: 100%; min-width: 0; font-size: .9rem; color: var(--md-sys-color-on-surface); border: 0; background: none; box-shadow: none; padding: .7rem 0; outline: none; }
.controls label { flex: 0 1 14rem; color: var(--md-sys-color-on-surface-variant); font-size: .82rem; white-space: nowrap; }
.controls label:nth-child(3) { flex-basis: 11rem; }
.controls label :deep(svg) { position: absolute; right: .8rem; pointer-events: none; }
.controls select { appearance: none; cursor: pointer; text-overflow: ellipsis; padding-right: 1.1rem; font-weight: 600; }
.search-box button { padding: .45rem; }
.platforms { flex-wrap: wrap; gap: .5rem; margin-top: .95rem; }
.platforms button { gap: .45rem; border-radius: 2rem; padding: .5rem .9rem; font-size: .85rem; font-weight: 550; transition: background .15s; }
.platforms button:hover:not(:disabled) { background: var(--md-sys-color-surface-container); }
.platforms [aria-pressed=true] { background: var(--md-sys-color-surface-container-high); color: var(--md-sys-color-on-primary); }
.platforms .reset { color: var(--md-sys-color-on-surface-variant); margin-left: auto; }
button:disabled { opacity: .45; cursor: not-allowed; }
@media (max-width: 760px) {
  .filters { padding: .85rem; }
  .controls { flex-wrap: wrap; gap: .55rem; }
  .controls > * { padding-inline: .75rem; }
  .controls :is(input,select) { font-size: 1rem; }
  .search-box { flex-basis: 100%; }
  .controls label, .controls label:nth-child(3) { flex: 1 1 7rem; }
  .platforms { gap: .3rem; }
  .platforms button { padding: .55rem .65rem; }
}
</style>
