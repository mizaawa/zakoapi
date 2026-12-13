<template>
  <section class="filters" :aria-label="t('modelPlaza.title')">
    <div class="controls">
      <div class="search-box">
        <Icon name="search" size="md" />
        <input
          :value="search" type="text" :aria-label="t('modelPlaza.filters.modelLabel')"
          :placeholder="t('modelPlaza.filters.searchPlaceholder')"
          @input="$emit('update:search', ($event.target as HTMLInputElement).value)"
          @keydown.esc="$emit('update:search', '')"
        />
        <button v-if="search" type="button" :aria-label="t('modelPlaza.filters.clearSearch')" @click="$emit('update:search', '')">
          <Icon name="x" size="sm" />
        </button>
      </div>
      <Select
        class="picker group-picker" dropdown-class="plaza-menu plaza-menu-groups"
        :dropdown-min-width="320" :model-value="groupId" :options="groupChoices"
        :aria-label="`${t('modelPlaza.filters.groupLabel')}: ${groupName}`"
        :search-placeholder="t('modelPlaza.filters.searchGroup')"
        @update:model-value="onSelection('groupId', $event)"
      >
        <template #selected>
          <span class="current">
            <Icon name="cube" size="sm" />
            <span class="field-label">{{ t('modelPlaza.filters.groupLabel') }}</span>
            <strong :title="groupName">{{ groupName }}</strong>
          </span>
        </template>
        <template #option="{ option, selected }">
          <PlazaPlatformMark :platform="option.platform" />
          <span class="option-name">
            <strong>{{ option.label }}</strong>
            <small v-if="option.description">{{ option.description }}</small>
          </span>
          <span v-if="option.rate != null" class="factor">{{ option.rate }}×</span>
          <span class="check" :class="{ checked: selected }"><Icon v-if="selected" name="check" size="xs" :stroke-width="3" /></span>
        </template>
      </Select>
      <Select
        v-if="showRates"
        class="picker rate-picker" dropdown-class="plaza-menu plaza-menu-rates"
        :dropdown-min-width="236" :model-value="rate" :options="rateChoices"
        :aria-label="`${t('modelPlaza.filters.rateLabel')}: ${rate === 'all' ? allLabel : `${rate}×`}`"
        :searchable="false" @update:model-value="onSelection('rate', $event)"
      >
        <template #selected="{ option }">
          <span class="current">
            <svg viewBox="0 0 20 20" width="17" height="17" fill="none" stroke="currentColor" stroke-width="1.65" aria-hidden="true">
              <path d="M4 16 16 4" stroke-linecap="round" /><circle cx="5.5" cy="5.5" r="2.3" /><circle cx="14.5" cy="14.5" r="2.3" />
            </svg>
            <span class="field-label">{{ t('modelPlaza.filters.rateLabel') }}</span>
            <strong>{{ option?.label }}</strong>
          </span>
        </template>
        <template #option="{ option, selected }">
          <strong class="rate-label">{{ option.label }}</strong>
          <small v-if="option.count != null">{{ t('modelPlaza.filters.groupCount', option.count) }}</small>
          <span class="check" :class="{ checked: selected }"><Icon v-if="selected" name="check" size="xs" :stroke-width="3" /></span>
        </template>
      </Select>
    </div>
    <div class="platform-row">
      <span class="platform-caption">{{ t('modelPlaza.filters.platformLabel') }}</span>
      <div class="platforms" role="group" :aria-label="t('modelPlaza.filters.platformLabel')">
        <button
          v-for="p in ['all', ...platforms]" :key="p" type="button" :data-filter="p"
          :disabled="p !== 'all' && !platformEnabled(p)" :aria-pressed="platform === p"
          @click="$emit('update:platform', p)"
        >
          <PlazaPlatformMark :platform="p" />
          <span>{{ p === 'all' ? allLabel : displayPlatform(p) }}</span>
        </button>
      </div>
      <button type="button" class="reset" :disabled="!search && platform === 'all' && groupId === 'all' && rate === 'all'" @click="$emit('reset')">
        <Icon name="refresh" size="sm" />{{ t('common.reset') }}
      </button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import Select from '@/components/common/Select.vue'
import { platformLabel } from '@/utils/platformColors'
import PlazaPlatformMark from './PlazaPlatformMark.vue'

const props = defineProps<{
  platforms: string[]
  groups: Array<{ id: number; name: string; platform: string; rate: number | null }>
  rates: number[]
  platform: string
  groupId: number | 'all'
  rate: number | 'all'
  search: string
}>()

const emit = defineEmits<{
  reset: []
  'update:platform': [value: string]
  'update:groupId': [value: number | 'all']
  'update:rate': [value: number | 'all']
  'update:search': [value: string]
}>()

const { t } = useI18n()
const allLabel = computed(() => t('modelPlaza.filters.all'))
const groupName = computed(() => props.groups.find(g => g.id === props.groupId)?.name ?? allLabel.value)

function displayPlatform(platform: string) {
  // Older deployments label both custom and composite groups as Custom.
  return platform === 'composite' && props.platforms.includes('custom')
    ? t('modelPlaza.filters.combined') : platformLabel(platform)
}

const groupChoices = computed(() => [
  { value: 'all', label: allLabel.value, platform: 'all' },
  ...props.groups.map(g => ({
    value: g.id, label: g.name, platform: g.platform, description: displayPlatform(g.platform), rate: g.rate,
    disabled: (props.platform !== 'all' && props.platform !== g.platform) || (props.rate !== 'all' && props.rate !== g.rate)
  }))
])

// Effective rates include personal overrides. Workbench groups have no token multiplier.
const rateChoices = computed(() => {
  const counts = new Map<number, number>()
  for (const g of props.groups) {
    if (g.rate == null || (props.platform !== 'all' && props.platform !== g.platform) ||
        (props.groupId !== 'all' && props.groupId !== g.id)) continue
    counts.set(g.rate, (counts.get(g.rate) ?? 0) + 1)
  }
  return [
    { value: 'all', label: allLabel.value, disabled: false },
    ...props.rates.map(value => ({ value, label: `${value}×`, count: counts.get(value) ?? 0, disabled: !counts.has(value) }))
  ]
})

const showRates = computed(() => props.rate !== 'all' || rateChoices.value.some(c => c.value !== 'all' && !c.disabled))

function platformEnabled(platform: string): boolean {
  return props.groups.some(g => g.platform === platform &&
    (props.groupId === 'all' || g.id === props.groupId) && (props.rate === 'all' || g.rate === props.rate))
}

function onSelection(field: 'groupId' | 'rate', value: unknown) {
  if (value !== 'all' && typeof value !== 'number') return
  if (field === 'groupId') emit('update:groupId', value)
  else emit('update:rate', value)
}
</script>

<style scoped>
.filters {
  min-width: 0;
  padding: 1.15rem 1.25rem;
  border: 1px solid #94702d30;
  border-radius: 1.25rem;
  background: var(--md-sys-color-surface);
  box-shadow: var(--theme-elevation-1);
  container-type: inline-size;
}
.controls, .platform-row, .platforms, .current, .search-box, button { display: flex; align-items: center; }
.controls { gap: .75rem; }
.search-box, .picker :deep(.select-trigger) {
  min-height: 3rem;
  padding: 0 .95rem;
  gap: .65rem;
  background: #fffcf1;
  border: 1px solid #98712540;
  border-radius: .85rem;
  color: var(--md-sys-color-on-surface-variant);
  transition: background .16s, border-color .16s, box-shadow .16s;
}
.search-box { flex: 1; min-width: 0; }
.search-box input {
  flex: 1; min-width: 0; font-size: .92rem; color: var(--md-sys-color-on-surface);
  border: 0; background: none; box-shadow: none; padding: .7rem 0; outline: none;
}
.search-box button { padding: .4rem; }
.picker { min-width: 0; flex: 0 1 16rem; }
.rate-picker { flex-basis: 12rem; }
.picker :deep(.select-trigger:hover), .search-box:hover { background: #fff9dd; border-color: #c3a34f; }
.picker :deep(.select-trigger[aria-expanded=true]), .picker :deep(.select-trigger:focus-visible), .search-box:focus-within {
  background: #fffef9; border-color: #ba8a12; box-shadow: 0 0 0 3px #e9b82430; outline: none;
}
.current { gap: .55rem; }
.current :deep(svg), .field-label { flex: none; }
.field-label, .platform-caption { font-size: .82rem; font-weight: 500; color: var(--md-sys-color-on-surface-variant); }
.current strong { font-size: .92rem; font-weight: 650; overflow: hidden; text-overflow: ellipsis; color: var(--md-sys-color-on-surface); }
.platform-row { gap: 1rem; margin-top: 1.05rem; padding-top: 1.05rem; border-top: 1px solid #96763121; }
.platforms { flex-wrap: wrap; gap: .55rem; flex: 1; min-width: 0; }
.platforms button {
  gap: .55rem;
  padding: .38rem .95rem .38rem .42rem;
  min-height: 2.75rem;
  border: 1px solid #997c3830;
  border-radius: .85rem;
  background: #fff;
  color: var(--md-sys-color-on-surface);
  font-size: .89rem;
  font-weight: 620;
  transition: border-color .16s, background .16s, box-shadow .16s;
}
.platforms button span:last-child { overflow-wrap: anywhere; text-align: left; }
.platforms button[aria-pressed=true] {
  background: var(--md-sys-color-on-surface);
  border-color: var(--md-sys-color-on-surface);
  color: var(--md-sys-color-surface);
  box-shadow: 0 4px 9px -5px #49300575;
}
.platforms [aria-pressed=true] .platform-mark { background: var(--md-sys-color-surface); }
.platforms [data-filter=all][aria-pressed=true] .platform-mark { background: var(--md-sys-color-primary); color: var(--md-sys-color-on-primary); }
.platforms button:disabled { opacity: .43; filter: grayscale(.7); cursor: not-allowed; }
.reset { flex: none; gap: .4rem; border-radius: .65rem; padding: .6rem .7rem; font-size: .84rem; color: #72521b; }
.reset:disabled { opacity: .5; cursor: not-allowed; }
@media (hover: hover) {
  .platforms button:not(:disabled,[aria-pressed=true]):hover, .reset:not(:disabled):hover { background: #fff5ca; border-color: #dfbd5b; }
}
.option-name { display: grid; flex: 1; min-width: 0; line-height: 1.35; gap: .12rem; overflow-wrap: anywhere; }
.option-name strong, .rate-label { font-weight: 600; }
.rate-label { flex: 1; font-variant-numeric: tabular-nums; }
.factor { padding: .14rem .52rem; border-radius: .6rem; background: #f6efd9; font-size: .79rem; font-variant-numeric: tabular-nums; font-weight: 600; }
small { color: var(--md-sys-color-on-surface-variant); font-size: .75rem; }
.check { flex: none; display: grid; place-items: center; height: 1.2rem; width: 1.2rem; border-radius: 50%; }
.checked { color: #fff; background: #705112; }
/* Balance dense catalogs rather than stranding a single platform on its own row. */
@container (min-width: 1030px) {
  .platforms:has(button:nth-child(7)) { gap: .42rem; }
  .platforms:has(button:nth-child(7)) button { gap: .4rem; padding-right: .72rem; font-size: .84rem; }
}
@container (min-width: 610px) and (max-width: 1029px) {
  .platforms:has(button:nth-child(7)) { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); }
  .platforms:has(button:nth-child(7)) button { gap: .36rem; font-size: .81rem; padding-right: .35rem; }
}
@container (min-width: 491px) and (max-width: 609px) {
  .platforms { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); }
}
@container (max-width: 810px) {
  .controls { display: grid; grid-template-columns: minmax(0, 1.15fr) minmax(0, 1fr); gap: .6rem; }
  .search-box, .group-picker:last-child { grid-column: 1 / -1; }
  .search-box input { font-size: 1rem; }
  .picker :deep(.select-trigger) { padding-inline: .72rem; gap: .35rem; }
  .current { gap: .42rem; }
  .platform-row { display: grid; grid-template-columns: 1fr auto; gap: .55rem; padding-top: .55rem; margin-top: .85rem; }
  .reset { grid-column: 2; grid-row: 1; padding: .38rem .25rem; }
  .platforms { grid-column: 1 / -1; }
}
@container (max-width: 490px) {
  .platforms { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: .45rem; }
  .platforms button { font-size: .82rem; gap: .4rem; padding-right: .38rem; }
  .platforms button:first-child:nth-last-child(odd) { grid-column: 1 / -1; justify-content: center; }
}
@container (max-width: 330px) {
  .current :deep(svg) { display: none; }
  .picker :deep(.select-trigger) { padding-inline: .5rem; }
  .platforms button { --mark-size: 1.55rem; font-size: .76rem; padding-left: .3rem; }
}
@media (max-width: 520px) { .filters { padding: .85rem; } }
</style>

<style>
/* The shared Select teleports its menu to body. Only skin the plaza instances. */
.plaza-menu.select-dropdown-portal {
  --select-hover: #fff6d8;
  --select-focus: #b6820d;
  border: 1px solid #b08a3845;
  border-radius: 1rem;
  background: var(--md-sys-color-surface);
  box-shadow: 0 16px 40px -12px #4d371738, 0 2px 6px #4d371710;
}
.plaza-menu-groups.select-dropdown-portal { width: 21.5rem; }
.plaza-menu-rates.select-dropdown-portal { width: 15rem; }
.plaza-menu.select-dropdown-portal .select-options { padding: .4rem; scrollbar-width: thin; scrollbar-color: #d5c493 transparent; }
.plaza-menu.select-dropdown-portal .select-search {
  margin: .55rem .55rem .1rem; padding: .65rem .75rem; border-radius: .7rem;
  background: #f9f5e8; border: 1px solid #94702d26;
}
.plaza-menu.select-dropdown-portal .select-option { border-radius: .7rem; min-height: 2.8rem; padding: .52rem .65rem; gap: .65rem; }
.plaza-menu.select-dropdown-portal [aria-selected=true] { background: var(--md-sys-color-surface-container); }
.plaza-menu.select-dropdown-portal [aria-disabled=true] { opacity: .46; filter: grayscale(.7); }
@media (prefers-reduced-motion: reduce) {
  .plaza-menu.select-dropdown-portal { transition: none; }
}
</style>
