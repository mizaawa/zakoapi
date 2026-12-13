<template>
  <button type="button" :aria-label="t('modelPlaza.copyModel', { model: name })" :title="t('common.copy')" @click="copy">
    <Icon name="copy" size="xs" />
  </button>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'

const props = defineProps<{ name: string }>()
const { t } = useI18n()
function copy() {
  const { copyToClipboard } = useClipboard()
  void copyToClipboard(props.name)
}
</script>

<style scoped>
button { display: inline-grid; place-items: center; border-radius: .45rem; padding: .38rem; color: var(--md-sys-color-on-surface-variant); }
button:hover, button:focus-visible { background: var(--md-sys-color-surface-container); color: var(--md-sys-color-on-surface); }
</style>
