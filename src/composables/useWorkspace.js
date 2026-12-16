import { ref, computed, watch, onUnmounted } from 'vue'
import { session, request } from '../services/api'
export function useWorkspace() {
  const hash = ref(location.hash.slice(1))
  function route() {
    hash.value = location.hash.slice(1)
  }
  window.addEventListener('hashchange', route)
  onUnmounted(() => window.removeEventListener('hashchange', route))
  const authMode = computed(() =>
    ['register', 'recover', 'login'].includes(hash.value)
      ? hash.value
      : session.value
        ? ''
        : 'login',
  )
  const bots = ref([]),
    loading = ref(false),
    error = ref(''),
    revision = ref(0)
  const page = computed(() =>
    /^[2-6]$/.test(hash.value.split('/')[0]) ? Number(hash.value[0]) : 2,
  )
  const selected = computed(() => {
    const id = hash.value.split('/')[1]
    const index = bots.value.findIndex((b) => b.id === id)
    return index >= 0 ? index : 0
  })
  const bot = computed(() => bots.value[selected.value])
  function go(next, index) {
    location.hash = next + '/' + bots.value[index].id
  }
  function refresh() {
    revision.value++
  }
  watch(
    [session, revision],
    async ([user], previous, cleanup) => {
      const controller = new AbortController()
      cleanup(() => controller.abort())
      bots.value = []
      error.value = ''
      loading.value = !!user
      if (!user) return
      try {
        const result = await request('/strategy/m', {
          signal: controller.signal,
        })
        if (!controller.signal.aborted)
          bots.value = (result.data || []).map((item) => ({
            ...item,
            open: false,
          }))
      } catch (e) {
        if (!controller.signal.aborted) error.value = e.message
      } finally {
        if (!controller.signal.aborted) loading.value = false
      }
    },
    { immediate: true },
  )
  watch(
    [bot, page],
    () => {
      if (bot.value) bot.value.open = true
    },
    { immediate: true },
  )
  function created(id) {
    location.hash = id ? '2/' + id : '2'
    refresh()
  }
  return {
    authMode,
    bots,
    bot,
    selected,
    page,
    go,
    created,
    loading,
    error,
    refresh,
  }
}
