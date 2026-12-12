import { ref } from 'vue'
import { sessionKey } from '../services/demoAccount.js'

export function useSession() {
  const account = ref(sessionStorage.getItem(sessionKey) || '')
  function signedIn(email) {
    sessionStorage.setItem(sessionKey, email)
    account.value = email
    location.hash = '2'
  }
  function signOut() {
    sessionStorage.removeItem(sessionKey)
    account.value = ''
    location.hash = 'login'
  }
  return { account, signedIn, signOut }
}
