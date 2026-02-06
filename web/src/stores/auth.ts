import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { adminApi } from '@/api'
import type { Admin } from '@/api/types'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string>(localStorage.getItem('token') || '')
  const admin = ref<Admin | null>(null)

  const isLoggedIn = computed(() => !!token.value)

  async function login(username: string, password: string) {
    const res = await adminApi.login(username, password)
    token.value = res.token
    admin.value = res.admin
    localStorage.setItem('token', res.token)
  }

  async function fetchProfile() {
    if (!token.value) return
    try {
      admin.value = await adminApi.getProfile()
    } catch {
      logout()
    }
  }

  function logout() {
    token.value = ''
    admin.value = null
    localStorage.removeItem('token')
  }

  return {
    token,
    admin,
    isLoggedIn,
    login,
    fetchProfile,
    logout
  }
})
