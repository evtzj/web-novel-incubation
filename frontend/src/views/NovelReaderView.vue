<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api'
import type { Chapter } from '../types'

const route = useRoute(); const chapter = ref<Chapter | null>(null); const fontSize = ref(19); const sepia = ref(true)
onMounted(async () => { chapter.value = await api.chapter(Number(route.params.id)) })
</script>

<template>
  <div class="reader" :class="{ white: !sepia }">
    <header class="reader-bar"><button @click="$router.back()">←</button><span>海港故事</span><button @click="sepia = !sepia">◐</button></header>
    <article v-if="chapter" class="novel-page" :style="{fontSize: `${fontSize}px`}">
      <span class="reader-label">{{ chapter.sort_order.toString().padStart(2, '0') }}</span><h1>{{ chapter.title }}</h1><p class="reader-meta">{{ chapter.word_count }} 字 · 原創小說</p>
      <div class="novel-content"><p v-for="paragraph in chapter.content.split('\n').filter(Boolean)" :key="paragraph">{{ paragraph }}</p></div>
      <div class="chapter-end"><span>本章完</span><button @click="$router.back()">返回目錄</button></div>
    </article>
    <div class="font-controls"><button @click="fontSize = Math.max(16, fontSize - 1)">A−</button><span>字體</span><button @click="fontSize = Math.min(24, fontSize + 1)">A＋</button></div>
  </div>
</template>
