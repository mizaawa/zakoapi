<template>
  <span class="platform-mark" :data-platform="platform" aria-hidden="true">
    <Icon v-if="platform === 'all'" name="grid" size="sm" />
    <svg v-else-if="platform === 'composite'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linejoin="round" stroke-linecap="round">
      <path d="m12 3 10 5-10 5L2 8zM2 12l10 5 10-5M2 16l10 5 10-5" />
    </svg>
    <PlatformIcon v-else :platform="platform as GroupPlatform" size="lg" />
  </span>
</template>

<script setup lang="ts">
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import type { GroupPlatform } from '@/types'

defineProps<{ platform: string }>()
</script>

<style scoped>
.platform-mark {
  display: inline-grid;
  place-items: center;
  flex: none;
  width: var(--mark-size, 1.85rem);
  aspect-ratio: 1;
  border-radius: 32%;
  background: color-mix(in srgb, currentColor 10%, #fff);
  color: #775009;
}
.platform-mark :deep(svg) { width: var(--glyph-size, 1.08rem); height: var(--glyph-size, 1.08rem); }
[data-platform="openai"] { color: #14745b; }
[data-platform="anthropic"] { color: #be562c; }
[data-platform="gemini"] { color: #386adb; }
[data-platform="grok"] { color: #25262b; }
[data-platform="antigravity"] { color: #7950bf; }
[data-platform="custom"] { color: #b23f71; }
[data-platform="composite"] { color: #167784; }
</style>
