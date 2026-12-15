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

// 单一导航列表（由 TOOLS 常量派生，首页与密钥管理置顶）
const navItems: NavItem[] = [
  { path: "/", label: "首页", icon: "i-mdi-home-assistant" },
  { path: "/key", label: "密钥管理", icon: "i-mdi-key-chain" },
  ...TOOLS.map((tool) => ({
    path: tool.path,
    label: tool.name,
    icon: tool.icon,
  })),
];

const isActive = (path: string): boolean => {
  return path === "/" ? route.path === "/" : route.path.startsWith(path);
};
</script>

<template>
  <div class="layout">
    <!-- 顶栏 -->
    <header class="header">
      <div class="header-brand">
        <div class="brand-logo">
          <BrandMark />
        </div>
        <span class="brand-name">Dev Turbo</span>
      </div>
      <div class="header-actions">
        <button
          class="theme-toggle"
          @click="toggle"
          :title="isDark ? '切换到亮色模式' : '切换到黑暗模式'"
        >
          <span v-if="isDark" class="i-carbon-sun"></span>
          <span v-else class="i-carbon-moon"></span>
        </button>
      </div>
    </header>

    <!-- 主体：侧边栏 + 内容区 -->
    <div class="content">
      <aside class="sidebar">
        <nav class="nav-scroll">
          <router-link
            v-for="item in navItems"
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
      </aside>

      <main class="main-content">
        <div class="card">
          <router-view v-slot="{ Component }">
            <transition name="fade" mode="out-in">
              <component :is="Component" />
            </transition>
          </router-view>
        </div>
      </main>
    </div>
  </div>
</template>

<style scoped>
.layout {
  @apply w-full h-full flex flex-col;
  background-color: var(--app-bg);
}

/* Header */
.header {
  @apply w-full h-52px pl-100px pr-4 box-border flex items-center justify-between flex-shrink-0 z-10;
  background-color: var(--app-surface);
  border-bottom: 1px solid var(--app-border);
}

.header-brand {
  @apply flex items-center gap-2.5;
}

.brand-logo {
  @apply w-24px h-24px rounded-[7px] flex items-center justify-center;
  background-color: var(--app-primary-light-9);
  color: var(--app-primary);
}

.brand-mark {
  @apply block w-16px h-16px;
}

.brand-name {
  @apply text-sm font-semibold tracking-tight;
  color: var(--app-text-primary);
}

.header-actions {
  @apply flex items-center gap-1;
}

.theme-toggle {
  @apply w-36px h-36px rounded-[8px] flex items-center justify-center cursor-pointer text-base;
  background-color: transparent;
  border: none;
  color: var(--app-text-tertiary);
  transition:
    background-color var(--app-transition-fast),
    color var(--app-transition-fast);
}

.theme-toggle:hover {
  background-color: var(--app-surface-secondary);
  color: var(--app-text-primary);
}

/* Content */
.content {
  @apply w-full flex-1 flex flex-row gap-3 p-4 box-border overflow-hidden min-h-0;
}

/* Sidebar */
.sidebar {
  @apply w-[184px] flex-shrink-0 self-stretch rounded-[12px] flex flex-col overflow-hidden;
  background-color: var(--app-surface);
  border: 1px solid var(--app-border);
}

.nav-scroll {
  @apply flex-1 overflow-y-auto py-3 px-2 flex flex-col gap-0.5;
}

.nav-item {
  @apply flex items-center gap-3 px-3 py-2 rounded-[8px] text-sm no-underline cursor-pointer;
  color: var(--app-text-secondary);
  font-weight: 500;
  transition:
    background-color var(--app-transition-fast),
    color var(--app-transition-fast);
}

.nav-item:hover {
  background-color: var(--app-surface-secondary);
  color: var(--app-text-primary);
}

.nav-item.active {
  background-color: var(--app-primary-light-9);
  color: var(--app-primary);
  box-shadow: inset 2px 0 0 var(--app-primary);
}

.nav-item.active:hover {
  background-color: var(--app-primary-light-8);
  color: var(--app-primary);
}

.nav-item-icon {
  @apply text-lg flex-shrink-0;
}

.nav-item-label {
  @apply truncate;
}

/* Main */
.main-content {
  @apply flex-1 h-full min-h-0 rounded-[12px] flex flex-col;
}

.card {
  @apply w-full flex-1 min-h-0 rounded-[12px] overflow-hidden;
  background-color: var(--app-surface);
  border: 1px solid var(--app-border);
}

/* Route transition：仅淡入淡出 */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 180ms cubic-bezier(0.4, 0, 0.2, 1);
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
