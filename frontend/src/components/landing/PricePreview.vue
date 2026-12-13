<template>
  <section v-if="rows.length" aria-labelledby="preview-title">
    <div class="preview-head">
      <div><h2 id="preview-title">{{ t('home.start.pricing') }}</h2><p>{{ t('home.start.pricingText') }}</p></div>
      <RouterLink to="/model-plaza">{{ t('home.start.allPrices') }} <Icon name="arrowRight" size="sm" /></RouterLink>
    </div>
    <table>
      <thead><tr>
        <th>{{ t('modelPlaza.table.model') }}</th>
        <th>{{ t('modelPlaza.filters.groupLabel') }}</th>
        <th>{{ t('modelPlaza.table.input') }}</th>
        <th>{{ t('modelPlaza.table.output') }}</th>
      </tr></thead>
      <tbody><tr v-for="row in rows" :key="row.name">
        <th scope="row"><span>{{ row.name }}</span><small>{{ row.group }}</small></th>
        <td>{{ row.group }}</td><td>{{ row.input }}</td><td>{{ row.output }}</td>
      </tr></tbody>
    </table>
  </section>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { getModelPlaza } from '@/api/modelPlaza'
import { formatScaled } from '@/utils/pricing'
import { hasPeakRate } from '@/utils/peak-rate'

const { t } = useI18n()
const rows = ref<Array<{ name: string; group: string; input: string; output: string }>>([])
const controller = new AbortController()
onBeforeUnmount(() => controller.abort())
onMounted(async () => {
  try {
    const { groups } = await getModelPlaza({ signal: controller.signal })
    if (controller.signal.aborted) return
    // Show only unambiguous standard token prices. The plaza handles tiers and media.
    for (const group of [...groups].sort((a, b) => (a.sort_order ?? 0) - (b.sort_order ?? 0))) {
      if (group.image_workbench_enabled || group.video_workbench_enabled || hasPeakRate(group) ||
          group.subscription_type === 'subscription' || (group.forced_fast_mode && group.forced_fast_mode !== 'off')) continue
      const rate = group.user_rate_multiplier ?? group.rate_multiplier
      for (const m of group.models) {
        const p = m.pricing
        if (p?.billing_mode !== 'token' || p.intervals?.length || p.input_price == null || p.output_price == null || rows.value.some(r => r.name === m.name)) continue
        const price = (value: number) => formatScaled(value * rate, 1_000_000, 2, m.pricing_currency?.discounted_cny ? '¥' : '$')
        rows.value.push({ name: m.name, group: group.name, input: price(p.input_price), output: price(p.output_price) })
        if (rows.value.length === 4) return
      }
    }
  } catch {
    // A disabled or unavailable catalog must not block the rest of the landing page.
    rows.value = []
  }
})
</script>

<style scoped>
.preview-head { display: flex; flex-wrap: wrap; align-items: end; justify-content: space-between; gap: 1rem; }
h2 { font-size: clamp(1.6rem, 3vw, 2rem); font-weight: 750; letter-spacing: -.04em; }
p, small, td:nth-child(2) { color: var(--md-sys-color-on-surface-variant); }
p { margin-top: .35rem; font-size: .9rem; }
a { display: inline-flex; gap: .5rem; align-items: center; border-bottom: 1px solid var(--md-sys-color-outline); padding-bottom: .25rem; font-weight: 600; font-size: .9rem; }
table { width: 100%; text-align: left; margin-top: 1.4rem; font-size: .92rem; font-variant-numeric: tabular-nums; }
tr { border-bottom: 1px solid #92742b30; }
td, th { padding: .95rem .5rem; overflow-wrap: anywhere; }
thead { color: var(--md-sys-color-on-surface-variant); font-size: .8rem; }
tr > :nth-last-child(-n+2) { text-align: right; }
small { display: none; }
@media (max-width: 620px) { table { table-layout: fixed; font-size: .82rem; } th:first-child { width: 46%; } tr > :nth-child(2) { display: none; } small { display: block; font-weight: 400; } }
</style>
