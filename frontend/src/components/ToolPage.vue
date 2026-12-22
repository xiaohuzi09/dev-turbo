<script setup lang="ts">
import { computed } from "vue";

const props = withDefaults(
  defineProps<{
    title: string;
    description?: string;
    icon?: string;
  }>(),
  {
    description: "",
    icon: "",
  }
);

const iconClass = computed(() => props.icon || "i-mdi-tools");
</script>

<template>
  <div class="tool-page">
    <!-- 标题区：图标芯片 + 题名，发丝线分隔 -->
    <header class="tool-header">
      <div class="tool-title-row">
        <div class="tool-icon-chip">
          <span :class="iconClass" class="tool-icon"></span>
        </div>
        <div class="tool-title-text">
          <h2 class="tool-title">{{ title }}</h2>
          <p v-if="description" class="tool-desc">{{ description }}</p>
        </div>
      </div>
    </header>

    <!-- 工具内容区 -->
    <div class="tool-body">
      <slot />
    </div>
  </div>
</template>

<style scoped>
.tool-page {
  @apply w-full h-full flex flex-col box-border overflow-hidden;
  padding: 24px 28px 24px;
  
}

.tool-header {
  @apply flex-shrink-0 pb-4;
  border-bottom: 1px solid var(--app-border-light);
  margin-bottom: 20px;
}

.tool-title-row {
  @apply flex items-center gap-3;
}

.tool-icon-chip {
  @apply w-[38px] h-[38px] rounded-[10px] flex items-center justify-center flex-shrink-0;
  background-color: var(--app-surface);
  border: 1px solid var(--app-border);
  color: var(--app-text-primary);
}

.tool-icon {
  @apply text-[19px] flex-shrink-0;
}

.tool-title-text {
  @apply min-w-0 flex flex-col gap-0.5;
}

.tool-title {
  @apply m-0;
  font-size: 19px;
  font-weight: 600;
  letter-spacing: -0.015em;
  line-height: 1.3;
  color: var(--app-text-primary);
}

.tool-desc {
  @apply m-0;
  font-size: 12.5px;
  line-height: 1.5;
  color: var(--app-text-secondary);
}

.tool-body {
  @apply flex-1 min-h-0 flex flex-col;
}
</style>
