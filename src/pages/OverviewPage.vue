<script setup>
import { computed } from 'vue'
import ReturnChart from '../components/ReturnChart.vue'
import MetricRow from '../components/MetricRow.vue'
import { amount, stamp, fmt } from '../analytics'
const props = defineProps({ data: Object })
const curve = computed(() => props.data.curve || [])
const returns = computed(() =>
  curve.value.map(
    (point) => (point.balance / curve.value[0].balance - 1) * 100,
  ),
)
</script>
<template>
  <div class="charthead">
    <div>
      <div class="big">Доходность за период</div>
      <div class="big amber">{{ amount(data.yield_pct, '%') }}</div>
    </div>
    <small>{{ stamp(data.period_from) }} - {{ stamp(data.period_to) }}</small>
  </div>
  <ReturnChart
    v-if="curve.length > 1 && curve[0].balance"
    :values="returns"
    :dates="curve.map((point) => point.timestamp)"
  />
  <p v-else class="empty-returns">
    {{
      curve.length > 1
        ? 'Для расчёта доходности нужен ненулевой начальный баланс.'
        : 'Пока нет закрытых сделок.'
    }}
  </p>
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
        amount(data.current_balance, data.base_currency),
        amount(data.net_profit, data.base_currency),
        amount(data.win_rate_pct, '%'),
        fmt(data.profit_factor),
        amount(data.expectancy, data.base_currency),
      ]"
    />
  </div>
</template>

<style scoped>
.big { font-size: clamp(26px, 2.8vw, 40px); }
.empty-returns { font-size: clamp(21px, 2.1vw, 31px); }
</style>
