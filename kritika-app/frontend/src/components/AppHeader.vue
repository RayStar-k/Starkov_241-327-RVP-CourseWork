<template>
  <header class="bg-white border-b border-gray-200 sticky top-0 z-50">
    <div class="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8">
      <div class="flex items-center justify-between h-14">
        <RouterLink to="/catalog" class="font-bold text-xl text-primary-700 tracking-tight">
          Критика
        </RouterLink>

        <form @submit.prevent="onSearch" class="hidden sm:flex flex-1 max-w-md mx-6">
          <div class="relative w-full">
            <input
              v-model="searchQuery"
              type="search"
              placeholder="Поиск книг и фильмов..."
              class="input pl-9 py-1.5 text-sm"
            />
            <svg class="absolute left-2.5 top-2 w-4 h-4 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-4.35-4.35M17 11A6 6 0 1 1 5 11a6 6 0 0 1 12 0z"/>
            </svg>
          </div>
        </form>

        <nav class="flex items-center gap-1">
          <RouterLink to="/feed"
            class="hidden sm:inline-flex items-center px-3 py-1.5 text-sm font-medium text-gray-600 hover:text-primary-700 rounded-lg hover:bg-gray-50"
            active-class="text-primary-700 bg-primary-50">
            Лента
          </RouterLink>
          <RouterLink to="/catalog"
            class="hidden sm:inline-flex items-center px-3 py-1.5 text-sm font-medium text-gray-600 hover:text-primary-700 rounded-lg hover:bg-gray-50"
            active-class="text-primary-700 bg-primary-50">
            Каталог
          </RouterLink>

          <template v-if="auth.isLoggedIn">
            <RouterLink v-if="auth.isAdmin" to="/admin/users"
              class="hidden sm:inline-flex items-center px-3 py-1.5 text-sm font-medium text-gray-600 hover:text-primary-700 rounded-lg hover:bg-gray-50"
              active-class="text-primary-700 bg-primary-50">
              Пользователи
            </RouterLink>
            <RouterLink v-if="auth.isAdmin" to="/admin/moderation"
              class="hidden sm:inline-flex items-center px-3 py-1.5 text-sm font-medium text-gray-600 hover:text-primary-700 rounded-lg hover:bg-gray-50"
              active-class="text-primary-700 bg-primary-50">
              Модерация
            </RouterLink>
            <RouterLink :to="`/profile/${auth.user.username}`"
              class="flex items-center gap-2 ml-1 px-2 py-1 rounded-lg hover:bg-gray-50 transition-colors">
              <AvatarImg :src="auth.user.avatar_url" :name="auth.user.nickname" size="sm" />
              <span class="hidden sm:block text-sm font-medium text-gray-700">{{ auth.user.nickname }}</span>
            </RouterLink>
            <button @click="handleLogout" class="btn-secondary ml-1 py-1.5 text-xs">
              Выйти
            </button>
          </template>
          <template v-else>
            <RouterLink to="/login" class="btn-secondary py-1.5">Войти</RouterLink>
            <RouterLink to="/register" class="btn-primary py-1.5 ml-1">Регистрация</RouterLink>
          </template>
        </nav>
      </div>
    </div>
  </header>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useNotificationStore } from '@/stores/notification'
import AvatarImg from '@/components/AvatarImg.vue'

const auth = useAuthStore()
const notify = useNotificationStore()
const router = useRouter()
const searchQuery = ref('')

function onSearch() {
  if (searchQuery.value.trim()) {
    router.push({ path: '/catalog', query: { search: searchQuery.value.trim() } })
    searchQuery.value = ''
  }
}

async function handleLogout() {
  await auth.logout()
  router.push('/catalog')
  notify.success('Вы вышли из аккаунта')
}
</script>
