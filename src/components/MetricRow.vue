<script setup>
defineProps({ labels: Array, values: Array })
</script>
<template>
  <div class="stats" :style="{ '--n': labels.length }">
    <div v-for="(label, index) in labels" :key="label" class="stat">
      <span>{{ label }}</span><strong>{{ values[index] }}</strong>
    </div>
  </div>
</template>
