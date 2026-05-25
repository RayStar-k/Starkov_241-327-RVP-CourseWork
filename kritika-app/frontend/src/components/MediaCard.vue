<template>
  <RouterLink :to="`/media/${item.id}`" class="card group hover:shadow-md transition-shadow flex flex-col">
    <div class="aspect-[2/3] bg-gray-100 overflow-hidden relative">
      <img
        v-if="item.cover_url"
        :src="item.cover_url"
        :alt="item.title"
        class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
        loading="lazy"
      />
      <div v-else class="w-full h-full flex items-center justify-center">
        <span class="text-4xl opacity-30">{{ item.type === 'book' ? '📖' : '🎬' }}</span>
      </div>

      <span class="absolute top-2 left-2 badge text-xs"
        :class="item.type === 'book' ? 'bg-blue-100 text-blue-700' : 'bg-purple-100 text-purple-700'">
        {{ item.type === 'book' ? 'Книга' : 'Фильм' }}
      </span>
    </div>

    <div class="p-3 flex flex-col flex-1 gap-1">
      <h3 class="font-semibold text-sm text-gray-900 line-clamp-2 leading-snug group-hover:text-primary-700 transition-colors">
        {{ item.title }}
      </h3>
      <p class="text-xs text-gray-500 truncate">
        {{ item.author?.name || '—' }} · {{ item.year }}
      </p>
      <div v-if="item.genre" class="mt-auto pt-1">
        <span class="badge-gray text-xs">{{ item.genre.name }}</span>
      </div>
      <div class="flex items-center justify-between mt-1 gap-2">
        <StarRating :rating="item.avg_rating" :show-value="true" />
        <span v-if="item.reviews_count > 0"
          class="inline-flex items-center gap-1 rounded-full bg-primary-50 px-2 py-0.5 text-xs font-medium text-primary-700 shrink-0">
          <svg class="w-3 h-3 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round"
              d="M7 8h10M7 12h4m1 8l-4-4H5a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v8a2 2 0 01-2 2h-3l-4 4z" />
          </svg>
          {{ item.reviews_count }}
        </span>
      </div>
    </div>
  </RouterLink>
</template>

<script setup>
import StarRating from '@/components/StarRating.vue'

defineProps({
  item: { type: Object, required: true },
})

function pluralReviews(n) {
  const mod10 = n % 10
  const mod100 = n % 100
  if (mod10 === 1 && mod100 !== 11) return `${n} рецензия`
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 10 || mod100 >= 20)) return `${n} рецензии`
  return `${n} рецензий`
}
</script>
