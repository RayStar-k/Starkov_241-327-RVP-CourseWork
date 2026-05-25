<template>
  <div class="min-h-screen flex flex-col">
    <AppHeader />
    <main class="flex-1">
      <RouterView />
    </main>
    <AppFooter />
    <Notification />
  </div>
</template>

<script setup>
import AppHeader from '@/components/AppHeader.vue'
import AppFooter from '@/components/AppFooter.vue'
import Notification from '@/components/Notification.vue'
import { useAuthStore } from '@/stores/auth'
import { onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useNotificationStore } from '@/stores/notification'

const auth = useAuthStore()
const router = useRouter()
const notify = useNotificationStore()

function onUnauthorized() {
  auth.user = null
  notify.info('Сессия истекла. Войдите снова.')
  router.push('/login')
}

onMounted(() => window.addEventListener('unauthorized', onUnauthorized))
onUnmounted(() => window.removeEventListener('unauthorized', onUnauthorized))
</script>
