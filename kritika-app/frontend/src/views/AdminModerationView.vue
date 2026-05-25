<template>
  <div class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
    <div class="flex items-center justify-between mb-6">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">Модерация рецензий</h1>
        <p v-if="total > 0" class="text-sm text-gray-500 mt-1">
          Ожидают проверки: {{ total }}
        </p>
      </div>
    </div>

    <div v-if="loading" class="flex justify-center py-16">
      <svg class="animate-spin h-8 w-8 text-primary-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/>
        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v8z"/>
      </svg>
    </div>

    <div v-else-if="reviews.length === 0" class="text-center py-20">
      <svg class="mx-auto h-12 w-12 text-green-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2"
          d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"/>
      </svg>
      <p class="mt-3 text-gray-500 text-sm">Нет рецензий, ожидающих модерации</p>
    </div>

    <div v-else class="space-y-4">
      <div v-for="review in reviews" :key="review.id" class="card p-5">
        <div class="flex items-start justify-between gap-4 flex-wrap">
          <div class="flex items-center gap-3 min-w-0">
            <RouterLink :to="`/profile/${review.user?.username}`" class="flex-shrink-0">
              <AvatarImg :src="review.user?.avatar_url" :name="review.user?.nickname" size="sm" />
            </RouterLink>
            <div class="min-w-0">
              <RouterLink :to="`/profile/${review.user?.username}`"
                class="font-medium text-sm text-gray-900 hover:text-primary-700">
                {{ review.user?.nickname }}
              </RouterLink>
              <div class="flex items-center gap-1 text-xs text-gray-400">
                <span>на</span>
                <RouterLink :to="`/media/${review.media_item?.id}`"
                  class="text-primary-700 hover:underline font-medium truncate max-w-[180px]">
                  {{ review.media_item?.title }}
                </RouterLink>
              </div>
            </div>
          </div>
          <time class="text-xs text-gray-400 flex-shrink-0">{{ formatDate(review.created_at) }}</time>
        </div>

        <div class="mt-3 flex items-center gap-2">
          <StarRating :rating="review.rating" :show-value="true" />
          <span v-if="review.is_spoiler" class="badge bg-orange-100 text-orange-700 text-xs">Спойлер</span>
        </div>

        <p class="mt-2 text-sm text-gray-700 leading-relaxed whitespace-pre-wrap line-clamp-6">
          {{ review.body }}
        </p>
        <button v-if="isBodyLong(review.body)" @click="selectedReview = review"
          class="mt-1 text-xs text-primary-600 hover:text-primary-700 underline">
          Читать далее
        </button>

        <div v-if="review.tags?.length" class="mt-2 flex flex-wrap gap-1">
          <span v-for="tag in review.tags" :key="tag.id" class="badge-teal">
            #{{ tag.name }}
          </span>
        </div>

        <div class="mt-4 flex items-center gap-3 pt-4 border-t border-gray-100">
          <button
            @click="moderate(review.id, 'approve')"
            :disabled="processing[review.id]"
            class="btn-primary py-1.5 text-sm flex items-center gap-1.5 disabled:opacity-50">
            <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"/>
            </svg>
            Опубликовать
          </button>
          <button
            @click="moderate(review.id, 'reject')"
            :disabled="processing[review.id]"
            class="btn-danger py-1.5 text-sm flex items-center gap-1.5 disabled:opacity-50">
            <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/>
            </svg>
            Отклонить
          </button>
        </div>
      </div>
    </div>

    <div v-if="totalPages > 1" class="mt-6 flex justify-center gap-2">
      <button
        v-for="p in totalPages" :key="p"
        @click="loadPage(p)"
        class="px-3 py-1.5 text-sm rounded-lg border transition-colors"
        :class="p === page
          ? 'bg-primary-600 text-white border-primary-600'
          : 'border-gray-200 text-gray-600 hover:border-primary-400 hover:text-primary-600'">
        {{ p }}
      </button>
    </div>
  </div>

  <div v-if="selectedReview"
    class="fixed inset-0 bg-black/50 flex items-start justify-center z-50 p-4 overflow-y-auto"
    @click.self="selectedReview = null">
    <div class="card w-full max-w-2xl my-8 p-6">
      <div class="flex items-start justify-between gap-3 mb-4">
        <div class="flex items-center gap-3 min-w-0">
          <AvatarImg :src="selectedReview.user?.avatar_url" :name="selectedReview.user?.nickname" size="sm" />
          <div class="min-w-0">
            <p class="font-medium text-sm text-gray-900">{{ selectedReview.user?.nickname }}</p>
            <div class="flex items-center gap-1 text-xs text-gray-400">
              <span>на</span>
              <RouterLink :to="`/media/${selectedReview.media_item?.id}`"
                class="text-primary-700 hover:underline font-medium truncate max-w-[200px]"
                @click="selectedReview = null">
                {{ selectedReview.media_item?.title }}
              </RouterLink>
            </div>
          </div>
        </div>
        <button @click="selectedReview = null" class="text-gray-400 hover:text-gray-600 flex-shrink-0 p-1 -mt-1 -mr-1">
          <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/>
          </svg>
        </button>
      </div>

      <div class="flex items-center gap-2 flex-wrap mb-4">
        <StarRating :rating="selectedReview.rating" :show-value="true" />
        <span v-if="selectedReview.is_spoiler" class="badge bg-orange-100 text-orange-700 text-xs">Спойлер</span>
        <time class="text-xs text-gray-400">{{ formatDate(selectedReview.created_at) }}</time>
      </div>

      <p class="text-sm text-gray-700 leading-relaxed whitespace-pre-wrap">{{ selectedReview.body }}</p>

      <div v-if="selectedReview.tags?.length" class="mt-3 flex flex-wrap gap-1">
        <span v-for="tag in selectedReview.tags" :key="tag.id" class="badge-teal">
          #{{ tag.name }}
        </span>
      </div>

      <div class="mt-5 flex items-center gap-3 pt-4 border-t border-gray-100">
        <button
          @click="moderateFromModal(selectedReview.id, 'approve')"
          :disabled="processing[selectedReview.id]"
          class="btn-primary py-1.5 text-sm flex items-center gap-1.5 disabled:opacity-50">
          <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"/>
          </svg>
          Опубликовать
        </button>
        <button
          @click="moderateFromModal(selectedReview.id, 'reject')"
          :disabled="processing[selectedReview.id]"
          class="btn-danger py-1.5 text-sm flex items-center gap-1.5 disabled:opacity-50">
          <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/>
          </svg>
          Отклонить
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, reactive } from 'vue'
import { admin as adminApi } from '@/api'
import { useNotificationStore } from '@/stores/notification'
import AvatarImg from '@/components/AvatarImg.vue'
import StarRating from '@/components/StarRating.vue'

const notify = useNotificationStore()

const reviews = ref([])
const total = ref(0)
const page = ref(1)
const limit = 20
const loading = ref(true)
const processing = reactive({})
const selectedReview = ref(null)

const totalPages = computed(() => Math.ceil(total.value / limit))

function isBodyLong(body) {
  return body && (body.length > 500 || (body.match(/\n/g) || []).length >= 6)
}

async function loadPage(p = 1) {
  page.value = p
  loading.value = true
  try {
    const res = await adminApi.listPendingReviews({ page: p, limit })
    reviews.value = res.data.reviews ?? []
    total.value = res.data.total ?? 0
  } catch {
    notify.error('Не удалось загрузить рецензии')
  } finally {
    loading.value = false
  }
}

async function moderate(id, action) {
  processing[id] = true
  try {
    await adminApi.moderateReview(id, action)
    reviews.value = reviews.value.filter((r) => r.id !== id)
    total.value = Math.max(0, total.value - 1)
    notify.success(action === 'approve' ? 'Рецензия опубликована' : 'Рецензия отклонена')
  } catch {
    notify.error('Не удалось выполнить действие')
  } finally {
    delete processing[id]
  }
}

async function moderateFromModal(id, action) {
  await moderate(id, action)
  selectedReview.value = null
}

function formatDate(dateStr) {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleDateString('ru-RU', {
    day: 'numeric', month: 'long', year: 'numeric',
  })
}

onMounted(() => loadPage())
</script>
