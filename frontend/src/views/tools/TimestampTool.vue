<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from "vue";
import { ElMessage } from "element-plus";
import ToolPage from "@/components/ToolPage.vue";
import CopyButton from "@/components/CopyButton.vue";

// ===== 时区 =====
interface TzOption {
  value: string;
  label: string;
}
const tzOptions: TzOption[] = [
  { value: "Local", label: "本地时区" },
  { value: "UTC", label: "UTC" },
  { value: "Asia/Shanghai", label: "中国 (UTC+8)" },
  { value: "Asia/Tokyo", label: "日本 (UTC+9)" },
  { value: "Asia/Singapore", label: "新加坡 (UTC+8)" },
  { value: "Asia/Kolkata", label: "印度 (UTC+5:30)" },
  { value: "Asia/Dubai", label: "迪拜 (UTC+4)" },
  { value: "Europe/London", label: "伦敦 (UTC+0)" },
  { value: "Europe/Paris", label: "巴黎 (UTC+1)" },
  { value: "Europe/Moscow", label: "莫斯科 (UTC+3)" },
  { value: "America/New_York", label: "纽约 (UTC-5)" },
  { value: "America/Los_Angeles", label: "洛杉矶 (UTC-8)" },
  { value: "America/Chicago", label: "芝加哥 (UTC-6)" },
  { value: "Australia/Sydney", label: "悉尼 (UTC+11)" },
];
const selectedTz = ref<string>("Local");

// 在指定时区下格式化 Date → YYYY-MM-DD HH:mm:ss
const formatInTz = (d: Date, tz: string): string => {
  const opts: Intl.DateTimeFormatOptions = {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hour12: false,
  };
  if (tz !== "Local") opts.timeZone = tz;
  const parts = new Intl.DateTimeFormat("en-CA", opts).formatToParts(d);
  const get = (t: string) => parts.find((p) => p.type === t)?.value || "";
  return `${get("year")}-${get("month")}-${get("day")} ${get("hour")}:${get(
    "minute"
  )}:${get("second")}`;
};

// 时区偏移文本 UTC+08:00
const tzOffsetLabel = computed(() => {
  const d = new Date();
  if (selectedTz.value === "UTC") return "UTC+00:00";
  try {
    const parts = new Intl.DateTimeFormat("en-US", {
      timeZone: selectedTz.value === "Local" ? undefined : selectedTz.value,
      timeZoneName: "shortOffset",
    }).formatToParts(d);
    const off = parts.find((p) => p.type === "timeZoneName")?.value || "";
    const m = off.match(/GMT([+-]\d{1,2})(?::(\d{2}))?/);
    if (m) {
      const h = parseInt(m[1], 10);
      const min = m[2] ? parseInt(m[2], 10) : 0;
      const sign = h >= 0 ? "+" : "-";
      return `UTC${sign}${String(Math.abs(h)).padStart(2, "0")}:${String(
        min
      ).padStart(2, "0")}`;
    }
    return off;
  } catch {
    return "";
  }
});

const relativeTime = (ms: number): string => {
  const diff = ms - Date.now();
  const abs = Math.abs(diff);
  const sign = diff >= 0 ? "后" : "前";
  const units: [number, string][] = [
    [1000, "秒"],
    [60 * 1000, "分钟"],
    [60 * 60 * 1000, "小时"],
    [24 * 60 * 60 * 1000, "天"],
  ];
  let unit = units[0];
  for (const u of units) if (abs >= u[0]) unit = u;
  return `${Math.floor(abs / unit[0])} ${unit[1]}${sign}`;
};

// ===== 实时时钟 =====
const now = ref(Date.now());
let timer: ReturnType<typeof setInterval> | null = null;
const nowDisplay = computed(() => {
  const d = new Date(now.value);
  return {
    full: formatInTz(d, selectedTz.value),
    s: Math.floor(now.value / 1000),
    ms: now.value,
  };
});

// ===== 输入模式：时间戳 / 日期 =====
type Mode = "ts" | "date";
type TsUnit = "s" | "ms";
const mode = ref<Mode>("ts");
const tsInput = ref<string>("");
const tsUnit = ref<TsUnit>("s");
const dateInput = ref<string>("");

// 解析后的时间戳（毫秒），null 表示无有效输入
const parsedMs = computed<number | null>(() => {
  if (mode.value === "ts") {
    const raw = tsInput.value.trim();
    if (!raw) return null;
    const n = Number(raw);
    if (Number.isNaN(n)) return null;
    return tsUnit.value === "ms" ? n : n * 1000;
  }
  // date 模式
  if (!dateInput.value) return null;
  const d = new Date(dateInput.value);
  if (Number.isNaN(d.getTime())) return null;
  return d.getTime();
});

// 综合结果（基于 parsedMs）
const result = computed(() => {
  const ms = parsedMs.value;
  if (ms === null) return null;
  const d = new Date(ms);
  return {
    local: formatInTz(d, selectedTz.value),
    utc: formatInTz(d, "UTC"),
    iso: d.toISOString(),
    relative: relativeTime(ms),
    week: new Intl.DateTimeFormat("zh-CN", {
      weekday: "long",
      timeZone: selectedTz.value === "Local" ? undefined : selectedTz.value,
    }).format(d),
    s: Math.floor(ms / 1000),
    ms,
  };
});

const clearAll = () => {
  tsInput.value = "";
  dateInput.value = "";
};

const useCurrent = () => {
  mode.value = "ts";
  tsUnit.value = "s";
  tsInput.value = String(nowDisplay.value.s);
};

onMounted(() => {
  timer = setInterval(() => (now.value = Date.now()), 1000);
  // 默认填入当前时间戳，让用户一进来就有结果参考
  tsInput.value = String(nowDisplay.value.s);
});
onUnmounted(() => {
  if (timer) clearInterval(timer);
});
</script>

<template>
<ToolPage
    title="时间戳转换"
    description="输入时间戳或日期，展示所有格式（支持秒 / 毫秒切换）"
    icon="i-mdi-clock-outline"
  >
    <!-- 顶部当前时间 + 时区 -->
    <div class="topbar">
      <div class="now-card">
        <div class="now-icon">
          <span class="i-mdi-clock-outline"></span>
        </div>
        <div class="now-info">
          <div class="now-full mono">{{ nowDisplay.full }}</div>
          <div class="now-sub">
            <span class="tz-badge mono">{{ tzOffsetLabel }}</span>
            <span class="now-ts mono">秒 {{ nowDisplay.s }}</span>
            <CopyButton :text="String(nowDisplay.s)" size="small" />
            <span class="now-ts mono">毫秒 {{ nowDisplay.ms }}</span>
            <CopyButton :text="String(nowDisplay.ms)" size="small" />
          </div>
        </div>
      </div>
      <el-select v-model="selectedTz" class="tz-select">
        <template #prefix>
          <span class="i-mdi-earth"></span>
        </template>
        <el-option v-for="tz in tzOptions" :key="tz.value" :label="tz.label" :value="tz.value" />
      </el-select>
    </div>

    <!-- 输入区 -->
    <div class="input-card">
      <div class="input-header">
        <div class="seg-bar">
          <button class="seg-item" :class="{ active: mode === 'ts' }" @click="mode = 'ts'">时间戳</button>
          <button class="seg-item" :class="{ active: mode === 'date' }" @click="mode = 'date'">日期时间</button>
        </div>
        <div class="tool-bar-group">
          <el-button text size="small" @click="useCurrent">取当前时间</el-button>
          <el-button text size="small" @click="clearAll">清空</el-button>
        </div>
      </div>

      <el-input
        v-if="mode === 'ts'"
        v-model="tsInput"
        placeholder="输入数字时间戳，如 1700000000 或 1700000000000"
        clearable
        class="main-input mono-input"
      />
      <el-date-picker
        v-else
        v-model="dateInput"
        type="datetime"
        placeholder="选择或输入日期时间"
        format="YYYY-MM-DD HH:mm:ss"
        value-format="YYYY-MM-DDTHH:mm:ss"
        class="main-input date-picker"
      />

      <div v-if="mode === 'ts'" class="unit-row">
        <span class="tool-label">单位</span>
        <el-radio-group v-model="tsUnit" size="small">
          <el-radio-button label="s">秒</el-radio-button>
          <el-radio-button label="ms">毫秒</el-radio-button>
        </el-radio-group>
      </div>
    </div>

    <!-- 结果区 -->
    <div class="result-section">
      <template v-if="result">
        <div class="hero-card">
          <div class="hero-card-head">
            <span class="hero-card-label">
              <span class="i-mdi-calendar-clock"></span>
              本地时间（{{ tzOffsetLabel }}）
            </span>
            <CopyButton :text="result.local" size="small" />
          </div>
          <div class="hero-card-value">{{ result.local }}</div>
          <div class="hero-card-meta">{{ result.week }} · {{ result.relative }}</div>
        </div>

        <div class="rows-card result-list">
          <div class="data-row">
            <span class="data-label">UTC 时间</span>
            <span class="data-value">{{ result.utc }}</span>
            <CopyButton :text="result.utc" size="small" />
          </div>
          <div class="data-row">
            <span class="data-label">ISO 8601</span>
            <span class="data-value">{{ result.iso }}</span>
            <CopyButton :text="result.iso" size="small" />
          </div>
          <div class="data-row">
            <span class="data-label">时间戳（秒）</span>
            <span class="data-value">{{ result.s }}</span>
            <CopyButton :text="String(result.s)" size="small" />
          </div>
          <div class="data-row">
            <span class="data-label">时间戳（毫秒）</span>
            <span class="data-value">{{ result.ms }}</span>
            <CopyButton :text="String(result.ms)" size="small" />
          </div>
        </div>
      </template>

      <div v-else class="empty-state result-empty">
        <span class="i-mdi-clock-time-four-outline"></span>
        <p>在上方输入时间戳或日期，结果会显示在这里</p>
      </div>
    </div>
  </ToolPage>
</template>

<style scoped>
.topbar {
  @apply flex items-center gap-3 mb-4 flex-shrink-0;
}
.now-card {
  @apply flex items-center gap-3 px-4 py-3 rounded-xl flex-1 min-w-0;
  background-color: var(--app-surface);
  border: 1px solid var(--app-border);
}
.now-icon {
  @apply w-9 h-9 rounded-[10px] flex items-center justify-center text-lg flex-shrink-0;
  background-color: var(--app-surface-secondary);
  border: 1px solid var(--app-border-light);
  color: var(--app-text-primary);
}
.now-info {
  @apply flex flex-col gap-1 min-w-0;
}
.now-full {
  font-size: 16px;
  font-weight: 600;
  color: var(--app-text-primary);
  letter-spacing: -0.01em;
}
.now-sub {
  @apply flex items-center flex-wrap;
  gap: 6px;
}
.tz-badge {
  font-size: 11px;
  padding: 1px 6px;
  border-radius: 4px;
  background-color: var(--app-surface-secondary);
  color: var(--app-text-secondary);
  margin-right: 4px;
}
.now-ts {
  font-size: 12px;
  color: var(--app-text-secondary);
}
.tz-select {
  width: 200px;
  flex-shrink: 0;
}

.input-card {
  @apply p-4 rounded-xl mb-4 flex-shrink-0;
  background-color: var(--app-surface);
  border: 1px solid var(--app-border);
}
.input-header {
  @apply flex items-center justify-between gap-3 mb-3 flex-wrap;
}
.main-input {
  width: 100%;
}
.unit-row {
  @apply flex items-center gap-2 mt-3;
}

.result-section {
  @apply flex-1 min-h-0 overflow-y-auto flex flex-col gap-3;
}
.result-list {
  flex-shrink: 0;
}
.result-empty {
  min-height: 180px;
}
.result-empty p {
  margin: 0;
}
</style>
