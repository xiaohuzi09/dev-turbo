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
const tzLabel = (() => {
  const offset = -new Date().getTimezoneOffset() / 60;
  return `UTC${offset >= 0 ? "+" : ""}${offset}`;
})();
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
        <div class="hero-clock-date">
          <span>{{ currentDate }}</span>
          <span class="tz-tag">{{ tzLabel }}</span>
        </div>
      </div>
    </section>

    <!-- 读数行：上下发丝线夹出的仪器读数区 -->
    <section class="stats">
      <button class="stat stat-btn" @click="goTo('/key')">
        <div class="stat-value">{{ keyCount }}</div>
        <div class="stat-label">已存密钥</div>
      </button>
      <div class="stat-divider"></div>
      <div class="stat">
        <div class="stat-value">{{ tools.length }}</div>
        <div class="stat-label">开发工具</div>
      </div>
      <div class="stat-divider"></div>
      <button class="stat stat-btn stat-link" @click="goTo('/tools/json')">
        <div class="stat-value-sm">JSON 格式化</div>
        <div class="stat-label quick-label">
          快速开始
          <span class="i-mdi-arrow-right quick-arrow"></span>
        </div>
      </button>
    </section>

    <!-- 工具入口网格 -->
    <section class="tools-section">
      <div class="section-header">
        <span class="section-title">开发工具</span>
        <span class="section-count">{{ tools.length }}</span>
      </div>
      <div class="tools-grid">
        <div
          v-for="(tool, index) in tools"
          :key="tool.path"
          class="tool-card"
          :style="{ '--i': index }"
          tabindex="0"
          role="button"
          @click="goTo(tool.path)"
          @keydown.enter="goTo(tool.path)"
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
  @apply w-full h-full flex flex-col gap-5 overflow-y-auto box-border;
  padding: 24px 28px;
}

/* 仪器面板 */
.hero {
  @apply flex flex-col sm:flex-row items-start sm:items-end justify-between gap-4 flex-shrink-0;
  animation: app-fade-up 480ms var(--app-ease-out) backwards;
}

.hero-eyebrow {
  @apply text-[11px] font-medium m-0 mb-2 flex items-center gap-2;
  color: var(--app-text-tertiary);
  letter-spacing: 0.1em;
}

.hero-eyebrow::before {
  content: "";
  width: 14px;
  height: 2px;
  border-radius: 2px;
  background-color: var(--app-primary);
  opacity: 0.65;
}

.hero-title {
  @apply m-0;
  font-size: 32px;
  font-weight: 700;
  letter-spacing: -0.03em;
  line-height: 1.15;
}

.hero-clock {
  @apply text-right flex-shrink-0;
}

.hero-clock-time {
  font-family: var(--app-font-mono);
  font-size: 40px;
  line-height: 1.05;
  font-weight: 500;
  font-variant-numeric: tabular-nums;
  color: var(--app-text-primary);
  letter-spacing: -0.02em;
}

.hero-clock-date {
  @apply text-xs mt-2 flex items-center justify-end gap-2;
  color: var(--app-text-tertiary);
}

.tz-tag {
  font-family: var(--app-font-mono);
  font-size: 10px;
  padding: 0 5px;
  border-radius: 4px;
  border: 1px solid var(--app-border);
  background-color: var(--app-surface);
  color: var(--app-text-tertiary);
}

/* 读数行 */
.stats {
  @apply flex items-center gap-10 flex-shrink-0 flex-wrap py-4 px-1;
  border-top: 1px solid var(--app-border-light);
  border-bottom: 1px solid var(--app-border-light);
  animation: app-fade-up 480ms var(--app-ease-out) 70ms backwards;
}

.stat {
  @apply flex flex-col gap-1;
  background: none;
  border: none;
  padding: 0;
  text-align: left;
  cursor: default;
  border-radius: 6px;
}

.stat-btn {
  cursor: pointer;
}

.stat-btn:hover {
  background: none;
}

.stat-value {
  @apply text-[24px] font-semibold;
  color: var(--app-text-primary);
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
  transition: color var(--app-transition-fast);
}

.stat-btn:hover .stat-value {
  color: var(--app-text-secondary);
}

.stat-value-sm {
  @apply text-[15px] font-semibold;
  color: var(--app-text-primary);
  line-height: 1.65;
  transition: color var(--app-transition-fast);
}

.stat-label {
  @apply text-xs flex items-center gap-1;
  color: var(--app-text-secondary);
}

.stat-link:hover .stat-value-sm {
  color: var(--app-primary);
}

.quick-arrow {
  @apply text-xs;
  transition: transform var(--app-transition) var(--app-ease-out);
}

.stat-link:hover .quick-arrow {
  transform: translateX(3px);
}

.stat-divider {
  @apply w-px h-9;
  background-color: var(--app-border);
}

/* 工具区 */
.tools-section {
  @apply flex-shrink-0;
}

.section-header {
  @apply flex items-center gap-2 mb-3.5;
  animation: app-fade-up 480ms var(--app-ease-out) 120ms backwards;
}

.section-title {
  @apply text-sm font-semibold;
  color: var(--app-text-primary);
}

.section-count {
  font-family: var(--app-font-mono);
  font-size: 11px;
  line-height: 1;
  padding: 4px 6px;
  border-radius: 5px;
  background-color: var(--app-primary-light-9);
  color: var(--app-text-secondary);
}

.tools-grid {
  @apply grid gap-3.5;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
}

.tool-card {
  @apply flex items-center gap-3.5 p-5 rounded-[12px] cursor-pointer select-none;
  background-color: var(--app-surface);
  border: 1px solid var(--app-border);
  outline: none;
  animation: app-fade-up 400ms var(--app-ease-out) backwards;
  animation-delay: calc(70ms + var(--i, 0) * 24ms);
  transition:
    transform var(--app-transition) var(--app-ease-out),
    box-shadow var(--app-transition) var(--app-ease-out),
    border-color var(--app-transition-fast),
    background-color var(--app-transition-fast);
}

.tool-card:hover {
  transform: translateY(-3px);
  border-color: var(--app-primary-light-7);
  box-shadow: var(--app-shadow-hover);
}

.tool-card:focus-visible {
  border-color: var(--app-primary);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--app-primary) 12%, transparent);
}

.tool-card:active {
  transform: translateY(-1px) scale(0.99);
  transition-duration: 80ms;
}

.tool-card-icon-wrap {
  @apply w-[40px] h-[40px] rounded-[10px] flex items-center justify-center text-[20px] flex-shrink-0;
  background-color: var(--app-surface-secondary);
  border: 1px solid var(--app-border-light);
  color: var(--app-text-primary);
  transition:
    background-color var(--app-transition-fast),
    border-color var(--app-transition-fast),
    color var(--app-transition-fast),
    transform var(--app-transition) var(--app-ease-out);
}

.tool-card:hover .tool-card-icon-wrap {
  background-color: var(--app-primary);
  border-color: var(--app-primary);
  color: var(--app-on-primary);
  transform: scale(1.05);
}

.tool-card-body {
  @apply flex-1 min-w-0;
}

.tool-card-label {
  @apply text-[14px] font-semibold;
  color: var(--app-text-primary);
  letter-spacing: -0.005em;
}

.tool-card-desc {
  @apply text-xs mt-1 truncate;
  color: var(--app-text-secondary);
}

.tool-card-arrow {
  @apply text-base flex-shrink-0;
  color: var(--app-text-tertiary);
  opacity: 0;
  transform: translateX(-6px);
  transition:
    opacity var(--app-transition) var(--app-ease-out),
    transform var(--app-transition) var(--app-ease-out),
    color var(--app-transition-fast);
}

.tool-card:hover .tool-card-arrow {
  opacity: 1;
  transform: translateX(0);
  color: var(--app-primary);
}
</style>
