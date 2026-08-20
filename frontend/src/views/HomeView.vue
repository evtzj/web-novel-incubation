<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../api'
import WorkCard from '../components/WorkCard.vue'
import type { ContentType, Work } from '../types'

const works = ref<Work[]>([])
const rankings = ref<Work[]>([])
const activeType = ref<'all' | ContentType>('all')
const loading = ref(true)
const error = ref('')

const filtered = computed(() =>
  activeType.value === 'all' ? works.value : works.value.filter((work) => work.content_type === activeType.value),
)

onMounted(async () => {
  try { [works.value, rankings.value] = await Promise.all([api.works(), api.rankings()]) }
  catch { error.value = '暫時未能連接內容服務，請確認後端已啟動。' }
  finally { loading.value = false }
})
</script>

<template>
  <div class="home-view">
    <section class="hero">
      <div class="hero-copy">
        <span class="eyebrow">本週編輯精選 · 香港原創</span>
        <h1>城市很吵，<br /><em>故事會替你留一盞燈。</em></h1>
        <p>從維港夜色到城寨奇遇，讀一段只屬於這座城市的想像。</p>
        <a href="#fresh" class="primary-button">開始探索 <span>→</span></a>
      </div>
      <div class="hero-art" aria-hidden="true">
        <div class="moon"></div><div class="tower"></div><div class="tram">叮叮</div>
        <span class="building b1"></span><span class="building b2"></span><span class="building b3"></span>
      </div>
    </section>

    <section id="fresh" class="content-section">
      <div class="section-heading">
        <div><span class="section-kicker">DISCOVER</span><h2>發現好故事</h2></div>
        <div class="segmented">
          <button v-for="tab in [{v:'all',l:'全部'},{v:'novel',l:'網文'},{v:'comic',l:'漫畫'}]" :key="tab.v" :class="{active: activeType === tab.v}" @click="activeType = tab.v as typeof activeType">{{ tab.l }}</button>
        </div>
      </div>
      <p v-if="loading" class="state-message">正在翻開故事…</p>
      <p v-else-if="error" class="state-message error">{{ error }}</p>
      <div v-else class="work-grid">
        <WorkCard v-for="(work, index) in filtered" :key="work.id" :work="work" :index="index" />
      </div>
    </section>

    <section id="ranking" class="ranking-section">
      <div class="ranking-copy"><span class="section-kicker">TRENDING</span><h2>讀者熱選</h2><p>此刻，大家正在看的香港故事。</p></div>
      <div class="ranking-list">
        <WorkCard v-for="(work, index) in rankings.slice(0, 3)" :key="work.id" :work="work" :index="index + 2" :rank="index + 1" />
      </div>
    </section>

    <section class="creator-banner">
      <div><span>✦ 原創者計劃</span><h2>下一個故事，由你開始。</h2><p>讓作品被看見，讓香港原創走得更遠。</p></div>
      <button>了解投稿計劃</button>
    </section>
  </div>
</template>
