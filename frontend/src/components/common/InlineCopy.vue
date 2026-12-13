<template>
  <button type="button" :aria-label="label" :title="feedback || label" :class="{ 'copy-error': state === 'error' }" @click="copy">
    <slot />
    <Icon :name="state === 'done' ? 'check' : state === 'error' ? 'x' : 'copy'" :size="size" />
    <span class="sr-only" role="status">{{ feedback }}</span>
  </button>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { writeClipboardText } from '@/composables/useClipboard'

const props = withDefaults(defineProps<{ text: string; label: string; size?: 'xs' | 'sm' }>(), { size: 'sm' })
const { t } = useI18n()
const state = ref<'idle' | 'done' | 'error'>('idle')
const feedback = computed(() => state.value === 'idle' ? '' : t(state.value === 'done' ? 'common.copied' : 'common.copyFailed'))
let timer: ReturnType<typeof setTimeout> | undefined
let sequence = 0
function reset() {
  sequence++
  clearTimeout(timer)
  state.value = 'idle'
}
watch(() => props.text, reset)
onBeforeUnmount(reset)
async function copy() {
  reset()
  const attempt = sequence
  const success = await writeClipboardText(props.text)
  if (attempt !== sequence) return
  state.value = success ? 'done' : 'error'
  timer = setTimeout(reset, 1800)
}
</script>

<style scoped>
button.copy-error { color: #b4432a; }
button :deep(svg) { flex-shrink: 0; }
</style>
