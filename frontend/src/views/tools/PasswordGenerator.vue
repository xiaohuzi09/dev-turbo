<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { ElMessage } from "element-plus";
import { Delete, DocumentCopy, Refresh, Star } from "@element-plus/icons-vue";
import ToolPage from "@/components/ToolPage.vue";
import { useClipboard } from "@/composables/useClipboard";
import {
  generatePassword,
  estimateStrength,
  poolSize,
  DEFAULT_PASSWORD_OPTIONS,
} from "@/utils/password";

const { copy } = useClipboard();

// ===== 选项 =====
const options = reactive({ ...DEFAULT_PASSWORD_OPTIONS });
const count = ref(5);
const list = ref<string[]>([]);
const copiedIndex = ref<number | null>(null);

// 长度上限 128，超出截断（与 utils 保持一致）
const length = computed(() => Math.min(options.length, 128));

// ===== 强度评估 =====
const strength = computed(() => estimateStrength(length.value, poolSize(options)));

// ===== 生成 =====
const generate = () => {
  const n = Math.min(Math.max(count.value, 1), 100);
  try {
    list.value = Array.from({ length: n }, () => generatePassword(options));
  } catch (e) {
    ElMessage.warning((e as Error).message);
    return;
  }
  copiedIndex.value = null;
};

// 最新一条（置顶大卡展示）
const latestOne = computed(() => list.value[0] || "");

const copyOne = (pwd: string, idx: number) => {
  if (!pwd) return;
  copy(pwd);
  copiedIndex.value = idx;
  setTimeout(() => {
    if (copiedIndex.value === idx) copiedIndex.value = null;
  }, 1200);
};

const clear = () => {
  list.value = [];
  copiedIndex.value = null;
};

// 选项变化时实时重新生成；数量通过按钮手动控制
watch(
  () => ({ ...options }),
  generate,
  { deep: true }
);

// 初始生成
generate();
</script>

<template>
  <ToolPage
    title="密码生成器"
    description="基于系统级安全随机源生成强密码，支持字符集与易混淆字符控制"
    icon="i-mdi-lock"
  >
    <!-- 选项区 -->
    <div class="options-card">
      <div class="length-row">
        <div class="opt-label-row">
          <span class="opt-label">长度</span>
          <span class="opt-value mono">{{ length }}</span>
        </div>
        <el-slider
          v-model="options.length"
          :min="4"
          :max="128"
          :step="1"
          show-stops
          :marks="{ 8: '8', 16: '16', 32: '32', 64: '64', 128: '128' }"
        />
      </div>

      <div class="switches-row">
        <div class="switch-item">
          <span class="opt-label">小写字母</span>
          <el-switch v-model="options.lowercase" />
        </div>
        <div class="switch-item">
          <span class="opt-label">大写字母</span>
          <el-switch v-model="options.uppercase" />
        </div>
        <div class="switch-item">
          <span class="opt-label">数字</span>
          <el-switch v-model="options.numbers" />
        </div>
        <div class="switch-item">
          <span class="opt-label">符号</span>
          <el-switch v-model="options.symbols" />
        </div>
        <div class="switch-item">
          <span class="opt-label">排除易混淆 (0O1lI)</span>
          <el-switch v-model="options.excludeAmbiguous" />
        </div>
      </div>

      <div class="action-row">
        <div class="count-group">
          <span class="opt-label">数量</span>
          <el-input-number v-model="count" :min="1" :max="100" />
        </div>

        <!-- 强度指示 -->
        <div class="strength">
          <div class="strength-bar">
            <div
              class="strength-fill"
              :style="{ width: `${(strength.level + 1) * 25}%`, backgroundColor: strength.color }"
            ></div>
          </div>
          <span class="strength-label" :style="{ color: strength.color }">
            {{ strength.label }} · {{ strength.bits }} bits
          </span>
        </div>

        <div class="spacer"></div>
        <el-button type="primary" :icon="Refresh" @click="generate">重新生成</el-button>
        <el-button :icon="Delete" text @click="clear">清空</el-button>
      </div>
    </div>

    <!-- 最新一条置顶大卡 -->
    <div v-if="latestOne" class="latest-card">
      <div class="latest-label">
        <el-icon><Star /></el-icon>
        <span>最新生成</span>
      </div>
      <code class="latest-value mono">{{ latestOne }}</code>
      <el-button size="small" :icon="DocumentCopy" @click="copyOne(latestOne, -1)">
        复制
      </el-button>
    </div>

    <!-- 列表 -->
    <div class="list-area">
      <el-empty v-if="list.length === 0" description="点击「重新生成」创建密码" />
      <div v-else class="list-scroll">
        <div
          v-for="(pwd, idx) in list"
          :key="idx"
          class="list-row"
          :class="{ copied: copiedIndex === idx }"
        >
          <span class="row-index">{{ idx + 1 }}</span>
          <code class="row-value mono">{{ pwd }}</code>
          <span v-if="copiedIndex === idx" class="copied-badge">已复制</span>
          <el-button
            text
            size="small"
            :icon="DocumentCopy"
            class="row-copy"
            @click="copyOne(pwd, idx)"
          />
        </div>
      </div>
    </div>
  </ToolPage>
</template>

<style scoped>
/* ===== 选项卡 ===== */
.options-card {
  @apply flex flex-col gap-4 mb-3 p-4 rounded-2xl flex-shrink-0;
  background-color: var(--app-surface);
  border: 1px solid var(--app-border);
}
.opt-label-row {
  @apply flex items-center justify-between mb-1;
}
.opt-label {
  @apply text-xs font-medium;
  color: var(--app-text-secondary);
}
.opt-value {
  @apply text-sm font-bold;
  color: var(--app-text-primary);
}

/* 长度滑杆 */
.length-row {
  @apply px-1;
}
.length-row :deep(.el-slider__marks-text) {
  font-size: 11px;
  color: var(--app-text-secondary);
}

/* 开关区 */
.switches-row {
  @apply flex flex-wrap gap-x-8 gap-y-2;
}
.switch-item {
  @apply flex items-center gap-2;
}

/* 操作行 */
.action-row {
  @apply flex items-center gap-4 flex-wrap;
}
.count-group {
  @apply flex items-center gap-2;
}
.spacer {
  flex: 1;
}

/* 强度指示 */
.strength {
  @apply flex items-center gap-2 flex-1 min-w-48;
}
.strength-bar {
  @apply flex-1 h-1.5 rounded-full overflow-hidden;
  background-color: var(--app-surface-secondary);
}
.strength-fill {
  height: 100%;
  border-radius: 999px;
  transition: width 0.25s cubic-bezier(0.4, 0, 0.2, 1), background-color 0.25s;
}
.strength-label {
  @apply text-xs font-semibold flex-shrink-0 min-w-24 text-right;
}

/* ===== 最新一条大卡 ===== */
.latest-card {
  @apply flex items-center gap-3 p-4 rounded-2xl mb-3 flex-shrink-0;
  background-color: var(--app-hero-bg);
  border: 1px solid var(--app-border);
  color: var(--app-hero-text);
}
.latest-label {
  @apply flex items-center gap-1.5 text-sm font-medium flex-shrink-0;
  color: var(--app-text-secondary);
}
.latest-value {
  @apply flex-1 text-lg font-bold tracking-tight break-all;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  letter-spacing: -0.01em;
}

/* ===== 列表 ===== */
.list-area {
  @apply flex-1 min-h-0 flex flex-col overflow-hidden;
}
.list-scroll {
  @apply flex-1 overflow-y-auto rounded-2xl p-2;
  background-color: var(--app-surface);
  border: 1px solid var(--app-border);
}
.list-row {
  @apply flex items-center gap-3 px-3 py-2 rounded-lg mb-0.5;
  transition: background-color 0.2s cubic-bezier(0.4, 0, 0.2, 1);
}
.list-row:hover {
  background-color: var(--app-surface-secondary);
}
.list-row.copied {
  background-color: rgba(16, 185, 129, 0.12);
}
.row-index {
  @apply w-7 text-right text-xs flex-shrink-0 font-medium;
  color: var(--app-text-secondary);
}
.row-value {
  @apply flex-1 text-sm break-all;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  color: var(--app-text-primary);
}
.copied-badge {
  @apply text-xs px-2 py-0.5 rounded-md font-medium flex-shrink-0;
  background-color: rgba(16, 185, 129, 0.12);
  color: #10b981;
}
.row-copy {
  flex-shrink: 0;
}
.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
}
</style>
