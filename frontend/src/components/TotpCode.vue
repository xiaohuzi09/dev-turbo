<script setup lang="ts">
import { ref, computed, watch, onMounted, onBeforeUnmount } from "vue";
import * as TotpService from "../../bindings/github.com/xiaohuzi09/dev-turbo/service/totpservice";
import { getErrorMessage } from "../utils";
import { useClipboard } from "../composables/useClipboard";
import type { TotpValue } from "../types/key";

const props = withDefaults(
  defineProps<{
    value: TotpValue | null;
    size?: "sm" | "lg";
    showCopy?: boolean;
  }>(),
  {
    size: "sm",
    showCopy: false,
  }
);

// 当前验证码状态
const code = ref("");
const period = ref(30);
const remaining = ref(0);
const error = ref("");
const windowExpiresAt = ref(0); // 当前时间窗口结束时间戳（ms）
let fetching = false;
let timer: ReturnType<typeof setInterval> | null = null;

const { copy } = useClipboard();

// 分组显示：123 456 / 1234 5678
const formattedCode = computed(() => {
  if (!code.value) return "";
  const mid = Math.ceil(code.value.length / 2);
  return `${code.value.slice(0, mid)} ${code.value.slice(mid)}`;
});

// 倒计时环进度（0~1）
const progress = computed(() =>
  period.value > 0 ? remaining.value / period.value : 0
);

// 剩余秒数少于 1/5 时提示即将刷新
const expiring = computed(() => remaining.value <= Math.max(1, period.value / 5));

const fetchCode = async () => {
  const v = props.value;
  if (!v?.secret) {
    code.value = "";
    error.value = "";
    return;
  }
  if (fetching) return;
  fetching = true;
  try {
    const result = await TotpService.GenerateTotp({
      secret: v.secret,
      digits: v.digits || 6,
      period: v.period || 30,
      algorithm: v.algorithm || "SHA1",
      issuer: v.issuer || "",
      account: v.account || "",
    });
    if (!result) return;
    code.value = result.code;
    period.value = result.period;
    remaining.value = result.remainingSeconds;
    windowExpiresAt.value = Date.now() + result.remainingSeconds * 1000;
    error.value = "";
  } catch (e) {
    code.value = "";
    error.value = getErrorMessage(e);
  } finally {
    fetching = false;
  }
};

const tick = () => {
  if (!windowExpiresAt.value) return;
  const left = Math.ceil((windowExpiresAt.value - Date.now()) / 1000);
  if (left <= 0) {
    // 进入新时间窗口，重新生成
    fetchCode();
  } else {
    remaining.value = left;
  }
};

watch(
  () => props.value,
  () => {
    code.value = "";
    windowExpiresAt.value = 0;
    fetchCode();
  },
  { deep: true }
);

onMounted(() => {
  fetchCode();
  timer = setInterval(tick, 300);
});

onBeforeUnmount(() => {
  if (timer) clearInterval(timer);
});
</script>

<template>
  <span class="totp-code" :class="[`size-${size}`, { error: !!error }]" @click.stop>
    <template v-if="error">
      <span class="error-text">密钥无效</span>
    </template>
    <template v-else-if="code">
      <span class="code mono">{{ formattedCode }}</span>
      <svg
        class="ring"
        :class="{ expiring }"
        viewBox="0 0 36 36"
        :width="size === 'lg' ? 28 : 16"
        :height="size === 'lg' ? 28 : 16"
      >
        <circle class="ring-bg" cx="18" cy="18" r="15.5" />
        <circle
          class="ring-value"
          cx="18"
          cy="18"
          r="15.5"
          :stroke-dasharray="`${progress * 97.4} 97.4`"
        />
      </svg>
      <span v-if="showCopy" class="copy-btn" title="复制验证码" @click="copy(code)">
        <span class="i-mdi-content-copy"></span>
      </span>
    </template>
    <template v-else>
      <span class="loading-text">生成中…</span>
    </template>
  </span>
</template>

<style scoped>
.totp-code {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
.code {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: var(--app-text-primary);
  white-space: nowrap;
}
.size-sm .code {
  font-size: 14px;
}
.size-lg .code {
  font-size: 28px;
  letter-spacing: 0.12em;
}

/* 倒计时环 */
.ring {
  transform: rotate(-90deg);
  flex-shrink: 0;
}
.ring circle {
  fill: none;
  stroke-width: 4;
}
.ring-bg {
  stroke: var(--app-border);
}
.ring-value {
  stroke: var(--el-color-primary);
  stroke-linecap: round;
  transition: stroke-dasharray 0.3s linear, stroke 0.3s;
}
.ring.expiring .ring-value {
  stroke: var(--el-color-danger);
}

.copy-btn {
  @apply w-7 h-7 rounded-lg flex items-center justify-center cursor-pointer;
  font-size: 15px;
  color: var(--app-text-secondary);
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
}
.copy-btn:hover {
  background-color: var(--el-color-primary-light-9);
  color: var(--el-color-primary);
}

.error-text {
  @apply text-xs;
  color: var(--el-color-danger);
}
.loading-text {
  @apply text-xs;
  color: var(--app-text-secondary);
  opacity: 0.7;
}
</style>
