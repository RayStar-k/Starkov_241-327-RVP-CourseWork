<template>
  <div class="flex items-center gap-1">
    <template v-if="interactive">
      <button
        v-for="n in 10"
        :key="n"
        type="button"
        @click="emit('update:modelValue', n)"
        @mouseenter="hover = n"
        @mouseleave="hover = 0"
        class="text-lg leading-none focus:outline-none transition-colors"
        :class="n <= (hover || modelValue) ? 'text-amber-400' : 'text-gray-300'"
        :aria-label="`Оценка ${n}`"
      >★</button>
      <span class="ml-1 text-sm font-semibold text-gray-700">{{ modelValue }}/10</span>
    </template>

    <template v-else>
      <span
        v-for="n in 10"
        :key="n"
        class="text-sm leading-none"
        :class="n <= displayValue ? 'text-amber-400' : 'text-gray-200'"
      >★</span>
      <span v-if="showValue" class="ml-1 text-sm font-semibold text-gray-700">{{ rating }}</span>
    </template>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'

const props = defineProps({
  modelValue: { type: Number, default: 0 },
  rating: { type: [Number, String], default: 0 },
  interactive: { type: Boolean, default: false },
  showValue: { type: Boolean, default: true },
})

const emit = defineEmits(['update:modelValue'])
const hover = ref(0)
const displayValue = computed(() => Math.round(Number(props.rating)))
</script>
