<template>
  <div class="min-h-[80vh] flex items-center justify-center px-4">
    <div class="w-full max-w-sm">
      <div class="card p-8">
        <h1 class="text-2xl font-bold text-gray-900 mb-1">Добро пожаловать</h1>
        <p class="text-sm text-gray-500 mb-6">Войдите в аккаунт Критики</p>

        <form @submit.prevent="handleSubmit" class="space-y-4">
          <div>
            <label class="label">Email</label>
            <input v-model="form.email" type="email" class="input" placeholder="you@example.com" required />
          </div>
          <div>
            <label class="label">Пароль</label>
            <input v-model="form.password" type="password" class="input" placeholder="••••••••" required />
          </div>

          <p v-if="errorMsg" class="text-sm text-red-600">{{ errorMsg }}</p>

          <button type="submit" class="btn-primary w-full" :disabled="loading">
            {{ loading ? 'Загрузка...' : 'Войти' }}
          </button>
        </form>

        <p class="mt-5 text-sm text-center text-gray-500">
          Нет аккаунта?
          <RouterLink to="/register" class="text-primary-600 hover:underline font-medium">
            Зарегистрироваться
          </RouterLink>
        </p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useNotificationStore } from '@/stores/notification'

const auth = useAuthStore()
const notify = useNotificationStore()
const router = useRouter()
const route = useRoute()

const form = reactive({ email: '', password: '' })
const loading = ref(false)
const errorMsg = ref('')

async function handleSubmit() {
  loading.value = true
  errorMsg.value = ''
  try {
    await auth.login(form)
    notify.success('Добро пожаловать!')
    router.push(route.query.redirect || '/catalog')
  } catch (e) {
    errorMsg.value = e.response?.data?.error || 'Ошибка при входе'
  } finally {
    loading.value = false
  }
}
</script>
