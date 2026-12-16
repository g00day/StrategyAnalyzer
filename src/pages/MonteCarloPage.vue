<script setup>
import MetricRow from '../components/MetricRow.vue'
import Histogram from '../components/Histogram.vue'
import { graph } from '../charts/renderCharts'
import { amount, stamp } from '../analytics'
import { computed } from 'vue'
const props = defineProps({ data: Object })
const paths = computed(() => {
  const lines = props.data.sample_trajectories?.filter((line) => line.length)
  if (!lines?.length) return ''
  const ticks = Array.from({ length: 5 }, (_, i) =>
    Math.round((i * Number(props.data.trades_count)) / 4),
  )
  return graph(lines, { w: 500, h: 218, ticks })
})
</script>
<template>
  <p class="muted">
    Симуляций · {{ data.iterations }}　Сделок · {{ data.trades_count }}　Расчёт
    · {{ stamp(data.calculated_at) }}
  </p>
  <MetricRow
    :labels="['Риск разорения', 'Медианный итоговый баланс', 'Худшая просадка']"
    :values="[
      amount(data.risk_of_ruin_pct, '%'),
      amount(data.median_final_equity, data.base_currency),
      amount(data.worst_case_drawdown_pct, '%'),
    ]"
  />
  <div class="section simulation-charts">
    <div>
      <h2>Траектории баланса</h2>
      <small
        >{{ data.sample_trajectories_count }} из {{ data.iterations }} ·
        {{ data.base_currency }}</small
      >
      <div v-if="paths" v-html="paths"></div>
      <p v-else>Нет траекторий</p>
    </div>
    <div>
      <h2>Итоговый баланс</h2>
      <small>Диапазон, {{ data.base_currency }} · число симуляций</small
      ><Histogram horizontal :bins="data.final_balance_histogram" />
    </div>
  </div>
</template>
