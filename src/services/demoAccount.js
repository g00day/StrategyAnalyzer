// Browser-local demo accounts. The verifier is never sent over the network.
const prefix = 'strategy-analyzer:account:'
export const sessionKey = 'strategy-analyzer:session'
const storageKey = (email) => prefix + email.trim().toLowerCase()
const toHex = (bytes) =>
  Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
const randomHex = (n) => toHex(crypto.getRandomValues(new Uint8Array(n)))
async function verifier(secret, salt) {
  const encoder = new TextEncoder()
  const key = await crypto.subtle.importKey(
    'raw',
    encoder.encode(secret),
    'PBKDF2',
    false,
    ['deriveBits'],
  )
  const bits = await crypto.subtle.deriveBits(
    {
      name: 'PBKDF2',
      salt: encoder.encode(salt),
      iterations: 600000,
      hash: 'SHA-256',
    },
    key,
    256,
  )
  return toHex(new Uint8Array(bits))
}
async function credentials(password) {
  const salt = randomHex(16)
  const code = randomHex(16).match(/.{4}/g).join('-')
  const [passwordHash, recoveryHash] = await Promise.all([
    verifier(password, salt),
    verifier(code, salt),
  ])
  return { record: { salt, passwordHash, recoveryHash }, code }
}
export async function register(email, password) {
  const key = storageKey(email)
  if (localStorage.getItem(key))
    throw Error('Этот адрес уже зарегистрирован в браузере.')
  const { record, code } = await credentials(password)
  if (localStorage.getItem(key))
    throw Error('Этот адрес уже зарегистрирован в браузере.')
  localStorage.setItem(key, JSON.stringify(record))
  return code
}
export async function login(email, password) {
  const record = JSON.parse(localStorage.getItem(storageKey(email)))
  if (
    !record ||
    (await verifier(password, record.salt)) !== record.passwordHash
  )
    throw Error('Проверьте почту и пароль.')
}
export async function recover(email, recovery, password) {
  const key = storageKey(email)
  const raw = localStorage.getItem(key)
  const record = JSON.parse(raw)
  if (
    !record ||
    (await verifier(recovery.trim().toLowerCase(), record.salt)) !==
      record.recoveryHash
  )
    throw Error('Проверьте почту и резервный код.')
  const next = await credentials(password)
  if (raw !== localStorage.getItem(key))
    throw Error('Данные изменились. Попробуйте ещё раз.')
  localStorage.setItem(key, JSON.stringify(next.record))
  return next.code
}
