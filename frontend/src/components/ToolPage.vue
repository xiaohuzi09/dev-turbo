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
    <!-- 标题区：扁平化，用发丝线分隔 -->
    <header class="tool-header">
      <div class="tool-title-row">
        <span :class="iconClass" class="tool-icon"></span>
        <h2 class="tool-title">{{ title }}</h2>
      </div>
      <p v-if="description" class="tool-desc">{{ description }}</p>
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
  padding: 24px;
}

.tool-header {
  @apply flex-shrink-0 pb-4;
  border-bottom: 1px solid var(--app-border-light);
  margin-bottom: 20px;
}

.tool-title-row {
  @apply flex items-center gap-2.5;
}

.tool-icon {
  @apply flex-shrink-0 text-lg;
  color: var(--app-primary);
}

.tool-title {
  @apply m-0;
  font-size: 18px;
  font-weight: 600;
  letter-spacing: -0.01em;
  color: var(--app-text-primary);
}

.tool-desc {
  @apply m-0 mt-1;
  font-size: 13px;
  line-height: 1.5;
  color: var(--app-text-secondary);
}

.tool-body {
  @apply flex-1 min-h-0 flex flex-col;
}
</style>
