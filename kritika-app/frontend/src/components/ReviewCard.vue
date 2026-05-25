<template>
  <div class="card p-4">
    <div class="flex items-start gap-3">
      <RouterLink v-if="review.media_item" :to="`/media/${review.media_item.id}`"
        class="flex-shrink-0 w-[7rem] h-[10rem] rounded overflow-hidden bg-gray-100 self-start">
        <img v-if="review.media_item.cover_url" :src="review.media_item.cover_url"
          :alt="review.media_item.title" class="w-full h-full object-cover" />
        <div v-else class="w-full h-full flex items-center justify-center text-xl opacity-20">
          {{ review.media_item.type === 'book' ? '📖' : '🎬' }}
        </div>
      </RouterLink>

      <RouterLink v-else-if="review.user" :to="`/profile/${review.user.username}`" class="flex-shrink-0">
        <AvatarImg :src="review.user.avatar_url" :name="review.user.nickname" size="sm" />
      </RouterLink>

      <div class="flex-1 min-w-0">
        <div class="flex items-start justify-between gap-2 flex-wrap">
          <div class="flex items-center gap-2 flex-wrap min-w-0">
            <RouterLink v-if="review.user" :to="`/profile/${review.user.username}`"
              class="flex items-center gap-1.5 min-w-0">
              <AvatarImg v-if="review.media_item" :src="review.user.avatar_url" :name="review.user.nickname" size="sm" />
              <span class="font-medium text-sm text-gray-900 hover:text-primary-700 truncate">
                {{ review.user.nickname }}
              </span>
            </RouterLink>
            <template v-if="review.media_item">
              <span class="text-gray-400 text-xs flex-shrink-0">на</span>
              <RouterLink :to="`/media/${review.media_item.id}`"
                class="text-sm font-medium text-primary-700 hover:underline truncate max-w-[140px]">
                {{ review.media_item.title }}
              </RouterLink>
            </template>
          </div>
          <time class="text-xs text-gray-400 flex-shrink-0">{{ formatDate(review.created_at) }}</time>
        </div>

        <div class="mt-1 flex items-center gap-2 flex-wrap">
          <StarRating :rating="review.rating" :show-value="true" />
          <span v-if="review.is_spoiler" class="badge bg-orange-100 text-orange-700 text-xs">Спойлер</span>
          <span v-if="isOwner && review.status === 'pending'"
            class="badge bg-yellow-100 text-yellow-700 text-xs">На модерации</span>
          <span v-if="isOwner && review.status === 'rejected'"
            class="badge bg-red-100 text-red-700 text-xs">Отклонена</span>
        </div>

        <div class="mt-2 text-sm text-gray-700 leading-relaxed">
          <template v-if="review.is_spoiler && !showSpoiler">
            <button @click="showSpoiler = true" class="text-orange-600 hover:text-orange-700 text-xs underline">
              Показать спойлер
            </button>
          </template>
          <template v-else>
            <p ref="bodyRef" class="whitespace-pre-wrap line-clamp-4">{{ review.body }}</p>
            <button v-if="isClamped" @click="showFullReview = true"
              class="mt-1 text-xs text-primary-600 hover:text-primary-700 underline">
              Читать далее
            </button>
          </template>
        </div>

        <div v-if="review.tags?.length" class="mt-2 flex flex-wrap gap-1">
          <span v-for="tag in review.tags" :key="tag.id" class="badge-teal">
            #{{ tag.name }}
          </span>
        </div>

        <div class="mt-3 flex items-center justify-between gap-2 flex-wrap">
          <button
            @click="toggleLike"
            :disabled="!auth.isLoggedIn || likeLoading"
            class="flex items-center gap-1.5 text-sm transition-colors"
            :class="localIsLiked
              ? 'text-red-500 hover:text-red-600'
              : 'text-gray-400 hover:text-gray-600 disabled:cursor-default disabled:hover:text-gray-400'"
          >
            <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" viewBox="0 0 24 24"
              :fill="localIsLiked ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round"
                d="M4.318 6.318a4.5 4.5 0 000 6.364L12 20.364l7.682-7.682a4.5 4.5 0 00-6.364-6.364L12 7.636l-1.318-1.318a4.5 4.5 0 00-6.364 0z" />
            </svg>
            <span>{{ localLikesCount }}</span>
          </button>

          <div v-if="canEdit && !hideActions" class="flex gap-2">
            <RouterLink :to="{ path: `/reviews/${review.id}/edit`, query: { mediaId: review.media_item_id } }" class="btn-secondary py-1 text-xs">
              Редактировать
            </RouterLink>
            <button @click="emit('delete', review.id)" class="btn-danger py-1 text-xs">
              Удалить
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>

  <Teleport to="body">
    <div v-if="showFullReview"
      class="fixed inset-0 bg-black/50 flex items-start justify-center z-50 p-4 overflow-y-auto"
      @click.self="showFullReview = false">
      <div class="card w-full max-w-2xl my-8 p-6">
        <div class="flex items-start justify-between gap-3 mb-4">
          <div class="flex items-center gap-2 flex-wrap min-w-0">
            <RouterLink v-if="review.user" :to="`/profile/${review.user.username}`"
              class="flex items-center gap-1.5 min-w-0" @click="showFullReview = false">
              <AvatarImg :src="review.user.avatar_url" :name="review.user.nickname" size="sm" />
              <span class="font-medium text-sm text-gray-900 hover:text-primary-700 truncate">
                {{ review.user.nickname }}
              </span>
            </RouterLink>
            <template v-if="review.media_item">
              <span class="text-gray-400 text-xs flex-shrink-0">на</span>
              <RouterLink :to="`/media/${review.media_item.id}`"
                class="text-sm font-medium text-primary-700 hover:underline truncate"
                @click="showFullReview = false">
                {{ review.media_item.title }}
              </RouterLink>
            </template>
          </div>
          <button @click="showFullReview = false" class="text-gray-400 hover:text-gray-600 flex-shrink-0 p-1 -mt-1 -mr-1">
            <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/>
            </svg>
          </button>
        </div>

        <div class="flex items-center gap-2 flex-wrap mb-4">
          <StarRating :rating="review.rating" :show-value="true" />
          <span v-if="review.is_spoiler" class="badge bg-orange-100 text-orange-700 text-xs">Спойлер</span>
          <time class="text-xs text-gray-400">{{ formatDate(review.created_at) }}</time>
        </div>

        <p class="text-sm text-gray-700 leading-relaxed whitespace-pre-wrap">{{ review.body }}</p>

        <div v-if="review.tags?.length" class="mt-3 flex flex-wrap gap-1">
          <span v-for="tag in review.tags" :key="tag.id" class="badge-teal">
            #{{ tag.name }}
          </span>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup>
import { ref, computed, nextTick, onMounted, watch } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { reviews as reviewsApi } from '@/api'
import AvatarImg from '@/components/AvatarImg.vue'
import StarRating from '@/components/StarRating.vue'

const props = defineProps({
  review: { type: Object, required: true },
  hideActions: { type: Boolean, default: false },
})
const emit = defineEmits(['delete'])

const auth = useAuthStore()
const showSpoiler = ref(false)
const showFullReview = ref(false)
const likeLoading = ref(false)
const localIsLiked = ref(props.review.is_liked ?? false)
const localLikesCount = ref(props.review.likes_count ?? 0)
const bodyRef = ref(null)
const isClamped = ref(false)

const isOwner = computed(() =>
  auth.isLoggedIn && auth.user.id === props.review.user_id
)

const canEdit = computed(() =>
  auth.isLoggedIn && (auth.user.id === props.review.user_id || auth.isAdmin)
)

function checkClamped() {
  nextTick(() => {
    if (bodyRef.value) {
      isClamped.value = bodyRef.value.scrollHeight > bodyRef.value.clientHeight
    }
  })
}

onMounted(checkClamped)
watch(showSpoiler, checkClamped)

async function toggleLike() {
  if (!auth.isLoggedIn || likeLoading.value) return
  likeLoading.value = true
  try {
    if (localIsLiked.value) {
      const res = await reviewsApi.unlike(props.review.id)
      localIsLiked.value = false
      localLikesCount.value = res.data.likes_count
    } else {
      const res = await reviewsApi.like(props.review.id)
      localIsLiked.value = true
      localLikesCount.value = res.data.likes_count
    }
  } catch {
  } finally {
    likeLoading.value = false
  }
}

function formatDate(dateStr) {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleDateString('ru-RU', {
    day: 'numeric', month: 'long', year: 'numeric',
  })
}
</script>
