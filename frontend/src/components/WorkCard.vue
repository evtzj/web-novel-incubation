<script setup lang="ts">
import type { Work } from '../types'

defineProps<{ work: Work; index?: number; rank?: number }>()
</script>

<template>
  <RouterLink :to="`/works/${work.id}`" class="work-card">
    <div class="cover" :class="`cover-${(index || 0) % 6}`">
      <img v-if="work.cover_url" :src="work.cover_url" :alt="work.title" />
      <span v-else class="cover-type">{{ work.content_type === 'novel' ? '小說' : '漫畫' }}</span>
      <b v-if="!work.cover_url">{{ work.title }}</b>
      <i v-if="rank" class="rank">{{ rank }}</i>
    </div>
    <h3>{{ work.title }}</h3>
    <p>{{ work.category || '原創' }} · {{ work.author_name }}</p>
  </RouterLink>
</template>
