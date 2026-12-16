<script setup>
import { stamp } from '../analytics'
defineProps({ bots: Array, selected: Number, page: Number, sections: Array })
const emit = defineEmits(['toggle', 'navigate', 'create'])
</script>

<template>
  <aside>
    <h2>Стратегии</h2>
    <section v-for="(item, i) in bots" :key="item.id" class="strategy">
      <button
        class="summary"
        :class="{ open: item.open }"
        :aria-expanded="item.open"
        @click="emit('toggle', i)"
      >
        <b>{{ item.name }}</b><i
          class="dot"
          :class="{ off: item.status !== 'online' }"
        ></i>
        <i class="chev"></i
        ><small
          >{{ item.base_currency }} ·
          {{ stamp(item.last_heartbeat_at || item.created_at) }}</small
        >
      </button>
      <nav v-if="item.open" :aria-label="item.name">
        <button
          v-for="section in sections"
          :key="section.page"
          :class="{ on: selected === i && page === section.page }"
          @click="emit('navigate', section.page, i)"
        >
          {{ section.title }}
        </button>
      </nav>
    </section>
    <button class="create primary" @click="emit('create')">
      + Создать стратегию
    </button>
  </aside>
</template>
