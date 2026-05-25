import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useNotificationStore = defineStore('notification', () => {
  const notifications = ref([])

  function show(message, type = 'success', duration = 3500) {
    const id = Date.now() + Math.random()
    notifications.value.push({ id, message, type })
    setTimeout(() => remove(id), duration)
  }

  function remove(id) {
    notifications.value = notifications.value.filter((n) => n.id !== id)
  }

  const success = (msg) => show(msg, 'success')
  const error = (msg) => show(msg, 'error')
  const info = (msg) => show(msg, 'info')

  return { notifications, show, remove, success, error, info }
})
