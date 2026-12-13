<script setup lang="ts">
import { ref, onMounted, onUnmounted } from "vue";
import { useRouter } from "vue-router";
import * as KeyService from "../../../bindings/github.com/xiaohuzi09/dev-turbo/service/keyservice";
import { TOOLS } from "@/constants/tools";

const router = useRouter();

const formatTime = () =>
  new Date().toLocaleTimeString("zh-CN", { hour12: false });
const formatDate = () =>
  new Date().toLocaleDateString("zh-CN", {
    year: "numeric",
    month: "long",
    day: "numeric",
    weekday: "long",
  });
const currentTime = ref(formatTime());
const currentDate = ref(formatDate());
let clockTimer: ReturnType<typeof setInterval> | null = null;

const keyCount = ref(0);

const tools = TOOLS.map((tool) => ({
  path: tool.path,
  label: tool.name,
  desc: tool.desc,
  icon: tool.icon,
}));

const goTo = (path: string) => router.push(path);

const loadKeyCount = async () => {
  try {
    const keys = await KeyService.GetAllKeys();
    keyCount.value = keys.length;
  } catch {
    keyCount.value = 0;
  }
};

onMounted(() => {
  clockTimer = setInterval(() => {
    currentTime.value = formatTime();
    currentDate.value = formatDate();
  }, 1000);
  loadKeyCount();
});

onUnmounted(() => {
  if (clockTimer) clearInterval(clockTimer);
});
</script>

<template>
  <div class="home">
    <!-- 仪器面板：标题 + 等宽时钟 -->
    <section class="hero">
      <div class="hero-left">
        <p class="hero-eyebrow">本地优先 · 开发者工具箱</p>
        <h1 class="hero-title">Dev Turbo</h1>
      </div>
      <div class="hero-clock">
        <div class="hero-clock-time">{{ currentTime }}</div>
        <div class="hero-clock-date">{{ currentDate }}</div>
      </div>
    </section>

    <!-- 读数行 -->
    <section class="stats">
      <div class="stat" @click="goTo('/key')">
        <div class="stat-value">{{ keyCount }}</div>
        <div class="stat-label">已存密钥</div>
      </div>
      <div class="stat-divider"></div>
      <div class="stat">
        <div class="stat-value">{{ tools.length }}</div>
        <div class="stat-label">开发工具</div>
      </div>
      <div class="stat-divider"></div>
      <button class="stat stat-link" @click="goTo('/tools/json')">
        <div class="stat-value-sm">JSON 格式化</div>
        <div class="stat-label">快速开始 →</div>
      </button>
    </section>

    <!-- 工具入口网格 -->
    <section class="tools-section">
      <div class="section-title">开发工具</div>
      <div class="tools-grid">
        <div
          v-for="tool in tools"
          :key="tool.path"
          class="tool-card group"
          @click="goTo(tool.path)"
        >
          <div class="tool-card-icon-wrap">
            <span :class="tool.icon"></span>
          </div>
          <div class="tool-card-body">
            <div class="tool-card-label">{{ tool.label }}</div>
            <div class="tool-card-desc">{{ tool.desc }}</div>
          </div>
          <span class="i-mdi-chevron-right tool-card-arrow"></span>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.home {
  @apply w-full h-full flex flex-col gap-6 p-7 box-border overflow-y-auto;
}

/* 仪器面板 */
.hero {
  @apply flex flex-col sm:flex-row items-start sm:items-end justify-between gap-4 pb-6 flex-shrink-0;
  border-bottom: 1px solid var(--app-border-light);
}

.hero-eyebrow {
  @apply text-xs m-0 mb-2;
  color: var(--app-text-tertiary);
  letter-spacing: 0.02em;
}

.hero-title {
  @apply m-0;
  font-size: 26px;
}

.hero-clock {
  @apply text-right flex-shrink-0;
}

.hero-clock-time {
  font-family: var(--app-font-mono);
  font-size: 34px;
  line-height: 1.1;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
  color: var(--app-text-primary);
  letter-spacing: 0.01em;
}

.hero-clock-date {
  @apply text-xs mt-1.5;
  color: var(--app-text-tertiary);
}

/* 读数行 */
.stats {
  @apply flex items-center gap-8 flex-shrink-0 flex-wrap;
}

.stat {
  @apply flex flex-col gap-1;
  background: none;
  border: none;
  padding: 0;
  text-align: left;
  cursor: default;
}

.stat-value {
  @apply text-[22px] font-semibold;
  color: var(--app-text-primary);
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
}

.stat-value-sm {
  @apply text-base font-semibold;
  color: var(--app-text-primary);
  line-height: 1.4;
}

.stat-label {
  @apply text-xs;
  color: var(--app-text-secondary);
}

.stat-link {
  cursor: pointer;
}

.stat-link .stat-value-sm {
  transition: color var(--app-transition-fast);
}

.stat-link:hover .stat-value-sm {
  color: var(--app-primary);
}

.stat-divider {
  @apply w-px h-9;
  background-color: var(--app-border-light);
}

/* 工具区 */
.section-title {
  @apply text-sm font-semibold mb-3 flex-shrink-0;
  color: var(--app-text-primary);
}

.tools-grid {
  @apply grid gap-3;
  grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
}

.tool-card {
  @apply flex items-center gap-3 p-4 rounded-[10px] cursor-pointer;
  background-color: var(--app-surface);
  border: 1px solid var(--app-border);
  transition:
    border-color var(--app-transition-fast),
    background-color var(--app-transition-fast);
}

.tool-card:hover {
  border-color: var(--app-primary-light-7);
}

.tool-card:active {
  background-color: var(--app-surface-secondary);
}

.tool-card-icon-wrap {
  @apply w-[34px] h-[34px] rounded-[8px] flex items-center justify-center text-lg flex-shrink-0;
  background-color: var(--app-surface-secondary);
  color: var(--app-text-secondary);
  transition:
    background-color var(--app-transition-fast),
    color var(--app-transition-fast);
}

.tool-card:hover .tool-card-icon-wrap {
  background-color: var(--app-primary-light-9);
  color: var(--app-primary);
}

.tool-card-body {
  @apply flex-1 min-w-0;
}

.tool-card-label {
  @apply text-sm font-medium;
  color: var(--app-text-primary);
}

.tool-card-desc {
  @apply text-xs mt-0.5 truncate;
  color: var(--app-text-secondary);
}

.tool-card-arrow {
  @apply text-base flex-shrink-0;
  color: var(--app-text-tertiary);
  opacity: 0;
  transform: translateX(-4px);
  transition:
    opacity var(--app-transition-fast),
    transform var(--app-transition-fast),
    color var(--app-transition-fast);
}

.tool-card:hover .tool-card-arrow {
  opacity: 1;
  transform: translateX(0);
  color: var(--app-primary);
}
</style>
