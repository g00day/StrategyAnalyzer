<script setup>
import RiskRule from '../components/RiskRule.vue'
import RiskEvents from '../components/RiskEvents.vue'
import MetricRow from '../components/MetricRow.vue'
import Histogram from '../components/Histogram.vue'
import { fmt, amount } from '../analytics'
defineProps({ data: Object })
</script>
<template>
  <MetricRow
    :labels="[
      'Макс. просадка',
      'Recovery factor',
      'VaR 99 % на сделку',
      'Волатильность EWMA',
    ]"
    :values="[
      amount(data.max_drawdown_pct, '%'),
      fmt(data.recovery_factor),
      amount(data.var_99_abs, data.base_currency),
      amount(data.ewma_volatility_pct, '%'),
    ]"
  />
  <div class="section">
    <div class="charthead">
      <h2>Распределение PnL</h2>
      <small>Сделок · {{ data.total_trades }} · {{ data.base_currency }}</small>
    </div>
    <Histogram :bins="data.histogram" />
  </div>
  <RiskRule :strategy-id="data.id" :rule="data.risk_rule" />
  <RiskEvents :currency="data.base_currency" />
</template>
