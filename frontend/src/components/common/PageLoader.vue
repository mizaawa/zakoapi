<template>
  <div class="page-loader" :class="{ 'is-compact': compact, 'is-delayed': delayed }" role="status" aria-live="polite">
    <span class="page-loader-mark" aria-hidden="true">
      <span class="page-loader-ring"></span>
      <span class="page-loader-core"></span>
    </span>
    <span class="page-loader-label">{{ label || t('common.loading') }}</span>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

defineProps<{
  label?: string
  /** Smaller variant for in-card loading states. */
  compact?: boolean
  /** Avoid flashing the indicator for fast reads; no JS timer or extra request. */
  delayed?: boolean
}>()

const { t } = useI18n()
</script>

<style scoped>
.page-loader {
  display: inline-flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.75rem 1.125rem 0.75rem 0.875rem;
  border-radius: 999px;
  background: var(--md-sys-color-surface);
  box-shadow: var(--theme-elevation-2);
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--md-sys-color-on-surface-variant);
  animation: page-loader-in 220ms var(--theme-ease-out) both;
}

.page-loader.is-delayed {
  animation-delay: 250ms;
}

/* In-card variant: a quiet fill pill that sits inside a panel. */
.page-loader.is-compact {
  gap: 0.5rem;
  padding: 0.3125rem 0.75rem 0.3125rem 0.4375rem;
  box-shadow: none;
  background: var(--theme-fill);
  font-size: 0.75rem;
}

.page-loader-mark {
  position: relative;
  display: inline-flex;
  width: 1.75rem;
  height: 1.75rem;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
}

.is-compact .page-loader-mark {
  width: 1.25rem;
  height: 1.25rem;
}

/* An ink arc sweeping round the shared pale track, with a small gold core. */
.page-loader-ring {
  position: absolute;
  inset: 0;
  border-radius: 999px;
  background:
    conic-gradient(from 0deg, rgb(63 52 32 / 0) 0deg, rgb(63 52 32 / 0.55) 200deg, var(--theme-spinner-arc) 330deg, rgb(63 52 32 / 0) 360deg),
    var(--theme-spinner-track);
  -webkit-mask: radial-gradient(farthest-side, transparent calc(100% - 3px), #000 calc(100% - 3px));
  mask: radial-gradient(farthest-side, transparent calc(100% - 3px), #000 calc(100% - 3px));
  animation: page-loader-spin 0.9s linear infinite;
}

.page-loader-core {
  width: 0.4375rem;
  height: 0.4375rem;
  border-radius: 999px;
  background: var(--md-sys-color-primary);
  animation: page-loader-pulse 1.2s ease-in-out infinite;
}

.is-compact .page-loader-core {
  width: 0.3125rem;
  height: 0.3125rem;
}

@keyframes page-loader-spin {
  to {
    transform: rotate(360deg);
  }
}

@keyframes page-loader-pulse {
  0%,
  100% {
    transform: scale(0.75);
    opacity: 0.6;
  }
  50% {
    transform: scale(1.15);
    opacity: 1;
  }
}

@keyframes page-loader-in {
  from {
    opacity: 0;
    transform: translateY(6px) scale(0.98);
  }
}

/* Reduced motion: keep the fade and the spinning ring (it shows state), drop
 * the slide and the pulsing core. */
@media (prefers-reduced-motion: reduce) {
  .page-loader {
    animation-name: page-loader-fade;
  }

  .page-loader-core {
    animation: none;
  }
}

@keyframes page-loader-fade {
  from {
    opacity: 0;
  }
}
</style>
