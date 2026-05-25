<template>
  <div
    :class="[sizeClass, 'rounded-full overflow-hidden bg-primary-100 flex items-center justify-center flex-shrink-0']"
  >
    <img v-if="src" :src="src" :alt="name" class="w-full h-full object-cover" />
    <span v-else :class="textClass" class="font-semibold text-primary-700 select-none uppercase">
      {{ initials }}
    </span>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  src: { type: String, default: null },
  name: { type: String, default: '' },
  size: { type: String, default: 'md' }, // sm | md | lg | xl
})

const sizeClass = computed(() => ({
  sm: 'w-8 h-8',
  md: 'w-10 h-10',
  lg: 'w-14 h-14',
  xl: 'w-20 h-20',
}[props.size] ?? 'w-10 h-10'))

const textClass = computed(() => ({
  sm: 'text-xs',
  md: 'text-sm',
  lg: 'text-lg',
  xl: 'text-2xl',
}[props.size] ?? 'text-sm'))

const initials = computed(() => {
  if (!props.name) return '?'
  return props.name.split(' ').map((w) => w[0]).slice(0, 2).join('')
})
</script>
