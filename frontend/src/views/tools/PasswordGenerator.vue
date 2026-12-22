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
    <div class="pwd-tool">
      <!-- 选项面板 -->
      <div class="options-card">
        <div class="length-row">
          <div class="opt-label-row">
            <span class="opt-title">密码长度</span>
            <span class="length-badge mono">{{ length }}</span>
          </div>
          <el-slider
            v-model="options.length"
            :min="4"
            :max="128"
            :step="1"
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
            <el-input-number v-model="count" :min="1" :max="100" class="count-input" />
          </div>

          <div class="strength">
            <div class="strength-bar">
              <div
                class="strength-fill"
                :style="{ width: `${(strength.level + 1) * 25}%`, backgroundColor: strength.color }"
              ></div>
            </div>
            <span class="strength-label mono">{{ strength.label }} · {{ strength.bits }} bits</span>
          </div>

          <div class="spacer"></div>
          <div class="tool-bar-group">
            <el-button type="primary" :icon="Refresh" @click="generate">生成密码</el-button>
            <el-button text :icon="Delete" @click="clear">清空</el-button>
          </div>
        </div>
      </div>

      <!-- 最新一条 -->
      <div v-if="latestOne" class="hero-card latest-card">
        <div class="hero-card-head">
          <span class="hero-card-label">最新生成</span>
          <el-button size="small" :icon="DocumentCopy" @click="copyOne(latestOne, -1)">复制</el-button>
        </div>
        <code class="hero-card-value">{{ latestOne }}</code>
      </div>

      <!-- 列表 -->
      <div class="list-area panel">
        <div v-if="list.length === 0" class="empty-inside">
          <el-empty description="点击「生成密码」创建密码" :image-size="80" />
        </div>
        <div v-else class="list-scroll">
          <div
            v-for="(pwd, idx) in list"
            :key="idx"
            class="list-row"
            :class="{ copied: copiedIndex === idx }"
          >
            <span class="row-index mono">{{ idx + 1 }}</span>
            <code class="row-value mono">{{ pwd }}</code>
            <span v-if="copiedIndex === idx" class="copied-badge">已复制</span>
            <el-button text size="small" :icon="DocumentCopy" class="row-copy" @click="copyOne(pwd, idx)" />
          </div>
        </div>
      </div>
    </div>
  </ToolPage>
</template>

<style scoped>
.pwd-tool {
  @apply flex-1 min-h-0 flex flex-col;
}

.options-card {
  @apply flex flex-col gap-5 p-5 rounded-xl mb-4 flex-shrink-0;
  background-color: var(--app-surface);
  border: 1px solid var(--app-border);
}
.opt-label-row {
  @apply flex items-center justify-between mb-2;
}
.opt-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--app-text-primary);
}
.length-badge {
  font-size: 13px;
  font-weight: 600;
  padding: 2px 9px;
  border-radius: 6px;
  background-color: var(--app-primary-light-9);
  color: var(--app-text-primary);
}
.opt-label {
  font-size: 12.5px;
  color: var(--app-text-secondary);
  white-space: nowrap;
}
.length-row :deep(.el-slider) {
  padding-bottom: 4px;
}
.length-row :deep(.el-slider__marks-text) {
  font-size: 11px;
  color: var(--app-text-tertiary);
}

.switches-row {
  @apply flex flex-wrap;
  gap: 12px 28px;
}
.switch-item {
  @apply flex items-center gap-2;
}

.action-row {
  @apply flex items-center flex-wrap;
  gap: 12px 20px;
  padding-top: 16px;
  border-top: 1px solid var(--app-border-light);
}
.count-group {
  @apply flex items-center gap-2;
}
.count-input {
  width: 116px;
}
.strength {
  @apply flex items-center gap-2.5 flex-1;
  min-width: 180px;
}
.strength-bar {
  @apply flex-1 h-1.5 rounded-full overflow-hidden;
  background-color: var(--app-surface-hover);
  max-width: 180px;
}
.strength-fill {
  height: 100%;
  border-radius: 999px;
  transition: width var(--app-transition) var(--app-ease-out), background-color var(--app-transition-fast);
}
.strength-label {
  font-size: 11px;
  color: var(--app-text-secondary);
  white-space: nowrap;
}
.action-row .spacer {
  margin: 0;
}

.latest-card {
  margin-bottom: 12px;
}

.list-area {
  flex: 1;
  min-height: 0;
}
.empty-inside {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}
.list-scroll {
  @apply flex-1 overflow-y-auto;
}
.list-row {
  @apply flex items-center gap-3 px-4;
  min-height: 44px;
  border-bottom: 1px solid var(--app-border-light);
  transition: background-color var(--app-transition-fast);
}
.list-row:last-child {
  border-bottom: none;
}
.list-row:hover {
  background-color: var(--app-surface-secondary);
}
.row-index {
  @apply w-7 text-right text-xs flex-shrink-0;
  color: var(--app-text-tertiary);
}
.row-value {
  @apply flex-1 text-[13px] break-all;
  color: var(--app-text-primary);
}
.copied-badge {
  @apply text-[11px] font-medium flex-shrink-0;
  color: var(--app-success);
}
.row-copy {
  flex-shrink: 0;
}
</style>
