import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { api } from '../api'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token'))
  const user = ref<{ id: string; name: string; email: string; family_id: string | null } | null>(null)

  const isLoggedIn = computed(() => !!token.value)
  const hasFamily = computed(() => isLoggedIn.value && !!user.value?.family_id)

  async function login(email: string, password: string) {
    const data: any = await api.post('/auth/login', { email, password })
    token.value = data.token
    user.value = data.user
    localStorage.setItem('token', data.token)
  }

  async function register(name: string, email: string, password: string) {
    const data: any = await api.post('/auth/register', { name, email, password })
    token.value = data.token
    user.value = data.user
    localStorage.setItem('token', data.token)
    return data
  }

  async function createFamily(name: string) {
    const data: any = await api.post('/family/create', { name })
    token.value = data.token
    if (user.value) user.value.family_id = data.family?.id
    localStorage.setItem('token', data.token)
    return data
  }

  async function joinFamily(inviteCode: string) {
    const data: any = await api.post('/family/join-user', { invite_code: inviteCode })
    token.value = data.token
    if (user.value) user.value.family_id = data.family?.id
    localStorage.setItem('token', data.token)
    return data
  }

  function logout() {
    token.value = null
    user.value = null
    localStorage.removeItem('token')
  }

  return { token, user, isLoggedIn, hasFamily, login, register, createFamily, joinFamily, logout }
})