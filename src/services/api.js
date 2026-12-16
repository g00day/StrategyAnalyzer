import { ref } from 'vue'
const base = (import.meta.env.VITE_API_BASE || '/api').replace(/\/$/, '')
const sessionKey = 'strategy-analyzer:jwt'
export const session = ref(
  JSON.parse(sessionStorage.getItem(sessionKey) || 'null'),
)
export function signOut() {
  sessionStorage.removeItem(sessionKey)
  session.value = null
  location.hash = 'login'
}
export async function request(
  path,
  { method = 'GET', body, signal, token = session.value?.token } = {},
) {
  const headers = { Accept: 'application/json' }
  if (token) headers.Authorization = 'Bearer ' + token
  if (body) headers['Content-Type'] = 'application/json'
  let response
  try {
    response = await fetch(base + path, {
      method,
      signal,
      headers,
      body: JSON.stringify(body),
      cache: 'no-store',
    })
  } catch (error) {
    if (signal?.aborted) throw error
    throw Error('Сервер недоступен. Проверьте подключение и повторите попытку.')
  }
  if (response.status === 401 && token && token === session.value?.token)
    signOut()
  const data =
    response.status === 204
      ? {}
      : await response.json().catch(() => {
          throw Error(
            'Сервер вернул некорректный ответ. Проверьте маршрут API.',
          )
        })
  if (!response.ok || data.status === 'error')
    throw Error(
      data.error || data.message || 'Ошибка запроса ' + response.status,
    )
  return data
}
export async function authenticate(action, body, token) {
  const result = await request('/auth/' + action, {
    method: 'POST',
    body,
    token: token || null,
  })
  if (action === 'login') {
    if (!result.token) throw Error('Сервер не вернул токен входа.')
    session.value = { login: body.login, token: result.token }
    sessionStorage.setItem(sessionKey, JSON.stringify(session.value))
    location.hash = '2'
  }
  return result
}
