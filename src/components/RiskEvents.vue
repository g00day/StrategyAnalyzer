<script setup>
import { ref } from 'vue'
import { amount, stamp } from '../analytics'
import { useRiskStream } from '../composables/useRiskStream'

defineProps({ currency: String })
const { events, status, error, connect, disconnect } = useRiskStream()
const key = ref('')
function subscribe() {
  if (!key.value) return
  connect(key.value)
  key.value = ''
}
</script>
<template>
  <section class="section">
    <div class="row">
      <h2>События риска</h2>
      <small role="status">{{
        {
          idle: 'Нет подключения',
          connecting: 'Подключение…',
          live: 'В эфире',
        }[status]
      }}</small>
    </div>
    <p>
      Показаны последние 100 сигналов, полученных с момента подключения к
      выбранной стратегии.
    </p>
    <form v-if="status === 'idle'" class="controls" @submit.prevent="subscribe">
      <input
        v-model.trim="key"
        type="password"
        aria-label="API-ключ стратегии"
        placeholder="API-ключ стратегии"
        required
        autocomplete="off"
      />
      <button class="secondary" :disabled="!key">Подключиться</button>
    </form>
    <button v-else class="secondary" @click="disconnect">
      Отключиться от потока
    </button>
    <p v-if="error" role="alert">{{ error }}</p>
    <p v-if="!events.length && status === 'live'">Событий пока нет.</p>
    <div class="event-list" aria-live="polite">
      <div v-for="event in events" :key="event.event_id" class="event">
        <time :datetime="event.timestamp">{{ stamp(event.timestamp) }}</time>
        <strong class="amber">{{
          event.action === 'SHUTDOWN' ? 'Сигнал остановки' : event.action
        }}</strong>
        <span>Убыток {{ amount(event.triggered_value, currency) }}</span>
        <span>Лимит {{ amount(event.threshold_limit, currency) }}</span>
      </div>
    </div>
  </section>
</template>
<style scoped>
input {
  width: min(100%, 300px);
}
.event-list {
  max-height: 360px;
  overflow: auto;
  margin-top: 16px;
}
.event {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 176px), 1fr));
  gap: 8px;
  padding: 14px 0;
  border-top: 1px solid #48443d;
}
time {
  color: #c1bbb1;
}
</style>
