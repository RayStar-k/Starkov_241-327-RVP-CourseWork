import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { auth as authApi } from '@/api'

export const useAuthStore = defineStore('auth', () => {
  const user = ref(null)
  const initialized = ref(false)

  const isLoggedIn = computed(() => !!user.value)
  const isAdmin = computed(() => user.value?.role === 'admin')

  async function fetchMe() {
    try {
      const res = await authApi.me()
      user.value = res.data.user
    } catch {
      user.value = null
    } finally {
      initialized.value = true
    }
  }

  async function login(data) {
    const res = await authApi.login(data)
    user.value = res.data.user
    return res.data.user
  }

  async function register(data) {
    const res = await authApi.register(data)
    user.value = res.data.user
    return res.data.user
  }

  async function logout() {
    await authApi.logout()
    user.value = null
  }

  return { user, initialized, isLoggedIn, isAdmin, fetchMe, login, register, logout }
})
