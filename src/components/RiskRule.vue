<script setup>
import { ref } from 'vue'
import { request } from '../services/api'

const props = defineProps({ strategyId: String, rule: Object })
const threshold = ref(props.rule?.threshold_value ?? '')
const enabled = ref(props.rule?.is_enabled ?? false)
const saved = ref(props.rule)
const busy = ref(false)
const error = ref('')
const notice = ref('')

async function save() {
  if (busy.value) return
  notice.value = error.value = ''
  if (!Number.isFinite(threshold.value) || threshold.value <= 0) {
    error.value = 'Введите множитель больше нуля.'
    return
  }
  busy.value = true
  try {
    const { data } = await request(
      '/strategy/' + props.strategyId + '/risk-rule',
      {
        method: 'PUT',
        body: { threshold_value: threshold.value, is_enabled: enabled.value },
      },
    )
    if (!data) throw Error('Сервер не подтвердил сохранение.')
    threshold.value = data.threshold_value
    enabled.value = data.is_enabled
    saved.value = data
    notice.value = 'Правило сохранено'
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <section class="section">
    <div class="row">
      <h2>Правило EWMA</h2>
      <small>{{
        saved ? (saved.is_enabled ? 'Включено' : 'Отключено') : 'Не задано'
      }}</small>
    </div>
    <p>
      Если убыток сделки превысит порог, бот получит сигнал остановки. Для
      расчёта нужны минимум пять предыдущих закрытых сделок.
    </p>
    <form class="controls" @submit.prevent="save" @input="notice = error = ''">
      <label
        >Порог
        <input
          v-model.number="threshold"
          type="number"
          step="any"
          min="0"
          required
          :disabled="busy"
          placeholder="2,5"
        />
        × σ
      </label>
      <label
        ><input v-model="enabled" type="checkbox" :disabled="busy" /> Включить
        правило</label
      >
      <button class="primary" :disabled="busy">
        {{ busy ? 'Сохранение…' : 'Сохранить' }}
      </button>
    </form>
    <p v-if="error" role="alert">{{ error }}</p>
    <div v-if="notice" role="status" class="toast">{{ notice }}</div>
  </section>
</template>
<style scoped>
.controls {
  gap: 20px;
}
label {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #e4ded3;
}
input[type='checkbox'] {
  accent-color: #e1b580;
  width: 17px;
  height: 17px;
}
</style>
