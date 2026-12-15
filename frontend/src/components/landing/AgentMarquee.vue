<template>
  <section class="agents" aria-labelledby="agents-title" data-testid="home-agents">
    <h2 id="agents-title" class="agents-title">{{ t('home.agents.title') }}</h2>
    <p class="sr-only">{{ allNames }}</p>
    <div
      v-for="row in rows"
      :key="row.key"
      class="lane"
      :class="`is-${row.tier}`"
      :data-testid="`agent-row-${row.key}`"
      aria-hidden="true"
    >
      <div class="lane-track" :class="{ reverse: row.reverse }" :style="{ '--duration': row.duration }">
        <ul v-for="copy in 2" :key="copy">
          <li v-for="(agent, index) in row.items" :key="`${agent.id}-${index}`">
            <svg viewBox="0 0 24 24" fill="currentColor" fill-rule="evenodd" :style="{ color: agent.color }">
              <path v-for="(d, index) in agent.paths" :key="index" :d="d" />
            </svg>
            <span>{{ agent.name }}</span>
          </li>
        </ul>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { primaryAgents, secondaryAgents, type AgentBrand } from './agentBrands'

const { t } = useI18n()

interface AgentRow {
  key: string
  tier: 'primary' | 'secondary'
  reverse: boolean
  duration: string
  items: readonly AgentBrand[]
}

// Each half of a lane must be wider than the widest screen, or the end of one
// copy shows a gap before the next arrives. Small rows repeat their list.
const repeat = (items: readonly AgentBrand[], times: number) => Array.from({ length: times }, () => items).flat()

// With the model strip above, the three rows alternate direction (model row
// moves right, agents left, clients right) and each runs at its own pace. The
// duration is the time to travel one list width, so it is tuned per row:
// about 35px/s for the model row, 46px/s here and 60px/s below.
const rows: AgentRow[] = [
  { key: 'primary', tier: 'primary', reverse: false, duration: '64s', items: repeat(primaryAgents, 2) },
  { key: 'secondary', tier: 'secondary', reverse: true, duration: '44s', items: repeat(secondaryAgents, 2) }
]

const allNames = [...primaryAgents, ...secondaryAgents].map(agent => agent.name).join(', ')
</script>

<style scoped>
/* A little narrower than the 58rem AI platform strip above, centred under it. */
.agents { margin: clamp(2.2rem, 4vw, 3rem) auto 0; max-width: 52rem; display: grid; }
.agents-title { margin-bottom: .35rem; font-size: .8rem; font-weight: 650; letter-spacing: .14em; text-transform: uppercase; color: #7e5600; }
/* Vertical padding keeps the pill shadows inside the clipped lane. */
.lane { overflow: hidden; padding-block: .15rem .75rem; -webkit-mask-image: linear-gradient(90deg, transparent, #000 9% 91%, transparent); mask-image: linear-gradient(90deg, transparent, #000 9% 91%, transparent); }
/* Two identical lists; shifting one list width (-50%) loops without a seam.
   The lanes scroll in every motion mode. */
.lane-track, .lane-track ul, .lane-track li { display: flex; align-items: center; }
.lane-track { width: max-content; animation: lane-slide var(--duration) linear infinite; }
.lane-track.reverse { animation-direction: reverse; }
/* Both rows sit on the same paper pill; the primary row is one size up. */
.lane-track li { flex: none; white-space: nowrap; border-radius: 999px; background: var(--md-sys-color-surface); box-shadow: 0 1px 2px rgb(86 52 6 / .05), 0 6px 16px -10px rgb(86 52 6 / .3); font-weight: 600; letter-spacing: -.015em; color: var(--md-sys-color-on-surface); }
.lane-track svg { flex: none; }

/* Both client rows share one pill size; they differ only in speed and direction. */
.lane-track li { gap: .5rem; margin-right: .75rem; padding: .48rem 1rem; font-size: .95rem; }
.lane-track svg { width: 1.15rem; height: 1.15rem; }



@keyframes lane-slide { to { transform: translateX(-50%); } }

@media (max-width: 640px) {
  .lane-track li { font-size: .86rem; padding: .4rem .85rem; }
}
</style>
