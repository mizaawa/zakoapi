<template>
  <div class="relative" ref="dropdownRef">
    <button
      @click="toggleDropdown"
      :disabled="switching"
      class="menu-trigger locale-trigger"
      :aria-expanded="isOpen"
      :aria-label="currentLocale?.name"
      :title="currentLocale?.name"
      data-testid="locale-trigger"
    >
      <Icon name="globe" size="sm" class="locale-trigger-icon" />
      <span class="locale-trigger-label">{{ shortLabel(currentLocale?.code) }}</span>
    </button>

    <transition name="dropdown">
      <div
        v-if="isOpen"
        class="menu-surface locale-menu absolute right-0 z-50 mt-2 w-36 overflow-hidden"
      >
        <button
          v-for="locale in availableLocales"
          :key="locale.code"
          :disabled="switching"
          @click="selectLocale(locale.code)"
          class="menu-option locale-option"
          :aria-pressed="locale.code === currentLocaleCode"
        >
          <span class="locale-option-tag">{{ shortLabel(locale.code) }}</span>
          <span>{{ locale.name }}</span>
          <Icon v-if="locale.code === currentLocaleCode" name="check" size="sm" class="select-icon ml-auto text-primary-600" />
        </button>
      </div>
    </transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { setLocale, availableLocales } from '@/i18n'

const { locale } = useI18n()

const isOpen = ref(false)
const dropdownRef = ref<HTMLElement | null>(null)
const switching = ref(false)

const currentLocaleCode = computed(() => locale.value)
const currentLocale = computed(() => availableLocales.find((l) => l.code === locale.value))

// Flag emoji render as bare letters on Windows, so the switcher shows a short
// script label instead.
function shortLabel(code?: string): string {
  if (code === 'zh') return '中'
  return (code ?? '').toUpperCase()
}

function toggleDropdown() {
  isOpen.value = !isOpen.value
}

async function selectLocale(code: string) {
  if (switching.value || code === currentLocaleCode.value) {
    isOpen.value = false
    return
  }
  switching.value = true
  try {
    await setLocale(code)
    isOpen.value = false
  } finally {
    switching.value = false
  }
}

function handleClickOutside(event: MouseEvent) {
  if (dropdownRef.value && !dropdownRef.value.contains(event.target as Node)) {
    isOpen.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.locale-trigger {
  display: inline-flex;
  height: 2.25rem;
  align-items: center;
  gap: 0.375rem;
  padding: 0 0.75rem 0 0.625rem;
  border: 0;
  border-radius: 999px;
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--md-sys-color-on-surface-variant);
  background-color: var(--theme-fill);
  transition: background-color 160ms ease, color 160ms ease;
}

.locale-trigger:hover:not(:disabled),
.locale-trigger[aria-expanded='true'] {
  background-color: var(--theme-fill-hover);
  color: var(--md-sys-color-on-surface);
}

.locale-trigger[aria-expanded='true']:not(:focus-visible) {
  outline: none;
}

.locale-trigger-icon {
  color: #976800;
}

.locale-trigger-label {
  min-width: 1.125rem;
  text-align: center;
  letter-spacing: 0.02em;
}

.locale-menu {
  padding: 0.3125rem;
  border-radius: 0.875rem;
  box-shadow: var(--theme-elevation-3);
}

.locale-option {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 0.625rem;
  padding: 0.5rem 0.625rem;
  border-radius: 0.625rem;
  font-size: 0.8125rem;
  color: var(--md-sys-color-on-surface);
  transition: background-color 140ms ease;
}

.locale-option:hover:not(:disabled) {
  background: #faf3dc;
}

.locale-option[aria-pressed='true'] {
  font-weight: 600;
}

.locale-option-tag {
  display: inline-flex;
  width: 1.5rem;
  height: 1.5rem;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  border-radius: 0.4375rem;
  background: #f6efd8;
  font-size: 0.6875rem;
  font-weight: 700;
  color: #7e5600;
}

.dropdown-enter-active,
.dropdown-leave-active {
  transition: all 0.15s ease;
}

.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: scale(0.95) translateY(-4px);
}
</style>
