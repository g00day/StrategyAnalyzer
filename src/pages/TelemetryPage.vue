<script setup>
import MetricRow from '../components/MetricRow.vue'

const props = defineProps({ bot: { type: Object, required: true } })
const emit = defineEmits(['update', 'stop'])

function createKey() {
  const next = props.bot.seq + 1
  emit('update', { seq: next, keys: [...props.bot.keys, next] })
}
</script>

<template>
  <MetricRow
    :labels="['Статус бота', 'Uptime', 'Последний сигнал']"
    :values="[bot.state, '7 д 04 ч', '12:24:22']"
  />
  <div class="section">
    <div class="row">
      <h2>API-ключи</h2>
      <button class="secondary" @click="createKey">Создать демо-ключ</button>
    </div>
    <p>Локальные демонстрационные ключи</p>
    <div v-for="k in bot.keys" :key="k" class="row key">
      <span
        >Ключ {{ k }}　<small
          >demo_••••{{ String(k).padStart(4, '0') }}</small
        ></span
      ><button
        class="secondary"
        @click="emit('update', { keys: bot.keys.filter((n) => n !== k) })"
      >
        Отозвать
      </button>
    </div>
    <p v-if="!bot.keys.length">Активных ключей нет</p>
  </div>
  <div class="section">
    <h2>Управление ботом</h2>
    <div class="controls">
      <small v-if="bot.state === 'KILLED'">Работа остановлена вручную</small>
      <template v-else
        ><button
          class="secondary"
          @click="
            emit('update', {
              state: bot.state === 'ACTIVE' ? 'PAUSED' : 'ACTIVE',
            })
          "
        >
          {{ bot.state === 'ACTIVE' ? 'Приостановить' : 'Возобновить' }}
        </button>
        <button class="danger" @click="emit('stop')">
          Экстренная остановка
        </button></template
      >
    </div>
  </div>
</template>
