<template>
  <Teleport to="body">
    <!-- The region stays mounted so new messages are announced; errors interrupt. -->
    <section class="toast-viewport" :aria-label="t('common.notifications')">
      <TransitionGroup
        tag="div"
        name="toast"
        class="toast-stack"
        aria-live="polite"
        aria-relevant="additions"
        @before-leave="lockHeight"
      >
        <div
          v-for="toast in toasts"
          :key="toast.id"
          :class="['toast-card', `toast-tone-${toneOf(toast.type)}`, { 'is-paused': toast.paused }]"
          :role="toast.type === 'error' ? 'alert' : undefined"
          data-testid="toast"
          @mouseenter="appStore.pauseToast(toast.id)"
          @mouseleave="appStore.resumeToast(toast.id)"
          @focusin="appStore.pauseToast(toast.id)"
          @focusout="appStore.resumeToast(toast.id)"
          @keydown.esc="removeToast(toast.id)"
        >
          <span class="toast-icon" aria-hidden="true">
            <svg v-if="toneOf(toast.type) === 'success'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round">
              <path class="toast-check" d="M6.5 12.5l3.75 3.75L17.5 8.5" pathLength="1" />
            </svg>
            <Icon v-else :name="iconOf(toast.type)" size="md" :stroke-width="2" />
          </span>

          <div class="toast-body">
            <p v-if="toast.title" class="toast-title">{{ toast.title }}</p>
            <p :class="toast.title ? 'toast-message-muted' : 'toast-message'">{{ toast.message }}</p>
          </div>

          <button
            type="button"
            class="toast-close"
            :aria-label="t('common.close')"
            @click="removeToast(toast.id)"
          >
            <Icon name="x" size="sm" />
          </button>

          <!-- Time left before it closes on its own; pauses while hovered or focused. -->
          <span v-if="toast.duration" class="toast-progress-track" aria-hidden="true">
            <span
              class="toast-progress"
              :style="{ animationDuration: `${toast.duration}ms` }"
            ></span>
          </span>
        </div>
      </TransitionGroup>
    </section>
  </Teleport>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'
import type { ToastType } from '@/types'

const appStore = useAppStore()
const { t } = useI18n()

const toasts = computed(() => appStore.toasts)

const TONES: ToastType[] = ['success', 'error', 'warning', 'info']
const toneOf = (type: string): ToastType => (TONES.includes(type as ToastType) ? (type as ToastType) : 'info')

const iconOf = (type: string): 'xCircle' | 'exclamationTriangle' | 'infoCircle' => {
  switch (toneOf(type)) {
    case 'error':
      return 'xCircle'
    case 'warning':
      return 'exclamationTriangle'
    default:
      return 'infoCircle'
  }
}

const removeToast = (id: string) => {
  appStore.hideToast(id)
}

// Pin the current height so a dismissed card can collapse smoothly instead of
// leaving a hole that snaps shut.
const lockHeight = (el: Element) => {
  const node = el as HTMLElement
  node.style.maxHeight = `${node.offsetHeight}px`
}
</script>


<style scoped>
/* Phones: a full-width sheet under the status bar. Wider screens: a stack in
 * the top-right corner. Cards are paper on a warm drop, with no outline. */
.toast-viewport {
  position: fixed;
  top: max(0.75rem, calc(env(safe-area-inset-top) + 0.5rem));
  right: 0.75rem;
  left: 0.75rem;
  z-index: 9999;
  pointer-events: none;
}

.toast-stack {
  display: flex;
  flex-direction: column;
  align-items: stretch;
}

.toast-card {
  --toast-accent: #e9b824;
  --toast-ink: #7e5600;
  --toast-wash: #f6efd8;
  position: relative;
  display: flex;
  width: 100%;
  align-items: flex-start;
  gap: 0.75rem;
  overflow: hidden;
  margin-bottom: 0.5rem;
  padding: 0.75rem 0.625rem 0.875rem 0.75rem;
  border-radius: 1rem;
  background: #fffef8;
  color: var(--md-sys-color-on-surface);
  pointer-events: auto;
  box-shadow:
    0 2px 6px rgb(86 52 6 / 0.06),
    0 18px 40px -20px rgb(86 52 6 / 0.38);
}

.toast-tone-success {
  --toast-accent: #5c9865;
  --toast-ink: #386344;
  --toast-wash: #e4f0df;
}

.toast-tone-error {
  --toast-accent: #c73545;
  --toast-ink: #a1202f;
  --toast-wash: #fde4e4;
}

.toast-tone-warning {
  --toast-accent: #d48a06;
  --toast-ink: #8a5300;
  --toast-wash: #fdf0cf;
}

.toast-tone-info {
  --toast-accent: #e9b824;
  --toast-ink: #7e5600;
  --toast-wash: #f6efd8;
}

.toast-icon {
  display: inline-flex;
  width: 2rem;
  height: 2rem;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  background: var(--toast-wash);
  color: var(--toast-ink);
}

.toast-icon svg {
  width: 1.0625rem;
  height: 1.0625rem;
}

.toast-body {
  min-width: 0;
  flex: 1;
  padding-top: 0.3125rem;
}

.toast-title {
  font-size: 0.875rem;
  font-weight: 600;
  line-height: 1.25rem;
  color: var(--md-sys-color-on-surface);
}

/* A message without a title is the toast's only line, so it keeps the ink. */
.toast-message {
  font-size: 0.875rem;
  font-weight: 500;
  line-height: 1.375rem;
  overflow-wrap: anywhere;
  color: var(--md-sys-color-on-surface);
}

.toast-message-muted {
  margin-top: 0.125rem;
  font-size: 0.8125rem;
  line-height: 1.25rem;
  overflow-wrap: anywhere;
  color: #6b6045;
}

.toast-close {
  display: inline-flex;
  width: 1.75rem;
  height: 1.75rem;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  margin-top: 0.125rem;
  border-radius: 999px;
  background: transparent;
  color: #6b6045;
  transition: background-color 150ms ease, color 150ms ease;
}

.toast-close:hover {
  background: var(--theme-fill);
  color: var(--md-sys-color-on-surface);
}

.toast-close:focus-visible {
  outline: 2px solid var(--control-focus);
  outline-offset: 1px;
  background: var(--theme-fill);
  color: var(--md-sys-color-on-surface);
}

/* Time left before it closes on its own; pauses while hovered or focused. */
.toast-progress-track {
  position: absolute;
  right: 0;
  bottom: 0;
  left: 0;
  height: 2px;
}

.toast-progress {
  display: block;
  height: 100%;
  background: var(--toast-accent);
  opacity: 0.45;
  transform-origin: left center;
  animation-name: toast-progress-shrink;
  animation-timing-function: linear;
  animation-fill-mode: forwards;
}

.toast-card.is-paused .toast-progress {
  animation-play-state: paused;
}

@keyframes toast-progress-shrink {
  from { transform: scaleX(1); }
  to { transform: scaleX(0); }
}

/* Success draws its tick once the card has landed. */
.toast-check {
  stroke-dasharray: 1;
  stroke-dashoffset: 1;
  animation: toast-check-draw 320ms 140ms cubic-bezier(0.65, 0, 0.35, 1) forwards;
}

@keyframes toast-check-draw {
  to { stroke-dashoffset: 0; }
}

/* Enter: fade in while sliding down 10px. Leave: fade out, then the stack
 * closes the gap. */
.toast-enter-active {
  transition:
    opacity 220ms ease-out,
    transform 220ms var(--theme-ease-out);
}

.toast-leave-active {
  transition:
    opacity 180ms ease-in,
    max-height 220ms var(--theme-ease-out) 120ms,
    margin-bottom 220ms var(--theme-ease-out) 120ms,
    padding 220ms var(--theme-ease-out) 120ms;
}

.toast-enter-from {
  opacity: 0;
  transform: translateY(-10px);
}

.toast-leave-to {
  max-height: 0 !important;
  margin-bottom: 0;
  padding-top: 0;
  padding-bottom: 0;
  opacity: 0;
}

.toast-move {
  transition: transform 240ms var(--theme-ease-out);
}

@media (min-width: 640px) {
  .toast-viewport {
    top: 1rem;
    right: 1rem;
    left: auto;
    width: 22rem;
  }

  .toast-card {
    border-radius: 1.125rem;
  }
}

/* Reduced motion keeps the fades and shortens the slide to 4px. The countdown
 * line keeps running because it shows how long the toast stays. */
@media (prefers-reduced-motion: reduce) {
  .toast-enter-active {
    transition:
      opacity 220ms ease-out,
      transform 220ms ease-out;
  }

  .toast-enter-from {
    transform: translateY(-4px);
  }

  .toast-leave-active {
    transition:
      opacity 180ms ease-in,
      max-height 150ms ease-out 120ms,
      margin-bottom 150ms ease-out 120ms,
      padding 150ms ease-out 120ms;
  }

  .toast-move {
    transition: transform 150ms ease-out;
  }

  .toast-check {
    animation-duration: 200ms;
    animation-delay: 80ms;
  }
}
</style>
