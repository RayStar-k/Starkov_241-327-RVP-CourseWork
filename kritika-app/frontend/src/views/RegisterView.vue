<template>
  <div class="min-h-[80vh] flex items-center justify-center px-4 py-8">
    <div class="w-full max-w-sm">
      <div class="card p-8">
        <h1 class="text-2xl font-bold text-gray-900 mb-1">Регистрация</h1>
        <p class="text-sm text-gray-500 mb-6">Создайте аккаунт на Критике</p>

        <form @submit.prevent="handleSubmit" class="space-y-4">
          <div>
            <label class="label">Имя пользователя</label>
            <input v-model="form.username" type="text" class="input" placeholder="username" required minlength="3" maxlength="30" />
            <p class="text-xs text-gray-400 mt-1">Только латиница, цифры и _</p>
          </div>
          <div>
            <label class="label">Отображаемое имя</label>
            <input v-model="form.nickname" type="text" class="input" placeholder="Иван Петров" required minlength="1" maxlength="50" />
          </div>
          <div>
            <label class="label">Email</label>
            <input v-model="form.email" type="email" class="input" placeholder="you@example.com" required />
          </div>
          <div>
            <label class="label">Пароль</label>
            <input v-model="form.password" type="password" class="input" placeholder="Минимум 8 символов" required minlength="8" />
          </div>

          <p v-if="errorMsg" class="text-sm text-red-600">{{ errorMsg }}</p>

          <button type="submit" class="btn-primary w-full" :disabled="loading">
            {{ loading ? 'Загрузка...' : 'Создать аккаунт' }}
          </button>
        </form>

        <p class="mt-5 text-sm text-center text-gray-500">
          Уже есть аккаунт?
          <RouterLink to="/login" class="text-primary-600 hover:underline font-medium">Войти</RouterLink>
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

const form = reactive({ username: '', nickname: '', email: '', password: '' })
const loading = ref(false)
const errorMsg = ref('')

async function handleSubmit() {
  loading.value = true
  errorMsg.value = ''
  try {
    const user = await auth.register(form)
    notify.success('Добро пожаловать!')
    router.push(route.query?.redirect || '/catalog')
  } catch (e) {
    errorMsg.value = e.response?.data?.error || 'Ошибка при регистрации'
  } finally {
    loading.value = false
  }
}
</script>
