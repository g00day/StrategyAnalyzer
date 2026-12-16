<script setup>
import MetricRow from '../components/MetricRow.vue'
import Histogram from '../components/Histogram.vue'
import { fmt, amount } from '../analytics'
defineProps({ data: Object })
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
      fmt(data.sharpe_per_trade),
      fmt(data.sortino_per_trade),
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
