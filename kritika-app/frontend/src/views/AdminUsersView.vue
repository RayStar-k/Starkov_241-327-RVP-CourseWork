<template>
  <div class="page-container">
    <h1 class="text-2xl font-bold text-gray-900 mb-6">Управление пользователями</h1>

    <div class="mb-5">
      <input
        v-model="search"
        @input="debouncedLoad"
        type="search"
        class="input max-w-sm"
        placeholder="Поиск по имени, никнейму, email..."
      />
    </div>

    <div v-if="loading && users.length === 0" class="space-y-2">
      <div v-for="n in 8" :key="n" class="card h-14 animate-pulse bg-gray-100" />
    </div>

    <div v-else-if="users.length === 0" class="text-center py-16 text-gray-400">
      <p>Пользователи не найдены</p>
    </div>

    <div v-else class="card overflow-hidden">
      <table class="w-full text-sm">
        <thead class="bg-gray-50 border-b border-gray-200">
          <tr>
            <th class="px-4 py-3 text-left font-medium text-gray-600">Пользователь</th>
            <th class="px-4 py-3 text-left font-medium text-gray-600 hidden sm:table-cell">Email</th>
            <th class="px-4 py-3 text-left font-medium text-gray-600">Роль</th>
            <th class="px-4 py-3 text-left font-medium text-gray-600">Статус</th>
            <th class="px-4 py-3 text-right font-medium text-gray-600">Действия</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-100">
          <tr v-for="u in users" :key="u.id" class="hover:bg-gray-50 transition-colors">
            <td class="px-4 py-3">
              <RouterLink :to="`/profile/${u.username}`" class="flex items-center gap-2 hover:text-primary-700">
                <AvatarImg :src="u.avatar_url" :name="u.nickname" size="sm" />
                <div class="min-w-0">
                  <p class="font-medium text-gray-900 truncate">{{ u.nickname }}</p>
                  <p class="text-xs text-gray-400">@{{ u.username }}</p>
                </div>
              </RouterLink>
            </td>
            <td class="px-4 py-3 text-gray-500 hidden sm:table-cell">{{ u.email }}</td>
            <td class="px-4 py-3">
              <span class="badge text-xs"
                :class="u.role === 'admin' ? 'bg-purple-100 text-purple-700' : 'bg-gray-100 text-gray-600'">
                {{ u.role === 'admin' ? 'Администратор' : 'Пользователь' }}
              </span>
            </td>
            <td class="px-4 py-3">
              <span v-if="u.is_blocked" class="badge bg-red-100 text-red-700 text-xs">Заблокирован</span>
              <span v-else class="badge bg-green-100 text-green-700 text-xs">Активен</span>
            </td>
            <td class="px-4 py-3">
              <div class="flex gap-1 justify-end flex-wrap">
                <button @click="openEdit(u)" class="btn-secondary py-1 text-xs">Изменить</button>
                <button v-if="!u.is_blocked" @click="blockUser(u)" class="btn-danger py-1 text-xs">
                  Блок
                </button>
                <button v-else @click="unblockUser(u)" class="btn-secondary py-1 text-xs">
                  Разблок
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="totalPages > 1" class="flex justify-center items-center gap-2 mt-6">
      <button @click="changePage(page - 1)" :disabled="page <= 1" class="btn-secondary py-1.5 px-3">‹</button>
      <span class="text-sm text-gray-600">{{ page }} / {{ totalPages }}</span>
      <button @click="changePage(page + 1)" :disabled="page >= totalPages" class="btn-secondary py-1.5 px-3">›</button>
    </div>

    <div v-if="editTarget" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
      <div class="card p-6 w-full max-w-md space-y-4">
        <h3 class="font-semibold text-lg">Редактировать @{{ editTarget.username }}</h3>
        <div>
          <label class="label">Отображаемое имя</label>
          <input v-model="editForm.nickname" class="input" />
        </div>
        <div>
          <label class="label">Роль</label>
          <select v-model="editForm.role" class="input">
            <option value="user">Пользователь</option>
            <option value="admin">Администратор</option>
          </select>
        </div>
        <div class="flex gap-2 justify-end">
          <button @click="editTarget = null" class="btn-secondary">Отмена</button>
          <button @click="saveEdit" class="btn-primary">Сохранить</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, reactive, onMounted } from 'vue'
import { admin as adminApi } from '@/api'
import { useNotificationStore } from '@/stores/notification'
import AvatarImg from '@/components/AvatarImg.vue'

const notify = useNotificationStore()
const users = ref([])
const total = ref(0)
const page = ref(1)
const limit = 20
const loading = ref(false)
const search = ref('')
const editTarget = ref(null)
const editForm = reactive({ nickname: '', role: 'user' })

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / limit)))

let debounceTimer = null
function debouncedLoad() {
  clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => loadUsers(true), 400)
}

async function loadUsers(reset = true) {
  if (reset) page.value = 1
  loading.value = true
  try {
    const res = await adminApi.listUsers({ page: page.value, limit, search: search.value || undefined })
    users.value = res.data.users || []
    total.value = res.data.total || 0
  } finally {
    loading.value = false
  }
}

function changePage(p) {
  page.value = p
  loadUsers(false)
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

function openEdit(u) {
  editTarget.value = u
  editForm.nickname = u.nickname
  editForm.role = u.role
}

async function saveEdit() {
  const res = await adminApi.updateUser(editTarget.value.id, editForm)
  const updated = res.data.user
  const idx = users.value.findIndex((u) => u.id === updated.id)
  if (idx !== -1) users.value[idx] = { ...users.value[idx], ...updated }
  editTarget.value = null
  notify.success('Профиль обновлён')
}

async function blockUser(u) {
  if (!confirm(`Заблокировать @${u.username}?`)) return
  await adminApi.blockUser(u.id)
  const idx = users.value.findIndex((x) => x.id === u.id)
  if (idx !== -1) users.value[idx] = { ...users.value[idx], is_blocked: true }
  notify.success('Пользователь заблокирован')
}

async function unblockUser(u) {
  await adminApi.unblockUser(u.id)
  const idx = users.value.findIndex((x) => x.id === u.id)
  if (idx !== -1) users.value[idx] = { ...users.value[idx], is_blocked: false }
  notify.success('Пользователь разблокирован')
}

onMounted(() => loadUsers())
</script>
