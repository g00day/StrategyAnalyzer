<script setup>
import { computed } from 'vue'
import MetricRow from '../components/MetricRow.vue'

import { curve, trades, fmt, strategyRatios } from '../analytics.js'
import { histogram } from '../charts/renderCharts.js'

const props = defineProps({ bot: { type: Object, required: true } })

const pnl = computed(() => trades(props.bot.factor))
const positive = computed(() =>
  pnl.value.filter((v) => v > 0).sort((a, b) => a - b),
)
const negative = computed(() =>
  pnl.value
    .filter((v) => v < 0)
    .map(Math.abs)
    .sort((a, b) => a - b),
)
function median(sorted) {
  const mid = Math.floor(sorted.length / 2)
  return sorted.length % 2 ? sorted[mid] : (sorted[mid - 1] + sorted[mid]) / 2
}
const analysis = computed(() => [
  ...strategyRatios(curve, props.bot.factor),
  '23,0 %',
  fmt(median(positive.value) / median(negative.value), 2),
  '42 мин',
])
const pnlChart = computed(() => histogram(pnl.value, 820, 258))
</script>

<template>
  <MetricRow
    :labels="[
      'Коэффициент Шарпа',
      'Коэффициент Сортино',
      'Критерий Келли',
      'Медиана Win/Loss',
      'Средняя длительность',
    ]"
    :values="analysis"
  />
  <div class="section">
    <div class="charthead">
      <h2>Результат по сделкам</h2>
      <small>Ноябрь · 100 сделок</small>
    </div>
    <p>Число сделок по диапазонам прибыли и убытка, USD</p>
    <div v-html="pnlChart"></div>
  </div>
</template>
