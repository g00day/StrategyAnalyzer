<script setup>
import MetricRow from '../components/MetricRow.vue'
import Histogram from '../components/Histogram.vue'
import { fmt, amount } from '../analytics'
import { computed } from 'vue'
const props = defineProps({ data: Object })
// Carry the last balance forward on days without closed trades.
const ratios = computed(() => {
  const { curve, period_to } = props.data.overview
  if (!curve?.length) return ['-', '-']
  const day = (timestamp) => Math.floor(Date.parse(timestamp) / 86400000)
  const closes = new Map(
    curve.map((point) => [day(point.timestamp), point.balance]),
  )
  let balance = curve[0].balance,
    sum = 0,
    squares = 0,
    downside = 0,
    count = 0
  const start = day(curve[0].timestamp),
    end = day(period_to)
  if (end - start > 100000) return ['-', '-']
  for (let d = start; d <= end; d++) {
    const close = closes.get(d) ?? balance
    if (!balance) return ['-', '-']
    const change = close / balance - 1
    sum += change
    squares += change ** 2
    downside += Math.min(change, 0) ** 2
    count++
    balance = close
  }
  if (count < 2) return ['-', '-']
  const mean = sum / count
  return [(squares - sum * mean) / (count - 1), downside / count].map((v) =>
    v > 0 ? fmt(mean / Math.sqrt(v)) : '-',
  )
})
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
    :values="[
      ...ratios,
      amount(data.kelly_criterion_pct, '%'),
      fmt(data.median_win_loss),
      amount(data.avg_duration_minutes, 'мин'),
    ]"
  />
  <div class="section">
    <div class="charthead">
      <h2>Результат по сделкам</h2>
      <small>Сделок · {{ data.total_trades }}</small>
    </div>
    <p>Число сделок по диапазонам прибыли и убытка, {{ data.base_currency }}</p>
    <Histogram :bins="data.histogram" />
  </div>
</template>
