<script setup>
import { computed } from 'vue'
import MetricRow from '../components/MetricRow.vue'

import { trades, fmt, monte } from '../analytics.js'
import { graph, finalBalanceChart } from '../charts/renderCharts.js'

const props = defineProps({ bot: { type: Object, required: true } })
const emit = defineEmits(['update'])

const pnl = computed(() => trades(props.bot.factor))
const simulation = computed(() => monte(pnl.value, props.bot.method))
const paths = computed(() =>
  graph(simulation.value.lines, {
    w: 500,
    h: 218,
    ticks: ['0', '25', '50', '75', '100'],
  }),
)
const distribution = computed(() => finalBalanceChart(simulation.value.final))
</script>

<template>
  <div class="row">
    <div class="controls">
      <button
        v-for="(label, method) in {
          bootstrap: 'Bootstrap',
          reshuffle: 'Reshuffle',
        }"
        :key="method"
        class="secondary"
        :aria-pressed="bot.method === method"
        @click="emit('update', { method })"
      >
        {{ label }}
      </button>
    </div>
    <small>100 симуляций · 100 сделок</small>
  </div>
  <MetricRow
    :labels="[
      'Риск падения баланса на 50 %',
      'Медианный итоговый баланс',
      'Худшая просадка',
    ]"
    :values="[
      simulation.ruin + ' %',
      fmt(simulation.median) + ' $',
      '−' + fmt(simulation.worst, 2) + ' %',
    ]"
  />
  <div class="section simulation-charts">
    <div>
      <h2>Траектории баланса</h2>
      <small>15 из 100 симуляций · USD по сделкам</small>
      <div v-html="paths"></div>
    </div>
    <div>
      <h2>Итоговый баланс</h2>
      <small>Диапазон, USD · число симуляций</small>
      <div v-html="distribution"></div>
    </div>
  </div>
</template>
