<script setup>
import { stamp } from '../analytics'
defineProps({
  title: String,
  state: String,
  overview: Boolean,
  heartbeat: String,
})
defineEmits(['refresh'])
</script>
<template>
  <div class="heading">
    <div class="row">
      <h1>{{ title }}</h1>
      <button class="secondary" @click="$emit('refresh')">Обновить</button>
    </div>
    <div v-if="overview" class="status">
      <i class="dot" :class="{ off: state !== 'online' }"></i
      >{{
        { online: 'Онлайн', offline: 'Офлайн' }[state] || state || 'Нет связи'
      }}<small v-if="heartbeat">Последний сигнал {{ stamp(heartbeat) }}</small>
    </div>
  </div>
</template>
