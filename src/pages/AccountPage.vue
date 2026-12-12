<script setup>
import { ref, computed } from 'vue'
import { register, login, recover } from '../services/demoAccount.js'
const props = defineProps({ mode: String })
const emit = defineEmits(['signed-in'])
const email = ref(''),
  password = ref(''),
  confirm = ref(''),
  recovery = ref('')
const error = ref(''),
  newCode = ref(''),
  busy = ref(false)
const title = computed(
  () =>
    ({
      login: 'Вход',
      register: 'Регистрация',
      recover: 'Восстановление пароля',
    })[props.mode],
)
async function submit() {
  error.value = ''
  if (props.mode !== 'login' && password.value !== confirm.value) {
    error.value = 'Пароли не совпадают.'
    return
  }
  busy.value = true
  try {
    if (props.mode === 'login') {
      await login(email.value, password.value)
      emit('signed-in', email.value.trim().toLowerCase())
    } else if (props.mode === 'register')
      newCode.value = await register(email.value, password.value)
    else
      newCode.value = await recover(email.value, recovery.value, password.value)
    password.value = confirm.value = recovery.value = ''
  } catch (e) {
    error.value =
      e instanceof DOMException
        ? 'Не удалось сохранить данные. Проверьте доступ к хранилищу браузера.'
        : e.message
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <template v-if="newCode">
    <h1>{{ mode === 'register' ? 'Аккаунт создан' : 'Пароль изменён' }}</h1>
    <p>
      Сохраните резервный код. Он понадобится для восстановления доступа в этом
      браузере.
    </p>
    <output class="backup">{{ newCode }}</output><a
      class="primary"
      href="#login"
      >Перейти ко входу</a
    >
  </template>
  <template v-else>
    <h1>{{ title }}</h1>
    <p>
      {{
        mode === 'recover'
          ? 'Введите резервный код, который вы сохранили при регистрации.'
          : 'Демо-аккаунт хранится в этом браузере.'
      }}
    </p>
    <form @submit.prevent="submit">
      <label class="field"
        >Электронная почта<input
          type="email"
          v-model.trim="email"
          autocomplete="email"
          required
      /></label>
      <label v-if="mode === 'recover'" class="field"
        >Резервный код<input
          v-model.trim="recovery"
          autocomplete="off"
          required
      /></label>
      <label class="field"
        >{{ mode === 'recover' ? 'Новый пароль' : 'Пароль'
        }}<input
          type="password"
          v-model="password"
          :minlength="mode === 'login' ? 1 : 8"
          :autocomplete="mode === 'login' ? 'current-password' : 'new-password'"
          required
        /><small v-if="mode !== 'login'">Минимум 8 символов</small></label
      >
      <label v-if="mode !== 'login'" class="field"
        >Повторите пароль<input
          type="password"
          v-model="confirm"
          autocomplete="new-password"
          required
      /></label>
      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <button class="primary" :disabled="busy">
        {{
          busy
            ? 'Подождите…'
            : {
                login: 'Войти',
                register: 'Создать аккаунт',
                recover: 'Изменить пароль',
              }[mode]
        }}
      </button>
    </form>
    <div class="account-links">
      <a v-if="mode !== 'login'" href="#login">Вернуться ко входу</a
      ><a v-if="mode === 'login'" href="#register">Регистрация</a
      ><a v-if="mode === 'login'" href="#recover">Забыли пароль?</a>
    </div>
  </template>
</template>
<style scoped>
h1 {
  font-size: 30px;
}
p {
  color: #c1bbb1;
}
form,
.account-links {
  display: grid;
  gap: 15px;
  margin-top: 24px;
}
.account input {
  width: 100%;
  padding: 10px 12px;
}
.primary {
  text-align: center;
  display: block;
  text-decoration: none;
}
.account-links {
  display: flex;
  justify-content: space-between;
  flex-wrap: wrap;
}
.account-links a {
  color: #e1b580;
}
.error {
  color: #efb6a4;
  margin: 0;
}
.backup {
  display: block;
  overflow-wrap: anywhere;
  user-select: all;
  color: #f0ba72;
  border: 1px solid #554b3c;
  padding: 12px;
  margin: 20px 0;
}
</style>
