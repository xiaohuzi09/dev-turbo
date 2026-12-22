<script setup lang="ts">
import { useRoute } from "vue-router";
import { useTheme } from "@/composables/useTheme";
import BrandMark from "@/components/BrandMark.vue";
import { TOOLS } from "@/constants/tools";

const route = useRoute();
const { isDark, toggle } = useTheme();

interface NavItem {
  path: string;
  label: string;
  icon: string;
}

const mainNavItems: NavItem[] = [
  { path: "/", label: "首页", icon: "i-mdi-home-assistant" },
  { path: "/key", label: "密钥管理", icon: "i-mdi-key-chain" },
];

const toolNavItems: NavItem[] = TOOLS.map((tool) => ({
  path: tool.path,
  label: tool.name,
  icon: tool.icon,
}));

const isActive = (path: string): boolean => {
  return path === "/" ? route.path === "/" : route.path.startsWith(path);
};
</script>

<template>
  <div class="layout">
    <!-- 顶栏 -->
    <header class="header">
      <router-link to="/" class="header-brand" title="返回首页">
        <div class="brand-logo">
          <BrandMark />
        </div>
        <span class="brand-name">Dev Turbo</span>
      </router-link>
      <div class="header-actions">
        <button
          class="theme-toggle"
          @click="toggle"
          :title="isDark ? '切换到亮色模式' : '切换到黑暗模式'"
        >
          <transition name="theme-swap" mode="out-in">
            <span
              :key="isDark ? 'sun' : 'moon'"
              :class="isDark ? 'i-carbon-sun' : 'i-carbon-moon'"
            ></span>
          </transition>
        </button>
      </div>
    </header>

    <!-- 主体：侧边栏 + 内容区 -->
    <div class="content">
      <aside class="sidebar">
        <nav class="nav-scroll">
          <router-link
            v-for="item in mainNavItems"
            :key="item.path"
            :to="item.path"
            class="nav-item"
            :class="{ active: isActive(item.path) }"
            :title="item.label"
          >
            <span :class="item.icon" class="nav-item-icon"></span>
            <span class="nav-item-label">{{ item.label }}</span>
          </router-link>

          <div class="nav-section-label">开发工具</div>

          <router-link
            v-for="item in toolNavItems"
            :key="item.path"
            :to="item.path"
            class="nav-item"
            :class="{ active: isActive(item.path) }"
            :title="item.label"
          >
            <span :class="item.icon" class="nav-item-icon"></span>
            <span class="nav-item-label">{{ item.label }}</span>
          </router-link>
        </nav>

        <div class="sidebar-footer">
          <span class="status-dot"></span>
          <span>本地运行 · 隐私安全</span>
        </div>
      </aside>

      <main class="main-content">
        <router-view v-slot="{ Component }">
          <transition name="page" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </main>
    </div>
  </div>
</template>

<style scoped>
.layout {
  @apply w-full h-full flex flex-col;
  background-color: var(--app-bg);
}

/* Header：通栏融合，底部发丝线 */
.header {
  @apply w-full h-[56px] pl-[88px] pr-5 box-border flex items-center justify-between flex-shrink-0 z-10;
  background-color: var(--app-surface);
  border-bottom: 1px solid var(--app-border-light);
}

.header-brand {
  @apply flex items-center gap-2.5 no-underline cursor-pointer;
}

.brand-logo {
  @apply w-[30px] h-[30px] rounded-[9px] flex items-center justify-center;
  background-color: var(--app-primary);
  color: var(--app-on-primary);
  transition:
    background-color var(--app-transition-fast),
    transform var(--app-transition);
}

.brand-logo :deep(svg) {
  width: 18px;
  height: 18px;
  display: block;
  transition: transform 560ms var(--app-ease-out);
}

.header-brand:hover .brand-logo :deep(svg) {
  transform: rotate(180deg);
}

.brand-name {
  @apply text-[15px] font-semibold tracking-tight;
  color: var(--app-text-primary);
  letter-spacing: -0.01em;
}

.header-actions {
  @apply flex items-center gap-1.5;
}

.theme-toggle {
  @apply w-32px h-32px rounded-[8px] flex items-center justify-center cursor-pointer text-[17px];
  background-color: transparent;
  border: none;
  color: var(--app-text-secondary);
  transition:
    background-color var(--app-transition-fast),
    color var(--app-transition-fast);
}

.theme-toggle:hover {
  background-color: var(--app-primary-light-9);
  color: var(--app-text-primary);
}

.theme-swap-enter-active,
.theme-swap-leave-active {
  transition:
    opacity 180ms var(--app-ease-out),
    transform 220ms var(--app-ease-out);
}

.theme-swap-enter-from {
  opacity: 0;
  transform: rotate(-90deg) scale(0.6);
}

.theme-swap-leave-to {
  opacity: 0;
  transform: rotate(90deg) scale(0.6);
}

/* Content：无缝拼接，侧栏与主画布各司其职 */
.content {
  @apply w-full flex-1 flex flex-row overflow-hidden min-h-0;
}

/* Sidebar */
.sidebar {
  @apply w-[208px] flex-shrink-0 self-stretch flex flex-col overflow-hidden;
  background-color: var(--app-surface);
  border-right: 1px solid var(--app-border-light);
}

.nav-scroll {
  @apply flex-1 overflow-y-auto py-3.5 px-3 flex flex-col gap-1;
}

.nav-section-label {
  @apply mt-3 mb-1.5 px-3 text-[11px] font-medium select-none;
  color: var(--app-text-tertiary);
  letter-spacing: 0.06em;
}

.nav-item {
  @apply relative flex items-center gap-3 px-3 py-2 rounded-[8px] text-[13px] no-underline cursor-pointer;
  color: var(--app-text-secondary);
  font-weight: 500;
  transition:
    background-color var(--app-transition-fast),
    color var(--app-transition-fast);
}

.nav-item:hover {
  background-color: var(--app-surface-hover);
  color: var(--app-text-primary);
}

.nav-item.active {
  background-color: var(--app-primary-light-9);
  color: var(--app-primary);
  font-weight: 600;
}

.nav-item.active:hover {
  background-color: var(--app-primary-light-8);
  color: var(--app-primary);
}

.nav-item-icon {
  @apply text-[17px] flex-shrink-0;
  transition: transform var(--app-transition-fast);
}

.nav-item:hover .nav-item-icon {
  transform: translateX(1px);
}

.nav-item-label {
  @apply truncate;
}

.sidebar-footer {
  @apply flex items-center gap-2 px-5 py-3.5 text-[11px] flex-shrink-0;
  color: var(--app-text-tertiary);
  border-top: 1px solid var(--app-border-light);
}

.status-dot {
  @apply w-1.5 h-1.5 rounded-full flex-shrink-0;
  background-color: var(--app-success);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--app-success) 14%, transparent);
}

/* Main：直接落在画布上，内部面板自带白底 */
.main-content {
  @apply flex-1 h-full min-w-0 min-h-0 overflow-hidden;
}
</style>
