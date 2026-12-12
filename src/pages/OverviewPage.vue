<script setup>
import { computed } from 'vue'
import MetricRow from '../components/MetricRow.vue'
import ReturnChart from '../components/ReturnChart.vue'
import { curve, trades, fmt } from '../analytics.js'

const props = defineProps({ bot: { type: Object, required: true } })

const pnl = computed(() => trades(props.bot.factor))
const returns = computed(() => curve.map((v) => v * props.bot.factor))
const result = computed(() => pnl.value.reduce((sum, v) => sum + v, 0))
</script>

<template>
  <div class="charthead">
    <div>
      <small>Доходность за период</small>
      <div class="big amber">+{{ fmt(returns.at(-1), 1) }} %</div>
    </div>
    <small>1–30 ноября 2026</small>
  </div>
  <ReturnChart :values="returns" />
  <div class="section">
    <MetricRow
      :labels="[
        'Текущий баланс',
        'Чистая прибыль',
        'Прибыльные сделки',
        'Profit factor',
        'Ожидание на сделку',
      ]"
      :values="[
        fmt(10000 + result) + ' $',
        '+' + fmt(result) + ' $',
        '60 %',
        '1,62',
        '+' + fmt(result / pnl.length, 2) + ' $',
      ]"
    />
  </div>
</template>
