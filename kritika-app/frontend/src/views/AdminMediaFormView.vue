<template>
  <div class="page-container max-w-2xl">
    <div class="flex items-center gap-3 mb-6">
      <RouterLink to="/catalog" class="text-gray-400 hover:text-gray-600 transition-colors">
        ← Каталог
      </RouterLink>
      <span class="text-gray-300">/</span>
      <h1 class="text-2xl font-bold text-gray-900">
        {{ isEdit ? 'Редактировать произведение' : 'Добавить произведение' }}
      </h1>
    </div>

    <form @submit.prevent="handleSubmit" class="card p-6 space-y-5">
      <div class="grid grid-cols-2 gap-3">
        <div>
          <label class="label">Тип <span class="text-red-500">*</span></label>
          <select v-model="form.type" class="input" required>
            <option value="book">Книга</option>
            <option value="movie">Фильм</option>
          </select>
        </div>
        <div>
          <label class="label">Год выхода <span class="text-red-500">*</span></label>
          <input v-model.number="form.year" type="number" class="input" min="1800" max="2100" required />
        </div>
      </div>

      <div>
        <label class="label">Название <span class="text-red-500">*</span></label>
        <input v-model="form.title" class="input" placeholder="Мастер и Маргарита" required maxlength="500" />
      </div>

      <div>
        <label class="label">Оригинальное название</label>
        <input v-model="form.original_title" class="input" placeholder="The Master and Margarita" maxlength="500" />
      </div>

      <div>
        <label class="label">Жанр</label>
        <div class="flex gap-2">
          <select v-model="form.genre_id" class="input flex-1">
            <option value="">— Не указан —</option>
            <option v-for="g in genres" :key="g.id" :value="g.id">{{ g.name }}</option>
          </select>
          <button type="button" @click="showNewGenre = !showNewGenre" class="btn-secondary px-3" title="Добавить жанр">+</button>
        </div>
        <div v-if="showNewGenre" class="mt-2 flex gap-2">
          <input v-model="newGenreName" class="input flex-1 text-sm" placeholder="Название нового жанра" @keydown.enter.prevent="createGenre" />
          <button type="button" @click="createGenre" class="btn-primary text-sm px-3">Создать</button>
        </div>
      </div>

      <div>
        <label class="label">{{ form.type === 'book' ? 'Автор' : 'Режиссёр' }}</label>
        <div class="flex gap-2">
          <div class="relative flex-1">
            <input
              v-model="authorSearch"
              class="input"
              :placeholder="form.type === 'book' ? 'Михаил Булгаков' : 'Андрей Тарковский'"
              @input="searchAuthors"
              @focus="showAuthorDropdown = true"
            />
            <div v-if="showAuthorDropdown && authorSuggestions.length"
              class="absolute z-10 w-full mt-1 card shadow-lg max-h-40 overflow-y-auto">
              <button
                v-for="a in authorSuggestions"
                :key="a.id"
                type="button"
                @click="selectAuthor(a)"
                class="w-full px-3 py-2 text-left text-sm hover:bg-gray-50 transition-colors">
                {{ a.name }}
              </button>
            </div>
          </div>
          <button type="button" @click="createAuthorFromSearch" class="btn-secondary px-3" title="Создать нового автора">+</button>
        </div>
        <p v-if="selectedAuthor" class="text-xs text-primary-600 mt-1">
          Выбран: {{ selectedAuthor.name }}
        </p>
      </div>

      <div>
        <label class="label">Описание / Аннотация</label>
        <textarea v-model="form.description" class="input h-32 resize-none"
          placeholder="Краткое описание сюжета или аннотация..." />
      </div>

      <div>
        <label class="label">Обложка</label>
        <div class="flex items-center gap-4">
          <div v-if="currentCoverUrl" class="w-16 aspect-[2/3] rounded-lg overflow-hidden bg-gray-100 flex-shrink-0">
            <img :src="currentCoverUrl" alt="обложка" class="w-full h-full object-cover" />
          </div>
          <label class="btn-secondary cursor-pointer">
            <input type="file" accept="image/jpeg,image/png,image/webp" class="hidden" @change="uploadCover" />
            {{ currentCoverUrl ? 'Заменить обложку' : 'Загрузить обложку' }}
          </label>
        </div>
      </div>

      <p v-if="errorMsg" class="text-sm text-red-600">{{ errorMsg }}</p>

      <div class="flex gap-3 pt-2">
        <button type="submit" class="btn-primary flex-1" :disabled="loading">
          {{ loading ? 'Сохранение...' : isEdit ? 'Сохранить изменения' : 'Добавить произведение' }}
        </button>
        <RouterLink to="/catalog" class="btn-secondary">Отмена</RouterLink>
      </div>
    </form>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { media as mediaApi, genres as genresApi, authors as authorsApi } from '@/api'
import { useNotificationStore } from '@/stores/notification'

const route = useRoute()
const router = useRouter()
const notify = useNotificationStore()

const isEdit = computed(() => !!route.params.id)

const form = reactive({
  type: 'book',
  title: '',
  original_title: '',
  year: new Date().getFullYear(),
  genre_id: '',
  author_id: '',
  description: '',
})

const genres = ref([])
const loading = ref(false)
const errorMsg = ref('')
const currentCoverUrl = ref(null)
const currentMediaId = ref(null)

const showNewGenre = ref(false)
const newGenreName = ref('')

const authorSearch = ref('')
const authorSuggestions = ref([])
const selectedAuthor = ref(null)
const showAuthorDropdown = ref(false)

let authorSearchTimer = null

function searchAuthors() {
  clearTimeout(authorSearchTimer)
  if (!authorSearch.value.trim()) {
    authorSuggestions.value = []
    return
  }
  authorSearchTimer = setTimeout(async () => {
    const res = await authorsApi.list({ search: authorSearch.value })
    authorSuggestions.value = res.data.authors || []
  }, 300)
}

function selectAuthor(a) {
  selectedAuthor.value = a
  form.author_id = a.id
  authorSearch.value = a.name
  showAuthorDropdown.value = false
  authorSuggestions.value = []
}

async function createAuthorFromSearch() {
  const name = authorSearch.value.trim()
  if (!name) return
  const res = await authorsApi.create({ name })
  selectAuthor(res.data.author)
  notify.success(`Автор "${name}" создан`)
}

async function createGenre() {
  if (!newGenreName.value.trim()) return
  const res = await genresApi.create({ name: newGenreName.value.trim() })
  genres.value.push(res.data.genre)
  form.genre_id = res.data.genre.id
  newGenreName.value = ''
  showNewGenre.value = false
  notify.success('Жанр создан')
}

async function handleSubmit() {
  loading.value = true
  errorMsg.value = ''

  const payload = {
    type: form.type,
    title: form.title,
    original_title: form.original_title || null,
    year: form.year,
    genre_id: form.genre_id || null,
    author_id: form.author_id || null,
    description: form.description || null,
  }

  try {
    if (isEdit.value) {
      await mediaApi.update(route.params.id, payload)
      notify.success('Произведение обновлено')
      router.push(`/media/${route.params.id}`)
    } else {
      const res = await mediaApi.create(payload)
      const newId = res.data.item.id
      notify.success('Произведение добавлено!')

      // Upload cover if selected
      if (pendingCover.value) {
        const fd = new FormData()
        fd.append('cover', pendingCover.value)
        await mediaApi.uploadCover(newId, fd)
      }

      router.push(`/media/${newId}`)
    }
  } catch (e) {
    errorMsg.value = e.response?.data?.error || 'Ошибка при сохранении'
  } finally {
    loading.value = false
  }
}

const pendingCover = ref(null)
async function uploadCover(e) {
  const file = e.target.files[0]
  if (!file) return
  if (isEdit.value) {
    const fd = new FormData()
    fd.append('cover', file)
    const res = await mediaApi.uploadCover(route.params.id, fd)
    currentCoverUrl.value = res.data.cover_url
    notify.success('Обложка обновлена')
  } else {
    pendingCover.value = file
    currentCoverUrl.value = URL.createObjectURL(file)
  }
}

onMounted(async () => {
  const genresRes = await genresApi.list()
  genres.value = genresRes.data.genres || []

  if (isEdit.value) {
    const res = await mediaApi.get(route.params.id)
    const item = res.data.item
    form.type = item.type
    form.title = item.title
    form.original_title = item.original_title || ''
    form.year = item.year
    form.genre_id = item.genre_id || ''
    form.author_id = item.author_id || ''
    form.description = item.description || ''
    currentCoverUrl.value = item.cover_url
    if (item.author) {
      selectedAuthor.value = item.author
      authorSearch.value = item.author.name
    }
  }
})

// Close dropdown on outside click
function onClickOutside(e) {
  if (!e.target.closest('[data-author-input]')) {
    showAuthorDropdown.value = false
  }
}
onMounted(() => document.addEventListener('click', onClickOutside))
import { onUnmounted } from 'vue'
onUnmounted(() => document.removeEventListener('click', onClickOutside))
</script>
