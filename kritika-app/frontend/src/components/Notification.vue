<template>
  <Teleport to="body">
    <div class="fixed bottom-4 right-4 z-[9999] flex flex-col gap-2 max-w-sm w-full">
      <TransitionGroup name="notif">
        <div
          v-for="n in notify.notifications"
          :key="n.id"
          class="flex items-start gap-3 p-3 rounded-xl shadow-lg text-sm font-medium cursor-pointer select-none"
          :class="{
            'bg-emerald-600 text-white': n.type === 'success',
            'bg-red-600 text-white': n.type === 'error',
            'bg-gray-700 text-white': n.type === 'info',
          }"
          @click="notify.remove(n.id)"
        >
          <span class="text-base leading-none mt-0.5">
            {{ n.type === 'success' ? '✓' : n.type === 'error' ? '✕' : 'ℹ' }}
          </span>
          <span>{{ n.message }}</span>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<script setup>
import { useNotificationStore } from '@/stores/notification'
const notify = useNotificationStore()
</script>

<style scoped>
.notif-enter-active,
.notif-leave-active {
  transition: all 0.25s ease;
}
.notif-enter-from {
  opacity: 0;
  transform: translateX(2rem);
}
.notif-leave-to {
  opacity: 0;
  transform: translateY(0.5rem);
}
</style>
