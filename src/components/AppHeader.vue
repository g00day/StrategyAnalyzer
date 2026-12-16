<script setup>
defineProps({ authMode: String, account: String })
const emit = defineEmits(['sign-out'])
</script>

<template>
  <header>
    <b>Strategy Analyzer</b
    ><a v-if="authMode && account" class="account-link" href="#2">К обзору</a
    ><span v-else-if="account" class="session-label"
      >{{ account }}
      <button class="account-link" @click="emit('sign-out')">
        Выйти
      </button></span
    ><a v-else-if="!authMode" class="account-link" href="#login">Войти</a>
  </header>
</template>
