import { ref, computed, onMounted, onUnmounted } from 'vue'
function strategy(name, factor = 1) {
  return {
    name,
    factor,
    open: false,
    state: 'ACTIVE',
    limit: 4,
    keys: [1],
    seq: 1,
    method: 'bootstrap',
  }
}

export function useWorkspace() {
  const authMode = ref('')
  const bots = ref([
    strategy('Arbitrage bot v2.0'),
    strategy('Trend following', 0.72),
  ])
  const selected = ref(0)
  const bot = computed(() => bots.value[selected.value])
  const page = ref(2)
  function readRoute() {
    const screen = location.hash.slice(1)
    authMode.value = ['login', 'register', 'recover'].includes(screen)
      ? screen
      : ''
    if (authMode.value) return
    const match = location.hash.match(/^#([0-6])(?:\/(\d+))?$/)
    page.value = match ? Number(match[1]) : 2
    selected.value = bots.value[Number(match?.[2])] ? Number(match[2]) : 0
    bot.value.open = page.value !== 0
  }
  function go(next, index = selected.value) {
    const hash = '#' + next + (index ? '/' + index : '')
    if (location.hash === hash) readRoute()
    else location.hash = hash
  }
  function toggle(index) {
    const item = bots.value[index]
    item.open = !item.open
    if (page.value < 2 && index === selected.value) go(item.open ? 1 : 0)
  }
  function create(name) {
    bots.value.push(strategy(name))
    go(2, bots.value.length - 1)
  }
  function update(fields) {
    Object.assign(bot.value, fields)
  }
  readRoute()
  onMounted(() => window.addEventListener('hashchange', readRoute))
  onUnmounted(() => window.removeEventListener('hashchange', readRoute))
  return { bots, selected, bot, page, authMode, go, toggle, create, update }
}
