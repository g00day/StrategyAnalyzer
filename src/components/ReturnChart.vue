<script setup>
import { computed, ref } from 'vue'
import { fmt } from '../analytics.js'
const props = defineProps({
  dates: Array,
  values: { type: Array, required: true },
})
const selected = ref(null)
const canvas = ref(null)
const left = 55,
  right = 820,
  top = 14,
  bottom = 216
const x = (i) => left + ((right - left) * i) / (props.values.length - 1)
const bounds = computed(() =>
  props.values.reduce(
    ([low, high], value) => [Math.min(low, value), Math.max(high, value)],
    [0, 0],
  ),
)
const axis = computed(() => {
  const [low, high] = bounds.value
  const range = high - low || 1
  return Array.from({ length: 5 }, (_, i) => low + (range * i) / 4)
})
const y = (value) =>
  bottom -
  ((value - axis.value[0]) / (axis.value[4] - axis.value[0])) * (bottom - top)
const points = computed(() =>
  props.values.map((v, i) => x(i) + ',' + y(v)).join(' '),
)
const ticks = computed(() =>
  Array.from({ length: Math.min(5, props.values.length) }, (_, i) =>
    Math.round(
      (i * (props.values.length - 1)) / Math.min(4, props.values.length - 1),
    ),
  ),
)
const timeFormat = new Intl.DateTimeFormat('ru-RU', {
  timeZone: 'Europe/Moscow',
  day: '2-digit',
  month: 'short',
  hour: '2-digit',
  minute: '2-digit',
})
const date = (i) => new Date(props.dates[i])
const valueFormat = new Intl.NumberFormat('ru-RU', {
  signDisplay: 'exceptZero',
  minimumFractionDigits: 2,
  maximumFractionDigits: 4,
})
function pick(event) {
  const local = new DOMPoint(event.clientX, event.clientY).matrixTransform(
    canvas.value.getScreenCTM().inverse(),
  )
  if (
    local.x < left - 4 ||
    local.x > right + 4 ||
    local.y < top - 5 ||
    local.y > bottom + 5
  ) {
    selected.value = null
    return
  }
  selected.value = Math.max(
    0,
    Math.min(
      props.values.length - 1,
      Math.round(
        ((local.x - left) / (right - left)) * (props.values.length - 1),
      ),
    ),
  )
}
function move(step) {
  selected.value = Math.max(
    0,
    Math.min(props.values.length - 1, (selected.value ?? 0) + step),
  )
}
</script>
<template>
  <div
    class="return-chart"
    tabindex="0"
    aria-label="Доходность за период. Используйте стрелки для выбора точки."
    @focus="selected ??= 0"
    @blur="selected = null"
    @keydown.left.prevent="move(-1)"
    @keydown.right.prevent="move(1)"
    @keydown.esc="selected = null"
  >
    <svg
      ref="canvas"
      class="chart"
      viewBox="0 0 840 248"
      role="img"
      aria-label="График доходности"
      @pointermove="pick"
      @pointerdown="pick"
      @pointerleave="
        (event) => {
          if (event.pointerType === 'mouse') selected = null
        }
      "
      @pointercancel="selected = null"
    >
      <g v-for="v in axis" :key="v">
        <path :d="'M55 ' + y(v) + 'H820'" stroke="#393833" />
        <text x="47" :y="y(v) + 4" text-anchor="end">{{ fmt(v) }} %</text>
      </g>
      <path :d="'M55 ' + y(0) + 'H820'" stroke="#736e63" />
      <polygon
        :points="points + ' 820,' + y(0) + ' 55,' + y(0)"
        fill="#eab66c"
        opacity=".055"
      />
      <polyline
        :points="points"
        fill="none"
        stroke="#f0ba72"
        stroke-width="2.5"
      />
      <text
        v-for="(i, n) in ticks"
        :key="i"
        :x="x(i)"
        y="241"
        :text-anchor="
          n === 0 ? 'start' : n === ticks.length - 1 ? 'end' : 'middle'
        "
      >
        {{
          date(i).toLocaleDateString('ru-RU', {
            timeZone: 'Europe/Moscow',
            day: '2-digit',
            month: '2-digit',
          })
        }}
      </text>
      <g v-if="selected !== null" pointer-events="none">
        <path
          :d="'M' + x(selected) + ' 14V216'"
          stroke="#b19c7d"
          stroke-dasharray="3 4"
        />
        <circle
          :cx="x(selected)"
          :cy="y(values[selected])"
          r="4"
          fill="#f0ba72"
          stroke="#242422"
          stroke-width="2"
        />
      </g>
    </svg>
    <output
      v-if="selected !== null"
      class="point-tip"
      :style="{
        left:
          'clamp(0px, calc(' +
          (x(selected) / 840) * 100 +
          '% - 76px), calc(100% - 152px))',
      }"
    >
      <small>{{ timeFormat.format(date(selected)) }} МСК</small
      ><strong>{{ valueFormat.format(values[selected]) }} %</strong>
    </output>
  </div>
</template>
<style scoped>
.return-chart {
  position: relative;
  outline-offset: 3px;
}
.return-chart:focus-visible {
  outline: 1px solid #e1b580;
}
.return-chart svg {
  cursor: crosshair;
  min-height: 0;
}
.point-tip {
  position: absolute;
  top: 0;
  width: 152px;
  pointer-events: none;
  background: #302d28;
  border: 1px solid #625746;
  border-radius: 6px;
  padding: 7px 10px;
  display: grid;
  box-shadow: 0 4px 14px #0003;
}
.point-tip small {
  font-size: 12px;
}
.point-tip strong {
  color: #f0ba72;
  font-variant-numeric: tabular-nums;
}
</style>
