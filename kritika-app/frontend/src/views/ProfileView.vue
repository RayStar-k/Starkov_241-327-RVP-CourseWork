<template>
  <div class="page-container">
    <div v-if="loading" class="animate-pulse space-y-4">
      <div class="h-20 bg-gray-200 rounded-xl w-1/3" />
      <div class="h-10 bg-gray-200 rounded w-1/4" />
    </div>

    <template v-else-if="profile">
      <div class="card p-6 mb-6">
        <div class="flex flex-col sm:flex-row items-start gap-5">
          <div class="relative">
            <AvatarImg :src="profile.user.avatar_url" :name="profile.user.nickname" size="xl" />
            <label v-if="isOwnProfile" class="absolute -bottom-1 -right-1 btn-secondary p-1 rounded-full cursor-pointer shadow">
              <input type="file" accept="image/jpeg,image/png,image/webp" class="hidden" @change="uploadAvatar" />
              <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2"
                  d="M3 9a2 2 0 012-2h.93a2 2 0 001.664-.89l.812-1.22A2 2 0 0110.07 4h3.86a2 2 0 011.664.89l.812 1.22A2 2 0 0018.07 7H19a2 2 0 012 2v9a2 2 0 01-2 2H5a2 2 0 01-2-2V9z"/>
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 13a3 3 0 11-6 0 3 3 0 016 0z"/>
              </svg>
            </label>
          </div>

          <div class="flex-1 min-w-0">
            <div class="flex items-start justify-between gap-3 flex-wrap">
              <div>
                <div class="flex items-center gap-2 flex-wrap">
                  <h1 class="text-xl font-bold text-gray-900">{{ profile.user.nickname }}</h1>
                  <span v-if="profile.user.is_blocked"
                    class="badge bg-red-100 text-red-700 text-xs">Заблокирован</span>
                  <span v-if="profile.user.role === 'admin'"
                    class="badge bg-purple-100 text-purple-700 text-xs">Администратор</span>
                </div>
                <p class="text-sm text-gray-400">@{{ profile.user.username }}</p>
              </div>
              <div class="flex gap-2 flex-wrap">
                <template v-if="isOwnProfile">
                  <button @click="showEditProfile = true" class="btn-secondary text-sm">Редактировать</button>
                  <button @click="exportCSV" class="btn-secondary text-sm">Экспорт CSV</button>
                </template>
                <template v-else-if="auth.isLoggedIn">
                  <button v-if="profile.is_following" @click="unfollow" class="btn-secondary text-sm">Отписаться</button>
                  <button v-else @click="follow" class="btn-primary text-sm">Подписаться</button>
                </template>
                <template v-if="auth.isAdmin && !isOwnProfile">
                  <button @click="showAdminEdit = true" class="btn-secondary text-sm">Изменить</button>
                  <button v-if="!profile.user.is_blocked" @click="blockUser" class="btn-danger text-sm">
                    Заблокировать
                  </button>
                  <button v-else @click="unblockUser" class="btn-secondary text-sm">
                    Разблокировать
                  </button>
                </template>
              </div>
            </div>

            <p v-if="profile.user.bio" class="mt-2 text-sm text-gray-600 max-w-prose">{{ profile.user.bio }}</p>

            <div class="mt-4 flex gap-6 text-sm">
              <button @click="activeTab = 'reviews'" class="text-center hover:text-primary-700 transition-colors">
                <div class="text-xl font-bold text-gray-900">{{ profile.reviews_count }}</div>
                <div class="text-gray-500">рецензий</div>
              </button>
              <button @click="activeTab = 'followers'" class="text-center hover:text-primary-700 transition-colors">
                <div class="text-xl font-bold text-gray-900">{{ profile.followers }}</div>
                <div class="text-gray-500">подписчиков</div>
              </button>
              <button @click="activeTab = 'following'" class="text-center hover:text-primary-700 transition-colors">
                <div class="text-xl font-bold text-gray-900">{{ profile.following }}</div>
                <div class="text-gray-500">подписок</div>
              </button>
              <div class="text-center">
                <div class="text-xl font-bold text-primary-700">{{ profile.avg_rating || '—' }}</div>
                <div class="text-gray-500">ср. оценка</div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="flex border-b border-gray-200 mb-5 gap-1">
        <button v-for="tab in tabs" :key="tab.key"
          @click="activeTab = tab.key"
          class="px-4 py-2 text-sm font-medium border-b-2 transition-colors"
          :class="activeTab === tab.key
            ? 'border-primary-600 text-primary-600'
            : 'border-transparent text-gray-500 hover:text-gray-700'">
          {{ tab.label }}
        </button>
      </div>

      <div v-if="activeTab === 'reviews'">
        <div v-if="reviewsLoading" class="space-y-3">
          <div v-for="n in 3" :key="n" class="card h-24 animate-pulse bg-gray-100" />
        </div>
        <div v-else-if="userReviews.length === 0" class="text-center py-12 text-gray-400">
          <p>Рецензий пока нет</p>
        </div>
        <div v-else class="space-y-3">
          <ReviewCard v-for="r in userReviews" :key="r.id" :review="r" @delete="deleteReview" />
        </div>
        <div v-if="reviewTotal > userReviews.length" class="mt-4 text-center">
          <button @click="loadMoreReviews" class="btn-secondary" :disabled="reviewsLoading">Загрузить ещё</button>
        </div>
      </div>

      <div v-if="activeTab === 'stats'" class="card p-6">
        <h3 class="font-semibold text-gray-900 mb-4">Статистика</h3>
        <div class="grid grid-cols-2 sm:grid-cols-3 gap-4">
          <div class="text-center p-4 bg-gray-50 rounded-xl">
            <div class="text-2xl font-bold text-primary-700">{{ profile.reviews_count }}</div>
            <div class="text-sm text-gray-500 mt-1">Всего рецензий</div>
          </div>
          <div class="text-center p-4 bg-gray-50 rounded-xl">
            <div class="text-2xl font-bold text-primary-700">{{ profile.avg_rating || '—' }}</div>
            <div class="text-sm text-gray-500 mt-1">Средняя оценка</div>
          </div>
          <div class="text-center p-4 bg-gray-50 rounded-xl">
            <div class="text-2xl font-bold text-primary-700">{{ profile.followers }}</div>
            <div class="text-sm text-gray-500 mt-1">Подписчиков</div>
          </div>
        </div>
      </div>

      <div v-if="activeTab === 'followers'">
        <div v-if="followersLoading" class="animate-pulse space-y-2">
          <div v-for="n in 4" :key="n" class="h-12 bg-gray-100 rounded-xl" />
        </div>
        <div v-else-if="followers.length === 0" class="text-center py-12 text-gray-400">
          <p>Подписчиков пока нет</p>
        </div>
        <div v-else class="space-y-2">
          <RouterLink v-for="u in followers" :key="u.id" :to="`/profile/${u.username}`"
            class="card p-3 flex items-center gap-3 hover:shadow-md transition-shadow">
            <AvatarImg :src="u.avatar_url" :name="u.nickname" size="sm" />
            <div>
              <p class="font-medium text-sm text-gray-900">{{ u.nickname }}</p>
              <p class="text-xs text-gray-400">@{{ u.username }}</p>
            </div>
          </RouterLink>
        </div>
      </div>

      <div v-if="activeTab === 'following'">
        <div v-if="followingLoading" class="animate-pulse space-y-2">
          <div v-for="n in 4" :key="n" class="h-12 bg-gray-100 rounded-xl" />
        </div>
        <div v-else-if="following.length === 0" class="text-center py-12 text-gray-400">
          <p>Подписок пока нет</p>
        </div>
        <div v-else class="space-y-2">
          <RouterLink v-for="u in following" :key="u.id" :to="`/profile/${u.username}`"
            class="card p-3 flex items-center gap-3 hover:shadow-md transition-shadow">
            <AvatarImg :src="u.avatar_url" :name="u.nickname" size="sm" />
            <div>
              <p class="font-medium text-sm text-gray-900">{{ u.nickname }}</p>
              <p class="text-xs text-gray-400">@{{ u.username }}</p>
            </div>
          </RouterLink>
        </div>
      </div>
    </template>

    <div v-if="showEditProfile" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
      <div class="card p-6 w-full max-w-md space-y-4">
        <h3 class="font-semibold text-lg">Редактировать профиль</h3>
        <div>
          <label class="label">Отображаемое имя</label>
          <input v-model="editForm.nickname" class="input" />
        </div>
        <div>
          <label class="label">О себе</label>
          <textarea v-model="editForm.bio" class="input h-24 resize-none" placeholder="Расскажите о себе..." />
        </div>
        <div class="flex gap-2 justify-end">
          <button @click="showEditProfile = false" class="btn-secondary">Отмена</button>
          <button @click="saveProfile" class="btn-primary">Сохранить</button>
        </div>
      </div>
    </div>

    <div v-if="showAdminEdit" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
      <div class="card p-6 w-full max-w-md space-y-4">
        <h3 class="font-semibold text-lg">Редактировать пользователя</h3>
        <div>
          <label class="label">Отображаемое имя</label>
          <input v-model="adminEditForm.nickname" class="input" />
        </div>
        <div>
          <label class="label">Роль</label>
          <select v-model="adminEditForm.role" class="input">
            <option value="user">Пользователь</option>
            <option value="admin">Администратор</option>
          </select>
        </div>
        <div class="flex gap-2 justify-end">
          <button @click="showAdminEdit = false" class="btn-secondary">Отмена</button>
          <button @click="saveAdminEdit" class="btn-primary">Сохранить</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, reactive, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { users as usersApi, admin as adminApi } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useNotificationStore } from '@/stores/notification'
import AvatarImg from '@/components/AvatarImg.vue'
import ReviewCard from '@/components/ReviewCard.vue'

const route = useRoute()
const auth = useAuthStore()
const notify = useNotificationStore()

const profile = ref(null)
const loading = ref(true)
const activeTab = ref('reviews')
const showEditProfile = ref(false)
const showAdminEdit = ref(false)
const editForm = reactive({ nickname: '', bio: '' })
const adminEditForm = reactive({ nickname: '', role: 'user' })

const userReviews = ref([])
const reviewTotal = ref(0)
const reviewPage = ref(1)
const reviewsLoading = ref(false)

const followers = ref([])
const following = ref([])
const followersLoading = ref(false)
const followingLoading = ref(false)

const tabs = [
  { key: 'reviews', label: 'Рецензии' },
  { key: 'stats', label: 'Статистика' },
  { key: 'followers', label: 'Подписчики' },
  { key: 'following', label: 'Подписки' },
]

const isOwnProfile = computed(() =>
  auth.isLoggedIn && auth.user.username === route.params.username
)

async function load() {
  loading.value = true
  const res = await usersApi.get(route.params.username)
  profile.value = res.data
  editForm.nickname = res.data.user.nickname
  editForm.bio = res.data.user.bio || ''
  adminEditForm.nickname = res.data.user.nickname
  adminEditForm.role = res.data.user.role
  loading.value = false
  loadReviews()
}

async function loadReviews(reset = true) {
  if (reset) { reviewPage.value = 1; userReviews.value = [] }
  reviewsLoading.value = true
  const res = await usersApi.getUserReviews(route.params.username, { page: reviewPage.value })
  userReviews.value = reset ? res.data.reviews : [...userReviews.value, ...res.data.reviews]
  reviewTotal.value = res.data.total
  reviewsLoading.value = false
}

async function loadMoreReviews() {
  reviewPage.value++
  await loadReviews(false)
}

async function deleteReview(id) {
  if (!confirm('Удалить рецензию?')) return
  const { reviews: reviewsApi2 } = await import('@/api')
  await reviewsApi2.delete(id)
  notify.success('Удалено')
  userReviews.value = userReviews.value.filter((r) => r.id !== id)
  reviewTotal.value = Math.max(0, reviewTotal.value - 1)
}

async function follow() {
  await usersApi.follow(profile.value.user.id)
  profile.value.is_following = true
  profile.value.followers++
  notify.success('Подписка оформлена')
}

async function unfollow() {
  await usersApi.unfollow(profile.value.user.id)
  profile.value.is_following = false
  profile.value.followers = Math.max(0, profile.value.followers - 1)
  notify.success('Вы отписались')
}

async function exportCSV() {
  const res = await usersApi.exportReviews()
  const url = URL.createObjectURL(new Blob([res.data], { type: 'text/csv' }))
  const a = document.createElement('a')
  a.href = url
  a.download = 'reviews.csv'
  a.click()
  URL.revokeObjectURL(url)
}

async function uploadAvatar(e) {
  const file = e.target.files[0]
  if (!file) return
  const fd = new FormData()
  fd.append('avatar', file)
  const res = await usersApi.uploadAvatar(fd)
  auth.user.avatar_url = res.data.avatar_url
  profile.value.user.avatar_url = res.data.avatar_url
  notify.success('Аватар обновлён')
}

async function saveProfile() {
  await usersApi.updateMe(editForm)
  profile.value.user.nickname = editForm.nickname
  profile.value.user.bio = editForm.bio
  if (auth.isLoggedIn) {
    auth.user.nickname = editForm.nickname
  }
  showEditProfile.value = false
  notify.success('Профиль обновлён')
}

async function saveAdminEdit() {
  const res = await adminApi.updateUser(profile.value.user.id, adminEditForm)
  profile.value.user.nickname = res.data.user.nickname
  profile.value.user.role = res.data.user.role
  showAdminEdit.value = false
  notify.success('Профиль обновлён')
}

async function blockUser() {
  if (!confirm(`Заблокировать @${profile.value.user.username}?`)) return
  await adminApi.blockUser(profile.value.user.id)
  profile.value.user.is_blocked = true
  notify.success('Пользователь заблокирован')
}

async function unblockUser() {
  await adminApi.unblockUser(profile.value.user.id)
  profile.value.user.is_blocked = false
  notify.success('Пользователь разблокирован')
}

watch(() => route.params.username, (newUsername) => {
  if (newUsername) {
    followers.value = []
    following.value = []
    activeTab.value = 'reviews'
    load()
  }
})

watch(activeTab, async (tab) => {
  if (tab === 'followers' && followers.value.length === 0) {
    followersLoading.value = true
    const res = await usersApi.followers(profile.value.user.id)
    followers.value = res.data.users || []
    followersLoading.value = false
  }
  if (tab === 'following' && following.value.length === 0) {
    followingLoading.value = true
    const res = await usersApi.following(profile.value.user.id)
    following.value = res.data.users || []
    followingLoading.value = false
  }
})

onMounted(load)
</script>
