<script setup>
import { ref } from 'vue'
defineProps({ bot: Object })
const emit = defineEmits(['create', 'stop'])
const dialog = ref(null)
const action = ref('create')
const name = ref('')
function show(mode) {
  action.value = mode
  name.value = ''
  dialog.value.showModal()
}
function submit() {
  if (action.value === 'create') {
    if (!name.value.trim()) return
    emit('create', name.value.trim())
  } else emit('stop')
  dialog.value.close()
}
defineExpose({ show })
</script>

<template>
  <dialog ref="dialog">
    <form @submit.prevent="submit">
      <h2>
        {{ action === 'create' ? 'Новая стратегия' : 'Остановить стратегию?' }}
      </h2>
      <label v-if="action === 'create'" class="field"
        >Название стратегии<input
          v-model.trim="name"
          required
          maxlength="45"
          autofocus
      /></label>
      <p v-else>Бот {{ bot.name }} перейдёт в состояние KILLED.</p>
      <div class="controls">
        <button type="button" class="secondary" @click="dialog.close()">
          Отмена
        </button>
        <button class="primary" :disabled="action === 'create' && !name">
          {{ action === 'create' ? 'Создать' : 'Остановить' }}
        </button>
      </div>
    </form>
  </dialog>
</template>
