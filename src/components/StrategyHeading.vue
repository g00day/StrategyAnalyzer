<script setup>
defineProps({ title: String, state: String, overview: Boolean })
</script>

<template>
  <div class="heading">
    <h1>{{ title }}</h1>
    <div v-if="overview" class="status">
      <i class="dot" :class="{ off: state !== 'ACTIVE' }"></i
      >{{ { ACTIVE: 'Онлайн', PAUSED: 'Пауза', KILLED: 'Остановлена' }[state] }}
      <small>Обновлено 02.12.26 в 12:24</small>
    </div>
  </div>
</template>
