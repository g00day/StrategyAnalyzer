import { inject, provide, ref, watch, onUnmounted } from 'vue'
import { request } from '../services/api'

const streamKey = Symbol('riskStream')
export function useRiskStream() {
  return inject(streamKey)
}

export function provideRiskStream(strategyId) {
  const events = ref([])
  const status = ref('idle')
  const error = ref('')
  let socket
  let pending

  function disconnect() {
    pending?.abort()
    pending = null
    socket?.close()
    socket = null
    status.value = 'idle'
    error.value = ''
  }

  async function connect(key) {
    disconnect()
    const controller = new AbortController()
    pending = controller
    status.value = 'connecting'
    try {
      const result = await request('/api-key/verify', {
        method: 'POST',
        token: null,
        body: { api_key: key },
        signal: controller.signal,
      })
      if (controller.signal.aborted) return
      if (result.strategy_id !== strategyId.value)
        throw Error('Ключ не соответствует выбранной стратегии.')
      const url = new URL('/ws/risks', location.origin)
      url.protocol = location.protocol === 'https:' ? 'wss:' : 'ws:'
      url.searchParams.set('api_key', key)
      const client = new WebSocket(url)
      socket = client
      client.onopen = () => {
        if (socket === client) status.value = 'live'
      }
      client.onmessage = ({ data }) => {
        if (socket !== client) return
        let message
        try {
          message = JSON.parse(data)
        } catch {
          return
        }
        const event = message.payload
        if (
          message.type !== 'RISK_ALERT' ||
          !event?.event_id ||
          event.strategy_id !== strategyId.value
        )
          return
        if (events.value.some((item) => item.event_id === event.event_id))
          return
        events.value = [event, ...events.value.slice(0, 99)]
      }
      client.onclose = () => {
        if (socket !== client) return
        disconnect()
        error.value = 'Связь со шлюзом потеряна. Подключитесь снова.'
      }
    } catch (e) {
      if (controller.signal.aborted) return
      status.value = 'idle'
      error.value =
        e instanceof DOMException
          ? 'Не удалось подключиться к шлюзу.'
          : e.message
    }
  }

  watch(
    strategyId,
    () => {
      disconnect()
      events.value = []
    },
    { flush: 'sync' },
  )
  onUnmounted(disconnect)
  provide(streamKey, { events, status, error, connect, disconnect })
}
