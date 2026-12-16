<script setup>
import { computed, ref } from 'vue'
import { authenticate } from '../services/api'
const props = defineProps({ mode: String })
const step = ref(props.mode)
const login = ref(''),
  email = ref(''),
  password = ref(''),
  repeat = ref(''),
  code = ref('')
const token = ref(''),
  error = ref(''),
  busy = ref(false)
const labels = {
  login: ['Вход', 'Войти'],
  register: ['Регистрация', 'Зарегистрироваться'],
  recover: ['Восстановление пароля', 'Получить код'],
  verify: ['Код из письма', 'Проверить код'],
  reset: ['Новый пароль', 'Сохранить пароль'],
}
const newPassword = computed(() => ['register', 'reset'].includes(step.value))
function restartRecovery() {
  step.value = 'recover'
  error.value = code.value = token.value = ''
}
async function submit() {
  if (busy.value) return
  error.value = ''
  if (newPassword.value && password.value !== repeat.value) {
    error.value = 'Пароли не совпадают'
    return
  }
  busy.value = true
  try {
    switch (step.value) {
      case 'login':
        await authenticate('login', {
          login: login.value,
          password: password.value,
        })
        break
      case 'register':
        await authenticate('register', {
          login: login.value,
          email: email.value,
          password: password.value,
        })
        step.value = 'registered'
        break
      case 'recover':
        await authenticate('request-password-reset', { email: email.value })
        step.value = 'verify'
        break
      case 'verify': {
        const response = await authenticate('verify-otc', {
          email: email.value,
          code: code.value,
        })
        if (!response.reset_token)
          throw Error('Не получен токен сброса пароля.')
        token.value = response.reset_token
        step.value = 'reset'
        break
      }
      case 'reset':
        await authenticate(
          'reset-password',
          { new_password: password.value },
          token.value,
        )
        step.value = 'changed'
        break
    }
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <template v-if="labels[step]">
    <h1>{{ labels[step][0] }}</h1>
    <p v-if="step === 'verify'">Введите код, отправленный на {{ email }}.</p>
    <form @submit.prevent="submit">
      <label v-if="['login', 'register'].includes(step)" class="field"
        >Логин<input v-model.trim="login" required autocomplete="username"
      /></label>
      <label v-if="['register', 'recover'].includes(step)" class="field"
        >Электронная почта<input
          type="email"
          v-model.trim="email"
          autocomplete="email"
          required
      /></label>
      <label v-if="step === 'verify'" class="field"
        >Код<input v-model.trim="code" autocomplete="one-time-code" required
      /></label>
      <label v-if="newPassword || step === 'login'" class="field"
        >Пароль<input
          v-model="password"
          type="password"
          :autocomplete="newPassword ? 'new-password' : 'current-password'"
          required
      /></label>
      <label v-if="newPassword" class="field"
        >Повторите пароль<input
          v-model="repeat"
          type="password"
          autocomplete="new-password"
          required
      /></label>
      <p v-if="error" role="alert">{{ error }}</p>
      <button class="primary" :disabled="busy">
        {{ busy ? 'Подождите…' : labels[step][1] }}
      </button>
      <button
        v-if="['verify', 'reset'].includes(step)"
        type="button"
        :disabled="busy"
        @click="restartRecovery"
      >
        Запросить новый код
      </button>
    </form>
  </template>
  <h1 v-else>
    {{ step === 'registered' ? 'Аккаунт создан' : 'Пароль изменён' }}
  </h1>
  <div class="account-links">
    <template v-if="mode === 'login'"
      ><a href="#register">Регистрация</a
      ><a href="#recover">Забыли пароль?</a></template
    ><a v-else href="#login">Вернуться ко входу</a>
  </div>
</template>
<style scoped>
h1 {
  font-size: 30px;
}
form {
  display: grid;
  gap: 15px;
  margin-top: 24px;
}
input {
  width: 100%;
  padding: 10px 12px;
}
.primary {
  text-align: center;
}
.account-links {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-top: 22px;
}
a {
  color: #e1b580;
}
</style>
