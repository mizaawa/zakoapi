<template>
  <button type="button" class="key-group-field select-trigger min-h-11" aria-haspopup="dialog" :aria-expanded="open">
    <span class="kgf-value">
      <template v-if="group">
        <PlatformIcon
          v-if="group.platform" :platform="group.platform" size="sm" class="kgf-glyph" aria-hidden="true"
          :style="{ '--kgf-accent': platformAccentColor(group.platform) }" data-test="key-group-field-glyph"
        />
        <span class="kgf-name" :title="group.name">{{ group.name }}</span>
        <span v-if="group.subscription_type === 'subscription'" class="kgf-pill kgf-tag">{{ t('groups.subscription') }}</span>
        <span class="kgf-pill kgf-rate" data-test="key-group-field-rate">
          <template v-if="customRate">
            <s class="kgf-rate-old">{{ group.rate_multiplier }}x</s>
            <span>{{ userRate }}x</span>
          </template>
          <span v-else>{{ group.rate_multiplier }}x</span>
          <span class="kgf-rate-label">{{ t('admin.groups.rateLabel') }}</span>
        </span>
        <span v-if="peak" class="kgf-pill kgf-peak" :title="t('common.peakRateTooltip', { window: peak })">{{ peak }}</span>
      </template>
      <span v-else class="kgf-placeholder">{{ t('keys.selectGroup') }}</span>
      <span v-if="blocked" class="kgf-pill kgf-blocked">{{ t('common.groupBlocked') }}</span>
    </span>
    <Icon name="chevronDown" size="sm" class="select-icon" aria-hidden="true" />
  </button>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { useAppStore } from '@/stores/app'
import { formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import { platformAccentColor } from '@/utils/platformColors'
import type { Group } from '@/types'

const props = defineProps<{ group?: Group; userRate?: number | null; open: boolean; blocked?: boolean }>()
const { t } = useI18n()
const appStore = useAppStore()

const customRate = computed(() =>
  props.group !== undefined &&
  props.userRate !== null &&
  props.userRate !== undefined &&
  props.userRate !== props.group.rate_multiplier
)

const peak = computed(() => props.group
  ? formatPeakRateWindow(props.group, serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset))
  : '')
</script>

<style scoped>
/* A pill select on the control fill; the group's brand lives only in its glyph. */
.key-group-field {
  border-radius: 999px;
  padding-left: 1rem;
  padding-right: 0.875rem;
}

@media (hover: hover) {
  .key-group-field:hover:not(:disabled, [aria-expanded='true']) { background: var(--theme-fill-hover); }
}

.key-group-field .select-icon { flex-shrink: 0; color: var(--md-sys-color-on-surface-variant); }

.kgf-value {
  display: flex;
  min-width: 0;
  flex: 1 1 auto;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.375rem 0.5rem;
}

/* Brand hue deepened with ink so orange and green glyphs clear 3:1 on the fill. */
.kgf-glyph {
  flex-shrink: 0;
  color: color-mix(in srgb, var(--kgf-accent) 65%, #3f3420);
}

.kgf-name {
  min-width: 0;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 600;
  color: var(--md-sys-color-on-surface);
}

.kgf-placeholder { color: var(--md-sys-color-placeholder); }

/* Pills inside the fill-coloured trigger sit on paper. */
.kgf-pill {
  display: inline-flex;
  flex-shrink: 0;
  align-items: baseline;
  gap: 0.25rem;
  padding: 0.0625rem 0.5rem;
  border-radius: 999px;
  white-space: nowrap;
  font-size: 0.6875rem;
  font-weight: 650;
  line-height: 1.125rem;
  background: var(--md-sys-color-surface);
}

.kgf-rate { font-size: 0.75rem; font-weight: 700; font-variant-numeric: tabular-nums; color: #7e5600; }
.kgf-rate-old { font-weight: 500; color: var(--md-sys-color-on-surface-variant); }
.kgf-rate-label { font-size: 0.6875rem; font-weight: 600; }
.kgf-tag { color: #7e5600; }
.kgf-peak { color: var(--md-sys-color-on-surface-variant); }
.kgf-blocked { color: var(--monitor-down-ink); }
</style>
