<script setup lang="ts">
import { ref, onUnmounted } from "vue";
import { CopyDocument, Check } from "@element-plus/icons-vue";
import { useClipboard } from "../composables/useClipboard";

const props = withDefaults(
  defineProps<{
    text: string;
    size?: "small" | "default" | "large";
    disabled?: boolean;
  }>(),
  {
    size: "small",
    disabled: false,
  }
);

const { copy } = useClipboard();
const copied = ref(false);
let resetTimer: ReturnType<typeof setTimeout> | null = null;

const handleCopy = async () => {
  if (props.disabled) return;
  const ok = await copy(props.text);
  if (!ok) return;
  copied.value = false;
  requestAnimationFrame(() => {
    copied.value = true;
  });
  if (resetTimer) clearTimeout(resetTimer);
  resetTimer = setTimeout(() => {
    copied.value = false;
  }, 1500);
};

onUnmounted(() => {
  if (resetTimer) clearTimeout(resetTimer);
});
</script>

<template>
  <el-button
    :size="size"
    :icon="copied ? Check : CopyDocument"
    :disabled="disabled || !text"
    class="copy-btn"
    :class="{ 'is-copied': copied }"
    @click="handleCopy"
  >
    <span v-if="copied">已复制</span>
    <slot v-else>复制</slot>
  </el-button>
</template>

<style scoped>
.copy-btn.is-copied {
  color: var(--app-success);
  border-color: color-mix(in srgb, var(--app-success) 35%, transparent);
}

.copy-btn.is-copied :deep(.el-icon) {
  animation: app-pop 280ms var(--app-ease-spring);
}
</style>
