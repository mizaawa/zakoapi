<template>
  <section
    class="plaza-group"
    :class="{ 'is-expanded': expanded }"
  >
    <!-- 分组摘要:价格明细默认收起,原生 button 同时支持鼠标与键盘操作。 -->
    <header>
      <button
        type="button"
        data-testid="group-toggle"
        class="plaza-group-toggle"
        :aria-expanded="expanded"
        :aria-controls="expanded ? pricingDetailsId : undefined"
        :aria-label="pricingToggleLabel"
        :title="pricingActionLabel"
        @click="toggleExpanded"
      >
        <span class="plaza-group-icon" aria-hidden="true">
          <PlatformIcon :platform="group.platform as GroupPlatform" size="md" />
        </span>

        <span class="plaza-group-main">
          <span class="plaza-group-titlebar">
            <span class="plaza-group-name">{{ group.name }}</span>
            <span v-if="fastRateEnabled && !mediaGroup" class="plaza-badge plaza-badge-fast" :title="fastRateNote">
              Fast ×{{ group.fast_rate_multiplier ?? 2 }}
            </span>
            <span v-if="fastRateEnabled && !mediaGroup" class="plaza-badge plaza-badge-fast" :title="ultraRateNote">
              UltraFast ×{{ group.ultrafast_rate_multiplier ?? 8 }}
            </span>
            <span
              v-if="group.is_exclusive"
              class="plaza-badge plaza-badge-exclusive"
            >
              <Icon name="shield" size="xs" class="h-3 w-3" />
              {{ t('modelPlaza.badges.exclusive') }}
            </span>
            <span
              v-if="group.subscription_type === 'subscription'"
              class="plaza-badge plaza-badge-subscription"
            >
              {{ t('modelPlaza.badges.subscription') }}
            </span>
          </span>
          <span v-if="group.description" class="plaza-group-description">
            {{ group.description }}
          </span>
          <span class="plaza-group-meta">
            <span class="inline-flex items-center gap-1">
              <Icon name="cube" size="xs" class="h-3.5 w-3.5" />
              {{ t('modelPlaza.detail.modelCount', { count: group.models.length }) }}
            </span>
            <span
              v-if="peakNote && !mediaGroup"
              class="inline-flex items-center gap-1 text-amber-700"
            >
              <Icon name="clock" size="xs" class="h-3 w-3" />
              {{ peakNote }}
            </span>
            <span v-if="fastRateEnabled && !mediaGroup" class="plaza-fast-note">
              {{ fastRateNote }}
            </span>
            <span v-if="fastRateEnabled && !mediaGroup" class="plaza-fast-note">{{ ultraRateNote }}</span>
            <span v-if="forcedSpeed && !mediaGroup" class="plaza-fast-note">{{ t(fastRateEnabled ? 'modelPlaza.detail.forcedSpeedNote' : 'modelPlaza.detail.forcedSpeedStandardNote', { speed: forcedSpeed }) }}</span>
          </span>
          <!-- 收起时先露出前几个模型,不用展开也知道这个分组里有什么。 -->
          <span v-if="!expanded && previewModels.length > 0" class="plaza-group-preview">
            <span v-for="model in previewModels" :key="`${model.platform}:${model.name}`" class="plaza-model-chip">
              {{ model.name }}
            </span>
            <span v-if="hiddenModelCount > 0" class="plaza-model-more">
              {{ t('modelPlaza.detail.moreModels', { count: hiddenModelCount }) }}
            </span>
          </span>
        </span>

        <span class="plaza-group-side">
          <span v-if="!mediaGroup" class="plaza-rate" :title="t('modelPlaza.detail.effectiveRate')">
            <span v-if="hasCustomRate" class="plaza-rate-list">{{ group.rate_multiplier }}x</span>
            <span class="plaza-rate-value">{{ effectiveRate }}x</span>
          </span>
          <span class="plaza-group-action">
            <span class="hidden sm:inline">{{ pricingActionLabel }}</span>
            <Icon :name="expanded ? 'chevronUp' : 'chevronDown'" size="sm" aria-hidden="true" />
          </span>
        </span>
      </button>
    </header>

    <!-- 价格明细仅在用户展开后渲染,避免收起态占用长表格空间。 -->
    <div v-if="expanded" :id="pricingDetailsId" class="plaza-group-details" data-testid="group-pricing-details">
      <PlazaModelPricingTable
        v-if="group.models.length > 0"
        :models="group.models"
        :media-group="mediaGroup"
        :platform="group.platform"
        :rate-multiplier="group.rate_multiplier"
        :user-rate-multiplier="group.user_rate_multiplier ?? null"
        :image-rate-independent="group.image_rate_independent"
        :image-rate-multiplier="group.image_rate_multiplier"
        :video-rate-independent="group.video_rate_independent"
        :video-rate-multiplier="group.video_rate_multiplier"
      />
      <p v-else class="px-5 py-4 text-center text-sm text-gray-500 dark:text-dark-500">
        {{ t('modelPlaza.detail.noModels') }}
      </p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import PlazaModelPricingTable from './PlazaModelPricingTable.vue'
import type { ModelPlazaGroup } from '@/api/modelPlaza'
import type { GroupPlatform } from '@/types'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import { useAppStore } from '@/stores/app'

const props = withDefaults(defineProps<{
  group: ModelPlazaGroup
  open?: boolean
}>(), { open: undefined })
const emit = defineEmits<{ toggle: [open: boolean] }>()

// 收起态最多预览的模型数量
const PREVIEW_MODEL_LIMIT = 6

const { t } = useI18n()
const appStore = useAppStore()
const localOpen = ref(false)
const expanded = computed(() => props.open ?? localOpen.value)

const pricingDetailsId = computed(() => `model-plaza-group-${props.group.id}-pricing`)
const pricingActionLabel = computed(() =>
  expanded.value ? t('modelPlaza.detail.collapsePricing') : t('modelPlaza.detail.expandPricing')
)
const pricingToggleLabel = computed(() =>
  props.group.name ? `${props.group.name}: ${pricingActionLabel.value}` : pricingActionLabel.value
)

const mediaGroup = computed(() => !!(props.group.image_workbench_enabled || props.group.video_workbench_enabled))
const effectiveRate = computed(() => props.group.user_rate_multiplier ?? props.group.rate_multiplier)
const hasCustomRate = computed(
  () => props.group.user_rate_multiplier != null && props.group.user_rate_multiplier !== props.group.rate_multiplier
)
const fastRateEnabled = computed(() => props.group.platform === 'openai' && props.group.fast_rate_enabled)
const forcedSpeed = computed(() => props.group.platform !== 'openai' ? null :
  ({ fast: 'Fast', ultrafast: 'UltraFast', off: null })[props.group.forced_fast_mode ?? 'off'])
const ultraRateNote = computed(() => t('modelPlaza.detail.ultraRateNote', {
  multiplier: props.group.ultrafast_rate_multiplier ?? 8
}))
const fastRateNote = computed(() => t('modelPlaza.detail.fastRateNote', {
  multiplier: props.group.fast_rate_multiplier ?? 2
}))

const previewModels = computed(() => props.group.models.slice(0, PREVIEW_MODEL_LIMIT))
const hiddenModelCount = computed(() => Math.max(props.group.models.length - PREVIEW_MODEL_LIMIT, 0))

function toggleExpanded() {
  const next = !expanded.value
  localOpen.value = next
  emit('toggle', next)
}

const peakNote = computed(() => {
  if (!hasPeakRate(props.group)) return ''
  const window = formatPeakRateWindow(
    props.group,
    serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset)
  )
  return t('modelPlaza.detail.peakNote', {
    window,
    multiplier: props.group.peak_rate_multiplier
  })
})
</script>

<style scoped>
.plaza-group { overflow: hidden; background: var(--md-sys-color-surface); border: 1px solid #91712b30; border-radius: 1.15rem; transition: border-color .2s, box-shadow .2s; }
.plaza-group:hover, .is-expanded { border-color: #b88e315e; box-shadow: var(--theme-elevation-1); }
.plaza-group-toggle { display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: start; gap: 1.05rem; padding: 1.3rem 1.4rem; text-align: left; width: 100%; color: var(--md-sys-color-on-surface); }
.plaza-group-toggle:focus-visible { outline-offset: -3px; }
.plaza-group-icon { width: 2.85rem; height: 2.85rem; border-radius: .9rem; background: #fbf6e2; border: 1px solid #77581f1f; display: grid; place-items: center; }
.plaza-group-main { display: grid; gap: .5rem; min-width: 0; overflow-wrap: anywhere; }
.plaza-group-titlebar, .plaza-group-meta, .plaza-group-preview, .plaza-group-side, .plaza-group-action, .plaza-rate, .plaza-badge { display: flex; flex-wrap: wrap; align-items: center; gap: .45rem; }
.plaza-group-name { font-size: 1.08rem; font-weight: 700; }
.plaza-badge { font-size: .72rem; font-weight: 600; border-radius: .42rem; padding: .16rem .47rem; }
.plaza-badge-fast { background: #e6f3e9; color: #34614e; }
.plaza-badge-exclusive { background: #f2ebff; color: #715094; }
.plaza-badge-subscription { background: #eaf0ff; color: #465f9d; }
.plaza-group-description { font-size: .88rem; line-height: 1.6; white-space: pre-line; }
.plaza-group-meta, .plaza-group-description, .plaza-group-action, .plaza-model-more { color: var(--md-sys-color-on-surface-variant); }
.plaza-group-meta { font-size: .78rem; column-gap: 1rem; }
.plaza-group-preview { padding-top: .25rem; font-size: .78rem; }
.plaza-model-chip { font-family: ui-monospace, monospace; border: 1px solid #7456261a; padding: .24rem .5rem; border-radius: .45rem; background: #f9f6ed; max-width: 100%; }
.plaza-group-side { justify-content: flex-end; gap: .85rem; }
.plaza-rate { font-size: .84rem; font-weight: 650; }
.plaza-rate-value { background: var(--md-sys-color-surface-container); color: #76530a; padding: .3rem .75rem; border-radius: 5rem; }
.plaza-rate-list { font-size: .8rem; color: #807559; text-decoration: line-through; }
.plaza-group-action { font-size: .8rem; padding: .35rem; font-weight: 550; }
.plaza-group-details { border-top: 1px solid #91712b27; }
@media (max-width: 760px) {
  .plaza-group-toggle { grid-template-columns: minmax(0, 1fr) auto; gap: .7rem; padding: 1.1rem; }
  .plaza-group-icon { display: none; }
  .plaza-group-side { gap: .2rem; }
  .plaza-group-main { display: contents; }
  .plaza-group-titlebar { grid-column: 1; grid-row: 1; }
  .plaza-group-side { grid-column: 2; grid-row: 1; }
  .plaza-group-description, .plaza-group-meta, .plaza-group-preview { grid-column: 1 / -1; }
  .plaza-group-action span { display: none; }
  .plaza-group-preview { font-size: .73rem; }
}
</style>
