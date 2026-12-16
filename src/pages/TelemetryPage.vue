<script setup>
import { ref } from 'vue'
import MetricRow from '../components/MetricRow.vue'
import { request } from '../services/api'
import { stamp, duration } from '../analytics'
const props = defineProps({ data: Object })
const emit = defineEmits(['deleted'])
const keys = ref(props.data.api_keys || []),
  secret = ref(''),
  error = ref(''),
  busy = ref(false)
async function perform(action) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    await action()
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}
function issue() {
  perform(async () => {
    const response = await request('/api-key/create', {
      method: 'POST',
      body: { strategy_id: props.data.id },
    })
    secret.value = response.api_key
    const result = await request('/strategy/' + props.data.id + '/telemetry')
    keys.value = result.data.api_keys || []
  })
}
function revoke(id) {
  if (!confirm('Отозвать ключ ' + id + '?')) return
  perform(async () => {
    await request('/api-key/' + id, { method: 'DELETE' })
    keys.value = keys.value.filter((key) => key.id !== id)
  })
}
function remove() {
  if (
    !confirm(
      'Удалить стратегию «' +
        props.data.name +
        '» и связанные данные? Это действие необратимо.',
    )
  )
    return
  perform(async () => {
    await request('/strategy/' + props.data.id, { method: 'DELETE' })
    emit('deleted')
  })
}
</script>
<template>
  <MetricRow
    :labels="['Статус бота', 'Uptime', 'Последний сигнал']"
    :values="[
      data.status || 'Нет связи',
      duration(data.uptime_seconds),
      stamp(data.last_heartbeat_at),
    ]"
  />
  <div class="section">
    <div class="row">
      <h2>API-ключи</h2>
      <button class="secondary" :disabled="busy || !!secret" @click="issue">
        Создать ключ
      </button>
    </div>
    <p role="alert" v-if="error">{{ error }}</p>
    <div v-if="secret">
      <p>Сохраните ключ сейчас. Повторно посмотреть его нельзя.</p>
      <code>{{ secret }}</code
      ><button class="secondary" @click="secret = ''">Скрыть ключ</button>
    </div>
    <div v-for="key in keys" :key="key.id" class="row key">
      <span>{{ key.id }} · {{ stamp(key.created_at) }}</span
      ><button
        v-if="key.is_active"
        class="secondary"
        :disabled="busy || !!secret"
        @click="revoke(key.id)"
      >
        Отозвать</button
      ><small v-else>Неактивен</small>
    </div>
    <p v-if="!keys.length">Ключей пока нет</p>
  </div>
  <div class="section">
    <h2>Управление ботом</h2>
    <button class="danger" disabled style="cursor: not-allowed">Экстренная остановка</button>
    <p>Остановка через API пока недоступна.</p>
  </div>
  <details class="section">
    <summary>Управление стратегией</summary>
    <button class="danger" :disabled="busy" @click="remove">
      Удалить стратегию
    </button>
  </details>
</template>
<style scoped>
code {
  display: block;
  user-select: all;
  overflow-wrap: anywhere;
  color: #efbd7c;
  margin-bottom: 12px;
}
.key span {
  overflow-wrap: anywhere;
}
</style>
