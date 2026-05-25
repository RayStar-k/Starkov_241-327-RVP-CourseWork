<template>
  <div class="page-container">
    <div class="flex flex-wrap gap-3 mb-6 items-end">
      <div class="flex-1 min-w-[200px]">
        <label class="label">Поиск</label>
        <input v-model="filters.search" @input="debouncedLoad" type="search" class="input" placeholder="Название..." />
      </div>

      <div>
        <label class="label">Тип</label>
        <select v-model="filters.type" @change="loadMedia" class="input">
          <option value="">Все</option>
          <option value="book">Книги</option>
          <option value="movie">Фильмы</option>
        </select>
      </div>

      <div>
        <label class="label">Жанр</label>
        <select v-model="filters.genre_id" @change="loadMedia" class="input">
          <option value="">Все жанры</option>
          <option v-for="g in genreList" :key="g.id" :value="g.id">{{ g.name }}</option>
        </select>
      </div>

      <div>
        <label class="label">Сортировка</label>
        <select v-model="filters.sort" @change="loadMedia" class="input">
          <option value="created_at">Новинки</option>
          <option value="rating">По рейтингу</option>
          <option value="year">По году</option>
          <option value="reviews">По рецензиям</option>
        </select>
      </div>

      <RouterLink v-if="auth.isAdmin" to="/admin/media/new" class="btn-primary flex-shrink-0">
        + Добавить произведение
      </RouterLink>
    </div>

    <div v-if="loading" class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 gap-4">
      <div v-for="n in 10" :key="n" class="card aspect-[2/3] animate-pulse bg-gray-100" />
    </div>

    <div v-else-if="items.length === 0" class="text-center py-20 text-gray-400">
      <p class="text-4xl mb-3">📚</p>
      <p class="font-medium">Ничего не найдено</p>
      <p class="text-sm mt-1">Попробуйте изменить фильтры</p>
    </div>

    <div v-else class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 gap-4">
      <MediaCard v-for="item in items" :key="item.id" :item="item" />
    </div>

    <div v-if="totalPages > 1" class="flex justify-center items-center gap-2 mt-8">
      <button @click="changePage(page - 1)" :disabled="page <= 1" class="btn-secondary py-1.5 px-3">‹</button>
      <span class="text-sm text-gray-600">{{ page }} / {{ totalPages }}</span>
      <button @click="changePage(page + 1)" :disabled="page >= totalPages" class="btn-secondary py-1.5 px-3">›</button>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { media as mediaApi, genres as genresApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import MediaCard from '@/components/MediaCard.vue'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()

const items = ref([])
const total = ref(0)
const page = ref(1)
const limit = 20
const loading = ref(false)
const genreList = ref([])

const filters = reactive({
  search: route.query.search || '',
  type: route.query.type || '',
  genre_id: route.query.genre_id || '',
  sort: route.query.sort || 'created_at',
})

const totalPages = computed(() => Math.ceil(total.value / limit))

let debounceTimer = null
function debouncedLoad() {
  clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => loadMedia(), 400)
}

async function loadMedia(resetPage = true) {
  if (resetPage) page.value = 1
  loading.value = true
  const params = { page: page.value, limit, ...filters }
  Object.keys(params).forEach((k) => !params[k] && delete params[k])
  router.replace({ query: params })
  try {
    const res = await mediaApi.list(params)
    items.value = res.data.items || []
    total.value = res.data.total || 0
  } catch {
    items.value = []
  } finally {
    loading.value = false
  }
}

async function changePage(p) {
  page.value = p
  await loadMedia(false)
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

onMounted(async () => {
  const res = await genresApi.list()
  genreList.value = res.data.genres || []
  await loadMedia()
})

watch(() => route.query.search, (s) => {
  if (s !== filters.search) {
    filters.search = s || ''
    loadMedia()
  }
})
</script>
