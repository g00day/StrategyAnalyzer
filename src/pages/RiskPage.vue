<script setup>
import { computed, ref } from 'vue'
import MetricRow from '../components/MetricRow.vue'

import { curve, trades, fmt } from '../analytics.js'
import { histogram } from '../charts/renderCharts.js'

const props = defineProps({ bot: { type: Object, required: true } })
const emit = defineEmits(['update'])

const pnl = computed(() => trades(props.bot.factor))
const returns = computed(() => curve.map((v) => v * props.bot.factor))
const result = computed(() => pnl.value.reduce((sum, v) => sum + v, 0))
const negative = computed(() =>
  pnl.value
    .filter((v) => v < 0)
    .map(Math.abs)
    .sort((a, b) => a - b),
)
const risk = computed(() => {
  let peak = 10000,
    maxDrop = 0,
    maxFraction = 0
  for (const value of returns.value) {
    const balance = 10000 + 100 * value
    peak = Math.max(peak, balance)
    maxDrop = Math.max(maxDrop, peak - balance)
    maxFraction = Math.max(maxFraction, 1 - balance / peak)
  }
  const variance = pnl.value.reduce(
    (total, v) => 0.94 * total + 0.06 * (v / 100) ** 2,
    0,
  )
  return [
    '−' + fmt(100 * maxFraction, 2) + ' %',
    fmt(result.value / maxDrop, 2),
    fmt(negative.value.at(-1)) + ' $',
    fmt(Math.sqrt(variance), 2) + ' %',
  ]
})
const pnlChart = computed(() => histogram(pnl.value, 820, 176))
const limit = ref(props.bot.limit)
const saved = ref(false)
function saveLimit() {
  emit('update', { limit: limit.value })
  saved.value = true
}
</script>

<template>
  <MetricRow
    :labels="[
      'Макс. просадка',
      'Recovery factor',
      'VaR 99 % на сделку',
      'Волатильность EWMA',
    ]"
    :values="risk"
  />
  <div class="section">
    <div class="charthead">
      <h2>Распределение PnL</h2>
      <small>100 сделок · USD</small>
    </div>
    <div v-html="pnlChart"></div>
  </div>
  <div class="section">
    <h2>Автоматическая остановка</h2>
    <p>При достижении порога волатильности EWMA стратегия останавливается.</p>
    <form class="controls" @submit.prevent="saveLimit">
      <label for="limit">Порог EWMA, %</label>
      <input
        id="limit"
        v-model.number="limit"
        type="number"
        step=".1"
        min=".1"
        max="100"
        required
        @input="saved = false"
      /><button class="secondary">Сохранить</button>
    </form>
    <div v-if="saved" role="status" class="toast">Порог сохранён</div>
  </div>
</template>
