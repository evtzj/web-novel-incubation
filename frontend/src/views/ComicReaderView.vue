<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api'
import type { ComicEpisode } from '../types'

const route = useRoute(); const episode = ref<ComicEpisode | null>(null); const chrome = ref(true)
onMounted(async () => { episode.value = await api.comicEpisode(Number(route.params.id)) })
</script>

<template>
  <div class="comic-reader" @click="chrome = !chrome">
    <header v-if="chrome" class="comic-bar"><button @click.stop="$router.back()">←</button><span>{{ episode?.title || '載入中…' }}</span><button>•••</button></header>
    <div v-if="episode" class="comic-pages"><img v-for="page in episode.pages" :key="page.id" :src="page.image_url" :alt="`第 ${page.page_order} 頁`" /></div>
    <div v-if="episode" class="comic-end"><span>— 本話完 —</span><button @click.stop="$router.back()">返回目錄</button></div>
  </div>
</template>
