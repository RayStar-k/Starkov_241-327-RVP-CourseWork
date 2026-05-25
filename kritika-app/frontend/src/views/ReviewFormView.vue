<template>
  <div class="page-container max-w-2xl">
    <h1 class="text-2xl font-bold text-gray-900 mb-6">
      {{ isEdit ? 'Редактировать рецензию' : 'Написать рецензию' }}
    </h1>

    <div v-if="mediaItem" class="card p-4 flex gap-4 mb-6">
      <div class="w-14 aspect-[2/3] flex-shrink-0 rounded-lg overflow-hidden bg-gray-100">
        <img v-if="mediaItem.cover_url" :src="mediaItem.cover_url" :alt="mediaItem.title" class="w-full h-full object-cover" />
        <div v-else class="w-full h-full flex items-center justify-center text-xl opacity-20">
          {{ mediaItem.type === 'book' ? '📖' : '🎬' }}
        </div>
      </div>
      <div>
        <p class="font-semibold text-gray-900">{{ mediaItem.title }}</p>
        <p class="text-sm text-gray-500">{{ mediaItem.author?.name }} · {{ mediaItem.year }}</p>
        <StarRating :rating="mediaItem.avg_rating" :show-value="true" class="mt-1" />
      </div>
    </div>

    <form @submit.prevent="handleSubmit" class="card p-6 space-y-5">
      <div>
        <label class="label">Ваша оценка <span class="text-red-500">*</span></label>
        <StarRating
          v-model="form.rating"
          :interactive="true"
          class="mt-1"
        />
      </div>

      <div>
        <label class="label">Текст рецензии <span class="text-red-500">*</span></label>
        <textarea
          v-model="form.body"
          class="input resize-none h-40"
          placeholder="Поделитесь своим мнением о произведении..."
          required
          minlength="1"
        />
        <p class="text-xs text-gray-400 mt-1">{{ form.body.length }} символов</p>
      </div>

      <div>
        <label class="label">Теги</label>
        <input
          v-model="tagsInput"
          type="text"
          class="input"
          placeholder="#классика #интересно #психология"
        />
        <div v-if="parsedTags.length" class="flex flex-wrap gap-1.5 mt-2">
          <span v-for="tag in parsedTags" :key="tag" class="badge-teal">
            #{{ tag }}
          </span>
        </div>
        <p class="text-xs text-gray-400 mt-1">Введите теги через пробел, начиная с #. Максимум 10 тегов.</p>
      </div>

      <label class="flex items-center gap-3 cursor-pointer">
        <input type="checkbox" v-model="form.is_spoiler" class="w-4 h-4 rounded accent-primary-600" />
        <span class="text-sm text-gray-700">Содержит спойлеры</span>
      </label>

      <p v-if="errorMsg" class="text-sm text-red-600">{{ errorMsg }}</p>

      <div class="flex gap-3 pt-2">
        <button type="submit" class="btn-primary flex-1" :disabled="loading || !form.rating">
          {{ loading ? 'Сохранение...' : isEdit ? 'Сохранить изменения' : 'Опубликовать' }}
        </button>
        <RouterLink :to="mediaItem ? `/media/${mediaItem.id}` : '/catalog'" class="btn-secondary">
          Отмена
        </RouterLink>
      </div>
    </form>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { media as mediaApi, reviews as reviewsApi } from '@/api'

import { useNotificationStore } from '@/stores/notification'
import StarRating from '@/components/StarRating.vue'

const route = useRoute()
const router = useRouter()
const notify = useNotificationStore()

const mediaItem = ref(null)
const loading = ref(false)
const errorMsg = ref('')
const tagsInput = ref('')

const form = reactive({
  rating: 0,
  body: '',
  is_spoiler: false,
})

const isEdit = computed(() => !!route.params.id)
const mediaId = computed(() => route.query.mediaId)

const parsedTags = computed(() => {
  const matches = [...tagsInput.value.matchAll(/#([^\s#]+)/g)]
  const unique = [...new Set(
    matches.map(m => m[1].toLowerCase().trim()).filter(t => t.length > 0 && t.length <= 50)
  )]
  return unique.slice(0, 10)
})

async function handleSubmit() {
  if (!form.rating) {
    errorMsg.value = 'Укажите оценку'
    return
  }
  loading.value = true
  errorMsg.value = ''
  try {
    const payload = { ...form, tags: parsedTags.value }
    if (isEdit.value) {
      await reviewsApi.update(route.params.id, payload)
      notify.success('Рецензия обновлена')
    } else {
      await mediaApi.createReview(mediaId.value, payload)
      notify.success('Рецензия опубликована!')
    }
    router.push(mediaItem.value ? `/media/${mediaItem.value.id}` : '/catalog')
  } catch (e) {
    errorMsg.value = e.response?.data?.error || 'Ошибка при сохранении'
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  if (isEdit.value) {
    const reviewRes = await reviewsApi.get(route.params.id)
    const r = reviewRes.data.review
    form.rating = r.rating
    form.body = r.body
    form.is_spoiler = r.is_spoiler
    tagsInput.value = r.tags?.map(t => '#' + t.name).join(' ') || ''
    if (r.media_item) {
      mediaItem.value = r.media_item
    } else if (r.media_item_id) {
      const res = await mediaApi.get(r.media_item_id)
      mediaItem.value = res.data.item
    }
  } else if (mediaId.value) {
    const res = await mediaApi.get(mediaId.value)
    mediaItem.value = res.data.item
  }
})
</script>
