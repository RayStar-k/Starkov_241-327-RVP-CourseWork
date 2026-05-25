<template>
  <div class="page-container max-w-2xl">
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-bold text-gray-900">Лента</h1>

      <div class="flex rounded-lg overflow-hidden border border-gray-200">
        <button
          @click="setMode('popular')"
          class="px-4 py-1.5 text-sm transition-colors"
          :class="mode === 'popular'
            ? 'bg-primary-600 text-white'
            : 'bg-white text-gray-600 hover:bg-gray-50'"
        >
          Популярные
        </button>
        <button
          @click="setMode('subscriptions')"
          class="px-4 py-1.5 text-sm transition-colors border-l border-gray-200"
          :class="mode === 'subscriptions'
            ? 'bg-primary-600 text-white'
            : 'bg-white text-gray-600 hover:bg-gray-50'"
        >
          По подпискам
        </button>
      </div>
    </div>

    <div v-if="mode === 'subscriptions' && !auth.isLoggedIn"
      class="text-center py-20 text-gray-400">
      <p class="text-4xl mb-3">🔒</p>
      <p class="font-medium">Войдите, чтобы видеть ленту подписок</p>
      <RouterLink to="/login" class="btn-primary mt-4 inline-flex">Войти</RouterLink>
    </div>

    <template v-else>
      <div v-if="loading && reviews.length === 0" class="space-y-4">
        <div v-for="n in 5" :key="n" class="card p-4 animate-pulse h-28 bg-gray-100" />
      </div>

      <div v-else-if="reviews.length === 0" class="text-center py-20 text-gray-400">
        <template v-if="mode === 'subscriptions'">
          <p class="text-4xl mb-3">🔖</p>
          <p class="font-medium">Лента пуста</p>
          <p class="text-sm mt-1">Подпишитесь на пользователей, чтобы видеть их рецензии</p>
          <RouterLink to="/catalog" class="btn-primary mt-4 inline-flex">Перейти в каталог</RouterLink>
        </template>
        <template v-else>
          <p class="text-4xl mb-3">📊</p>
          <p class="font-medium">Нет популярных рецензий</p>
          <p class="text-sm mt-1">Пока никто не оценил рецензии за последние 30 дней</p>
        </template>
      </div>

      <div v-else class="space-y-4">
        <ReviewCard v-for="r in reviews" :key="r.id" :review="r" :hide-actions="true" @delete="deleteReview" />
      </div>

      <div v-if="hasMore" class="mt-6 text-center">
        <button @click="loadMore" class="btn-secondary" :disabled="loading">
          {{ loading ? 'Загрузка...' : 'Загрузить ещё' }}
        </button>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { feed as feedApi, reviews as reviewsApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useNotificationStore } from '@/stores/notification'
import ReviewCard from '@/components/ReviewCard.vue'

const auth = useAuthStore()
const notify = useNotificationStore()
const reviews = ref([])
const total = ref(0)
const page = ref(1)
const limit = 20
const loading = ref(false)
const mode = ref('popular')

const hasMore = computed(() => reviews.value.length < total.value)

function setMode(m) {
  if (mode.value === m) return
  mode.value = m
  if (m === 'subscriptions' && !auth.isLoggedIn) return
  loadFeed(true)
}

async function loadFeed(reset = true) {
  loading.value = true
  if (reset) { page.value = 1; reviews.value = [] }
  try {
    const res = await feedApi.get({ page: page.value, limit, mode: mode.value })
    reviews.value = reset ? res.data.reviews : [...reviews.value, ...res.data.reviews]
    total.value = res.data.total
  } finally {
    loading.value = false
  }
}

async function loadMore() {
  page.value++
  await loadFeed(false)
}

async function deleteReview(id) {
  if (!confirm('Удалить рецензию?')) return
  await reviewsApi.delete(id)
  notify.success('Рецензия удалена')
  reviews.value = reviews.value.filter((r) => r.id !== id)
  total.value = Math.max(0, total.value - 1)
}

onMounted(() => loadFeed())
</script>
