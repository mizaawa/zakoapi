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
.agents { margin: clamp(2.2rem, 4vw, 3rem) auto 0; max-width: 64rem; display: grid; gap: .7rem; }
.agents-title { margin-bottom: .35rem; font-size: .8rem; font-weight: 650; letter-spacing: .14em; text-transform: uppercase; color: #8a7442; }
.lane { overflow: hidden; -webkit-mask-image: linear-gradient(90deg, transparent, #000 9% 91%, transparent); mask-image: linear-gradient(90deg, transparent, #000 9% 91%, transparent); }
/* Two identical lists; shifting one list width (-50%) loops without a seam. */
.lane-track, .lane-track ul, .lane-track li { display: flex; align-items: center; }
.lane-track { width: max-content; animation: lane-slide var(--duration) linear infinite; }
.lane-track.reverse { animation-direction: reverse; }
.lane-track li { flex: none; white-space: nowrap; font-weight: 650; letter-spacing: -.02em; color: #524933; }
.lane-track svg { flex: none; }

.is-primary .lane-track li { gap: .55rem; margin-right: 2.4rem; font-size: 1.12rem; }
.is-primary svg { width: 1.35rem; height: 1.35rem; }

.is-secondary .lane-track li { gap: .45rem; margin-right: .7rem; padding: .42rem .9rem; border-radius: 99rem; background: var(--md-sys-color-surface); border: 1px solid #8263152e; font-size: .9rem; }
.is-secondary svg { width: 1.05rem; height: 1.05rem; }


@keyframes lane-slide { to { transform: translateX(-50%); } }

@media (max-width: 640px) {
  .is-primary .lane-track li { font-size: 1rem; margin-right: 1.8rem; }
  .is-secondary .lane-track li { font-size: .82rem; padding: .36rem .75rem; }
}
</style>
