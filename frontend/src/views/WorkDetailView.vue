<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import type { CatalogItem, Work } from '../types'

const route = useRoute(); const router = useRouter()
const work = ref<Work | null>(null); const catalog = ref<CatalogItem[]>([]); const loading = ref(true)
const coverClass = computed(() => `cover-${Number(route.params.id) % 6}`)

onMounted(async () => {
  const id = Number(route.params.id)
  try { [work.value, catalog.value] = await Promise.all([api.work(id), api.catalog(id)]) }
  finally { loading.value = false }
})

function startReading(item = catalog.value[0]) {
  if (!item || !work.value) return
  router.push(`/read/${work.value.content_type}/${item.id}`)
}
</script>

<template>
  <div v-if="loading" class="state-message page-state">正在載入作品…</div>
  <div v-else-if="work" class="detail-view">
    <section class="detail-hero">
      <div class="detail-cover cover" :class="coverClass"><span class="cover-type">{{ work.content_type === 'novel' ? '小說' : '漫畫' }}</span><b>{{ work.title }}</b></div>
      <div class="detail-info">
        <div class="detail-tags"><span>{{ work.content_type === 'novel' ? '網文' : '漫畫' }}</span><span>{{ work.category }}</span></div>
        <h1>{{ work.title }}</h1><p class="author">作者 · {{ work.author_name }}</p>
        <p class="description">{{ work.description }}</p>
        <div class="detail-stats"><span><b>{{ catalog.length }}</b> 章節</span><span><b>9.2</b> 評分</span><span><b>2.8萬</b> 人氣</span></div>
        <div class="detail-actions"><button class="primary-button" :disabled="!catalog.length" @click="startReading()">開始閱讀</button><button class="save-button">♡ 加入書架</button></div>
      </div>
    </section>
    <section class="catalog-section">
      <div class="section-heading"><div><span class="section-kicker">CONTENTS</span><h2>{{ work.content_type === 'novel' ? '章節目錄' : '分話目錄' }}</h2></div><span>共 {{ catalog.length }} 話</span></div>
      <div v-if="catalog.length" class="catalog-list">
        <button v-for="item in catalog" :key="item.id" @click="startReading(item)"><span><i>{{ String(item.sort_order).padStart(2, '0') }}</i>{{ item.title }}</span><b>閱讀 →</b></button>
      </div>
      <p v-else class="empty-catalog">內容即將上線，先加入書架吧。</p>
    </section>
  </div>
</template>
