<script setup lang="ts">
import { useRoute } from 'vue-router'

const route = useRoute()
</script>

<template>
  <div class="app-shell">
    <header v-if="!route.path.startsWith('/read/')" class="site-header">
      <RouterLink to="/" class="brand">
        <span class="brand-mark">港</span>
        <span><strong>海港故事</strong><small>Harbour Stories</small></span>
      </RouterLink>
      <nav class="desktop-nav">
        <RouterLink to="/">探索</RouterLink><a href="#fresh">最新</a><a href="#ranking">榜單</a>
      </nav>
      <button class="search-button" aria-label="搜尋">⌕</button>
    </header>
    <main><RouterView /></main>
    <nav v-if="!route.path.startsWith('/read/')" class="bottom-nav">
      <RouterLink to="/"><span>⌂</span>首頁</RouterLink>
      <a href="#fresh"><span>◫</span>分類</a>
      <a href="#ranking"><span>♨</span>榜單</a>
      <a href="#"><span>♡</span>書架</a>
    </nav>
  </div>
</template>
