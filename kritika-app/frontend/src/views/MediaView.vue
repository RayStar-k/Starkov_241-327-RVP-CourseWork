<template>
  <div class="page-container">
    <div v-if="loading" class="animate-pulse space-y-4">
      <div class="h-8 bg-gray-200 rounded w-1/2"></div>
      <div class="h-64 bg-gray-200 rounded"></div>
    </div>

    <template v-else-if="item">
      <div class="flex flex-col sm:flex-row gap-6 mb-8">
        <div class="flex-shrink-0">
          <div class="w-36 sm:w-48 aspect-[2/3] rounded-xl overflow-hidden bg-gray-100 shadow-md">
            <img v-if="item.cover_url" :src="item.cover_url" :alt="item.title" class="w-full h-full object-cover" />
            <div v-else class="w-full h-full flex items-center justify-center text-5xl opacity-20">
              {{ item.type === 'book' ? '📖' : '🎬' }}
            </div>
          </div>

          <label v-if="auth.isAdmin" class="mt-2 btn-secondary w-full text-xs cursor-pointer justify-center">
            <input type="file" accept="image/jpeg,image/png,image/webp" class="hidden" @change="uploadCover" />
            Сменить обложку
          </label>
        </div>

        <div class="flex-1 min-w-0">
          <div class="flex items-start justify-between gap-2 flex-wrap">
            <div>
              <span class="badge mb-2"
                :class="item.type === 'book' ? 'bg-blue-100 text-blue-700' : 'bg-purple-100 text-purple-700'">
                {{ item.type === 'book' ? 'Книга' : 'Фильм' }}
              </span>
              <h1 class="text-2xl sm:text-3xl font-bold text-gray-900 leading-tight">{{ item.title }}</h1>
              <p v-if="item.original_title" class="text-sm text-gray-400 mt-0.5 italic">{{ item.original_title }}</p>
            </div>
            <div v-if="auth.isAdmin" class="flex gap-2">
              <RouterLink :to="`/admin/media/${item.id}/edit`" class="btn-secondary text-xs py-1">Редактировать</RouterLink>
              <button @click="deleteItem" class="btn-danger text-xs py-1">Удалить</button>
            </div>
          </div>

          <div class="mt-3 flex flex-wrap gap-4 text-sm text-gray-600">
            <span v-if="item.author">
              <strong>{{ item.type === 'book' ? 'Автор' : 'Режиссёр' }}:</strong> {{ item.author.name }}
            </span>
            <span v-if="item.genre"><strong>Жанр:</strong> {{ item.genre.name }}</span>
            <span><strong>Год:</strong> {{ item.year }}</span>
          </div>

          <div class="mt-4 flex items-center gap-3">
            <div class="text-3xl font-bold text-primary-700">{{ item.avg_rating || '—' }}</div>
            <div>
              <StarRating :rating="item.avg_rating" :show-value="false" />
              <p class="text-xs text-gray-400 mt-0.5">{{ item.reviews_count }} рецензий</p>
            </div>
          </div>

          <p v-if="item.description" class="mt-4 text-sm text-gray-600 leading-relaxed max-w-prose">
            {{ item.description }}
          </p>

          <div class="mt-5">
            <RouterLink
              v-if="auth.isLoggedIn && !userReviewId"
              :to="`/reviews/new?mediaId=${item.id}`"
              class="btn-primary">
              Написать рецензию
            </RouterLink>
            <RouterLink
              v-else-if="auth.isLoggedIn && userReviewId"
              :to="`/reviews/${userReviewId}/edit`"
              class="btn-secondary">
              Редактировать мою рецензию
            </RouterLink>
            <RouterLink v-else to="/login" class="btn-secondary">
              Войдите, чтобы написать рецензию
            </RouterLink>
          </div>
        </div>
      </div>

      <section class="mb-8" v-if="adaptations.length || auth.isAdmin">
        <h2 class="text-lg font-semibold text-gray-900 mb-3">Связанные произведения</h2>

        <div v-if="adaptations.length" class="flex gap-3 overflow-x-auto pb-2">
          <div
            v-for="a in adaptations"
            :key="a.source_id + a.adaptation_id"
            class="relative flex-shrink-0">
            <RouterLink
              :to="`/media/${linkedItem(a).id}`"
              class="card flex-shrink-0 w-32 hover:shadow-md transition-shadow block">
              <div class="aspect-[2/3] bg-gray-100 overflow-hidden">
                <img v-if="linkedItem(a).cover_url" :src="linkedItem(a).cover_url" :alt="linkedItem(a).title"
                  class="w-full h-full object-cover" />
                <div v-else class="w-full h-full flex items-center justify-center text-2xl opacity-20">
                  {{ linkedItem(a).type === 'book' ? '📖' : '🎬' }}
                </div>
              </div>
              <div class="p-2">
                <p class="text-xs font-medium text-gray-900 line-clamp-2 leading-snug">{{ linkedItem(a).title }}</p>
                <p class="text-xs text-gray-400">{{ linkedItem(a).year }}</p>
                <p class="text-xs text-primary-600 mt-0.5">{{ relationLabel(a) }}</p>
              </div>
            </RouterLink>
            <button v-if="auth.isAdmin" @click.prevent="startEditAdaptation(a)"
              class="absolute top-1 left-1 w-5 h-5 bg-blue-500 hover:bg-blue-600 text-white rounded-full text-xs flex items-center justify-center leading-none transition-colors"
              title="Редактировать связь">✎</button>
            <button v-if="auth.isAdmin" @click.prevent="removeAdaptation(a)"
              class="absolute top-1 right-1 w-5 h-5 bg-red-500 hover:bg-red-600 text-white rounded-full text-xs flex items-center justify-center leading-none transition-colors"
              title="Удалить связь">×</button>
          </div>
        </div>

        <div v-if="auth.isAdmin" class="mt-3">
          <button @click="showAdaptationForm = !showAdaptationForm" class="btn-secondary text-xs">
            + Добавить связь
          </button>
          <div v-if="showAdaptationForm" class="mt-2 card p-4 space-y-3 max-w-md">
            <div class="relative">
              <input v-model="adaptationSearch" @input="searchAdaptationMedia"
                class="input text-sm" placeholder="Поиск произведения по названию..." />
              <div v-if="adaptationSuggestions.length"
                class="absolute z-10 w-full mt-1 card shadow-lg max-h-40 overflow-y-auto">
                <button
                  v-for="m in adaptationSuggestions"
                  :key="m.id"
                  type="button"
                  @click="selectAdaptationMedia(m)"
                  class="w-full px-3 py-2 text-left text-sm hover:bg-gray-50 transition-colors flex items-center gap-2">
                  <span class="badge text-xs flex-shrink-0"
                    :class="m.type === 'book' ? 'bg-blue-100 text-blue-700' : 'bg-purple-100 text-purple-700'">
                    {{ m.type === 'book' ? 'Книга' : 'Фильм' }}
                  </span>
                  <span class="truncate">{{ m.title }} ({{ m.year }})</span>
                </button>
              </div>
            </div>
            <p v-if="selectedAdaptationMedia" class="text-xs text-primary-600">
              Выбрано: {{ selectedAdaptationMedia.title }}
            </p>
            <select v-model="newAdaptation.relation_type" class="input text-sm">
              <option value="adaptation">Экранизация</option>
              <option value="sequel">Сиквел</option>
              <option value="other">Другое</option>
            </select>
            <div class="flex gap-2">
              <button @click="addAdaptation" class="btn-primary text-xs py-1"
                :disabled="!selectedAdaptationMedia">Сохранить</button>
              <button @click="cancelAdaptationForm" class="btn-secondary text-xs py-1">Отмена</button>
            </div>
          </div>
        </div>
      </section>

      <div v-if="editingAdaptation" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
        <div class="card p-6 w-full max-w-sm space-y-4">
          <h3 class="font-semibold">Изменить тип связи</h3>
          <p class="text-sm text-gray-600 truncate">
            {{ editingAdaptation.source_id === item.id ? editingAdaptation.adaptation?.title : editingAdaptation.source?.title }}
          </p>
          <select v-model="editAdaptationRelation" class="input text-sm">
            <option value="adaptation">Экранизация / Первоисточник</option>
            <option value="sequel">Сиквел / Предшественник</option>
            <option value="other">Другое</option>
          </select>
          <div class="flex gap-2 justify-end">
            <button @click="cancelEditAdaptation" class="btn-secondary">Отмена</button>
            <button @click="saveEditAdaptation" class="btn-primary">Сохранить</button>
          </div>
        </div>
      </div>

      <section>
        <div class="flex items-center justify-between mb-4">
          <h2 class="text-lg font-semibold text-gray-900">Рецензии</h2>
          <select v-model="reviewSort" @change="loadReviews" class="input w-auto text-sm py-1">
            <option value="date">По дате</option>
            <option value="rating">По оценке</option>
          </select>
        </div>

        <div v-if="reviewsLoading" class="space-y-3">
          <div v-for="n in 3" :key="n" class="card p-4 animate-pulse h-24 bg-gray-100" />
        </div>

        <div v-else-if="reviews.length === 0" class="text-center py-10 text-gray-400">
          <p>Рецензий пока нет. Станьте первым!</p>
        </div>

        <div v-else class="space-y-3">
          <ReviewCard
            v-for="r in reviews"
            :key="r.id"
            :review="r"
            @delete="deleteReview"
          />
        </div>

        <div v-if="reviewTotal > reviews.length" class="mt-4 text-center">
          <button @click="loadMoreReviews" class="btn-secondary" :disabled="reviewsLoading">
            Загрузить ещё
          </button>
        </div>
      </section>

    </template>

    <div v-else class="text-center py-20 text-gray-400">
      <p>Произведение не найдено</p>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch, reactive } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { media as mediaApi, reviews as reviewsApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useNotificationStore } from '@/stores/notification'
import StarRating from '@/components/StarRating.vue'
import ReviewCard from '@/components/ReviewCard.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const notify = useNotificationStore()

const item = ref(null)
const adaptations = ref([])
const reviews = ref([])
const reviewTotal = ref(0)
const reviewPage = ref(1)
const reviewSort = ref('date')
const loading = ref(true)
const reviewsLoading = ref(false)
const showAdaptationForm = ref(false)
const newAdaptation = reactive({ relation_type: 'adaptation' })
const adaptationSearch = ref('')
const adaptationSuggestions = ref([])
const selectedAdaptationMedia = ref(null)
const editingAdaptation = ref(null)
const editAdaptationRelation = ref('adaptation')

const userReviewId = computed(() => {
  if (!auth.isLoggedIn) return null
  const r = reviews.value.find((r) => r.user_id === auth.user.id)
  return r?.id || null
})

function linkedItem(a) {
  return a.source_id === item.value.id ? a.adaptation : a.source
}

function relationLabel(a) {
  const isSource = a.source_id === item.value.id
  const forward = { adaptation: 'Экранизация', sequel: 'Сиквел', other: 'Связано' }
  const reverse = { adaptation: 'Первоисточник', sequel: 'Предшественник', other: 'Связано' }
  return (isSource ? forward : reverse)[a.relation_type] || a.relation_type
}

function startEditAdaptation(a) {
  editingAdaptation.value = a
  editAdaptationRelation.value = a.relation_type
}

function cancelEditAdaptation() {
  editingAdaptation.value = null
}

async function saveEditAdaptation() {
  const a = editingAdaptation.value
  await mediaApi.updateAdaptation(a.source_id, a.adaptation_id, { relation_type: editAdaptationRelation.value })
  notify.success('Связь обновлена')
  editingAdaptation.value = null
  await load()
}

let adaptationSearchTimer = null
function searchAdaptationMedia() {
  clearTimeout(adaptationSearchTimer)
  const q = adaptationSearch.value.trim()
  if (!q) { adaptationSuggestions.value = []; return }
  adaptationSearchTimer = setTimeout(async () => {
    const res = await mediaApi.list({ search: q, limit: 8 })
    adaptationSuggestions.value = (res.data.items || []).filter((m) => m.id !== item.value.id)
  }, 300)
}

function selectAdaptationMedia(m) {
  selectedAdaptationMedia.value = m
  adaptationSearch.value = m.title
  adaptationSuggestions.value = []
}

function cancelAdaptationForm() {
  showAdaptationForm.value = false
  adaptationSearch.value = ''
  selectedAdaptationMedia.value = null
  adaptationSuggestions.value = []
  newAdaptation.relation_type = 'adaptation'
}

async function load() {
  loading.value = true
  try {
    const res = await mediaApi.get(route.params.id)
    item.value = res.data.item
    adaptations.value = res.data.adaptations || []
  } finally {
    loading.value = false
  }
  await loadReviews()
}

async function loadReviews(reset = true) {
  if (reset) { reviewPage.value = 1; reviews.value = [] }
  reviewsLoading.value = true
  try {
    const res = await mediaApi.listReviews(item.value.id, { page: reviewPage.value, sort: reviewSort.value })
    reviews.value = reset ? res.data.reviews : [...reviews.value, ...res.data.reviews]
    reviewTotal.value = res.data.total
  } finally {
    reviewsLoading.value = false
  }
}

async function loadMoreReviews() {
  reviewPage.value++
  await loadReviews(false)
}

async function deleteReview(id) {
  if (!confirm('Удалить рецензию?')) return
  await reviewsApi.delete(id)
  notify.success('Рецензия удалена')
  await loadReviews()
  await load()
}

async function deleteItem() {
  if (!confirm(`Удалить "${item.value.title}"?`)) return
  await mediaApi.delete(item.value.id)
  notify.success('Произведение удалено')
  router.push('/catalog')
}

async function uploadCover(e) {
  const file = e.target.files[0]
  if (!file) return
  const fd = new FormData()
  fd.append('cover', file)
  await mediaApi.uploadCover(item.value.id, fd)
  notify.success('Обложка обновлена')
  await load()
}

async function addAdaptation() {
  if (!selectedAdaptationMedia.value) return
  await mediaApi.addAdaptation(item.value.id, {
    adaptation_id: selectedAdaptationMedia.value.id,
    relation_type: newAdaptation.relation_type,
  })
  notify.success('Связь добавлена')
  cancelAdaptationForm()
  await load()
}

async function removeAdaptation(a) {
  if (!confirm('Удалить эту связь?')) return
  await mediaApi.removeAdaptation(a.source_id, a.adaptation_id)
  notify.success('Связь удалена')
  await load()
}

watch(() => route.params.id, (newId, oldId) => {
  if (newId && newId !== oldId) load()
})

onMounted(load)
</script>
