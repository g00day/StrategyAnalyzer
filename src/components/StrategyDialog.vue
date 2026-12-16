<script setup>
import { ref } from 'vue'
import { request } from '../services/api'
const emit = defineEmits(['created'])
const dialog = ref(null),
  name = ref(''),
  currency = ref('USD'),
  balance = ref(null),
  error = ref(''),
  busy = ref(false)
function show() {
  error.value = ''
  name.value = ''
  currency.value = 'USD'
  balance.value = null
  dialog.value.showModal()
}
defineExpose({ show })
async function submit() {
  if (busy.value || !name.value) return
  busy.value = true
  error.value = ''
  try {
    const response = await request('/strategy/create', {
      method: 'POST',
      body: {
        name: name.value,
        base_currency: currency.value.toUpperCase(),
        initial_balance: balance.value,
      },
    })
    dialog.value?.close()
    emit('created', response.message?.match(/[0-9a-f-]{36}/i)?.[0])
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <dialog ref="dialog" @cancel="busy && $event.preventDefault()">
    <form @submit.prevent="submit">
      <h2>Новая стратегия</h2>
      <label class="field"
        >Название стратегии<input
          required
          v-model.trim="name"
          maxlength="45"
          autofocus
      /></label>
      <label class="field"
        >Базовая валюта<input
          required
          v-model.trim="currency"
          pattern="[A-Za-z]{3,8}"
      /></label>
      <label class="field"
        >Начальный баланс<input
          required
          style="width: 100%"
          type="number"
          step="0.01"
          min="0.01"
          v-model.number="balance"
      /></label>
      <p v-if="error" role="alert">{{ error }}</p>
      <div class="controls">
        <button
          type="button"
          class="secondary"
          :disabled="busy"
          @click="dialog.close()"
        >
          Отмена</button
        ><button class="primary" :disabled="busy || !name">Создать</button>
      </div>
    </form>
  </dialog>
</template>
