<script setup>
import { computed } from 'vue'
import { fmt } from '../analytics'
const props = defineProps({ bins: Array, horizontal: Boolean })
const peak = computed(() =>
  props.bins?.reduce((max, b) => Math.max(max, b.count), 1),
)
</script>
<template>
  <p v-if="!bins?.length">Нет данных для распределения</p>
  <div v-else-if="horizontal" class="distribution">
    <div class="bin" v-for="(bin, i) in [...bins].reverse()" :key="i">
      <span>{{ fmt(bin.range_from) }} - {{ fmt(bin.range_to) }}</span>
      <div><i :style="{ width: (100 * bin.count) / peak + '%' }"></i></div>
      <b>{{ bin.count }}</b>
    </div>
  </div>
  <template v-else
    ><div class="columns">
      <div
        v-for="(bin, i) in bins"
        :key="i"
        :title="
          fmt(bin.range_from) + ' - ' + fmt(bin.range_to) + ' · ' + bin.count
        "
      >
        <small>{{ bin.count }}</small
        ><i
          :style="{
            height: (bin.count / peak) * 85 + '%',
            background: bin.is_profit ? '#d2aa73' : '#9a8474',
          }"
        ></i>
      </div>
    </div>
    <div class="row">
      <small>{{ fmt(bins[0].range_from) }}</small
      ><small>{{ fmt(bins.at(-1).range_to) }}</small>
    </div></template
  >
</template>
<style scoped>
.columns {
  height: 210px;
  display: flex;
  gap: 3px;
  border-bottom: 1px solid #625746;
  overflow-x: auto;
}
.columns > div {
  flex: 1;
  min-width: 25px;
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  text-align: center;
}
.distribution {
  max-height: 340px;
  overflow: auto;
  margin-top: 12px;
}
.bin {
  display: grid;
  grid-template-columns: 45% 1fr auto;
  align-items: center;
  font-size: 13px;
  gap: 8px;
  margin-bottom: 5px;
}
.bin i {
  display: block;
  height: 12px;
  background: #d2aa73;
}
</style>
