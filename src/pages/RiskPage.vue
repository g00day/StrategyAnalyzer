<script setup>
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
  <div class="section">
    <h2>Автоматическая остановка</h2>
    <p v-if="data.risk_rule">
      Порог EWMA {{ amount(data.risk_rule.threshold_value, '%') }} ·
      {{ data.risk_rule.is_enabled ? 'Включена' : 'Отключена' }}
    </p>
    <p v-else>Правило не задано</p>
  </div>
</template>
