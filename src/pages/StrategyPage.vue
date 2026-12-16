<script setup>
import { ref, watch } from 'vue'
import StrategyHeading from '../components/StrategyHeading.vue'
import { request } from '../services/api'
const props = defineProps({ bot: Object, section: Object })
const emit = defineEmits(['deleted', 'sync'])
const method = ref('bootstraping'),
  data = ref(null),
  error = ref(''),
  loading = ref(false),
  revision = ref(0)
watch(
  [method, revision],
  async (_, previous, cleanup) => {
    const controller = new AbortController()
    cleanup(() => controller.abort())
    const suffix = props.section.page === 5 ? '?method=' + method.value : ''
    const path =
      '/strategy/' + props.bot.id + '/' + props.section.endpoint + suffix
    loading.value = true
    error.value = ''
    data.value = null
    try {
      const options = { signal: controller.signal }
      const [response, overview] = await Promise.all([
        request(path, options),
        props.section.page === 3
          ? request('/strategy/' + props.bot.id + '/overview', options)
          : null,
      ])
      if (overview) response.data.overview = overview.data
      if (controller.signal.aborted) return
      if (!response.data) throw Error('Данных пока нет.')
      data.value = response.data
      emit('sync', {
        status: data.value.status,
        last_heartbeat_at: data.value.last_heartbeat_at,
      })
    } catch (e) {
      if (!controller.signal.aborted)
        error.value = e.message.includes('not yet calculated')
          ? 'Результаты симуляции ещё не рассчитаны.'
          : e.message
    } finally {
      if (!controller.signal.aborted) loading.value = false
    }
  },
  { immediate: true },
)
</script>
<template>
  <StrategyHeading
    :title="section.page === 2 ? bot.name : section.title"
    :overview="section.page === 2"
    :state="bot.status"
    :heartbeat="bot.last_heartbeat_at"
    @refresh="revision++"
  />
  <div v-if="section.page === 5" class="controls">
    <button
      v-for="(label, key) in {
        bootstraping: 'Bootstrap',
        reshuffling: 'Reshuffle',
      }"
      :key="key"
      class="secondary"
      :aria-pressed="method === key"
      @click="method = key"
    >
      {{ label }}
    </button>
  </div>
  <p v-if="loading" role="status">Загрузка…</p>
  <p v-else-if="error" role="alert">{{ error }}</p>
  <component
    v-else-if="data"
    :is="section.component"
    :data="data"
    @deleted="emit('deleted')"
  />
</template>
