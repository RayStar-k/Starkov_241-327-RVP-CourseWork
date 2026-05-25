import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes = [
  { path: '/', redirect: '/catalog' },
  {
    path: '/catalog',
    component: () => import('@/views/CatalogView.vue'),
    meta: { title: 'Каталог' },
  },
  {
    path: '/media/:id',
    component: () => import('@/views/MediaView.vue'),
    meta: { title: 'Произведение' },
  },
  {
    path: '/feed',
    component: () => import('@/views/FeedView.vue'),
    meta: { title: 'Лента' },
  },
  {
    path: '/profile/:username',
    component: () => import('@/views/ProfileView.vue'),
    meta: { title: 'Профиль' },
  },
  {
    path: '/reviews/new',
    component: () => import('@/views/ReviewFormView.vue'),
    meta: { title: 'Написать рецензию', requiresAuth: true },
  },
  {
    path: '/reviews/:id/edit',
    component: () => import('@/views/ReviewFormView.vue'),
    meta: { title: 'Редактировать рецензию', requiresAuth: true },
  },
  {
    path: '/admin/media/new',
    component: () => import('@/views/AdminMediaFormView.vue'),
    meta: { title: 'Добавить произведение', requiresAuth: true, requiresAdmin: true },
  },
  {
    path: '/admin/media/:id/edit',
    component: () => import('@/views/AdminMediaFormView.vue'),
    meta: { title: 'Редактировать произведение', requiresAuth: true, requiresAdmin: true },
  },
  {
    path: '/admin/users',
    component: () => import('@/views/AdminUsersView.vue'),
    meta: { title: 'Пользователи', requiresAuth: true, requiresAdmin: true },
  },
  {
    path: '/admin/moderation',
    component: () => import('@/views/AdminModerationView.vue'),
    meta: { title: 'Модерация рецензий', requiresAuth: true, requiresAdmin: true },
  },
  {
    path: '/login',
    component: () => import('@/views/LoginView.vue'),
    meta: { title: 'Войти', guestOnly: true },
  },
  {
    path: '/register',
    component: () => import('@/views/RegisterView.vue'),
    meta: { title: 'Регистрация', guestOnly: true },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: () => ({ top: 0 }),
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()

  if (!auth.initialized) {
    await auth.fetchMe()
  }

  if (to.meta.requiresAuth && !auth.isLoggedIn) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }

  if (to.meta.requiresAdmin && !auth.isAdmin) {
    return { path: '/catalog' }
  }

  if (to.meta.guestOnly && auth.isLoggedIn) {
    return { path: '/catalog' }
  }

  document.title = to.meta.title ? `${to.meta.title} — Критика` : 'Критика'
})

export default router
