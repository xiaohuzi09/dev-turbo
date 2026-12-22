<script setup lang="ts">
import { ref, computed, watch } from "vue";
import { ElMessage } from "element-plus";
import { Delete, Search } from "@element-plus/icons-vue";
import ToolPage from "@/components/ToolPage.vue";
import { useClipboard } from "@/composables/useClipboard";
import { escapeHtml } from "@/utils";

const { copy } = useClipboard();

// ===== 正则输入 =====
const pattern = ref<string>("");
const testText = ref<string>("");
const replaceTemplate = ref<string>("");
const errorMsg = ref<string>("");
const showReplace = ref(false);

// flag 多选按钮组
const flagOptions = [
  { value: "g", label: "g", desc: "全局" },
  { value: "i", label: "i", desc: "忽略大小写" },
  { value: "m", label: "m", desc: "多行" },
  { value: "s", label: "s", desc: ". 匹配换行" },
  { value: "u", label: "u", desc: "Unicode" },
];
const enabledFlags = ref<string[]>(["g"]);

const toggleFlag = (f: string) => {
  const idx = enabledFlags.value.indexOf(f);
  if (idx >= 0) enabledFlags.value.splice(idx, 1);
  else enabledFlags.value.push(f);
};

const currentFlags = computed(() => enabledFlags.value.join(""));

// ===== 常用正则预设 =====
interface Preset {
  name: string;
  pattern: string;
  flags: string[];
  sample: string;
  desc: string;
}
const presets: Preset[] = [
  {
    name: "邮箱",
    pattern: "[\\w.+-]+@[\\w-]+\\.[\\w.-]+",
    flags: ["g", "i"],
    sample: "联系我：test@example.com 或 admin@dev-turbo.io",
    desc: "匹配邮箱地址",
  },
  {
    name: "手机号",
    pattern: "1[3-9]\\d{9}",
    flags: ["g"],
    sample: "电话：13812345678，备用：15987654321",
    desc: "匹配中国大陆手机号",
  },
  {
    name: "URL",
    pattern: "https?://[\\w.-]+(?:/[\\w./?%&=-]*)?",
    flags: ["g", "i"],
    sample: "访问 https://example.com 或 http://test.io/path?a=1 获取详情",
    desc: "匹配 http/https URL",
  },
  {
    name: "IPv4",
    pattern: "\\b(?:\\d{1,3}\\.){3}\\d{1,3}\\b",
    flags: ["g"],
    sample: "服务器 192.168.1.1 和 10.0.0.255 可用，127.0.0.1 是本机",
    desc: "匹配 IPv4 地址",
  },
  {
    name: "身份证",
    pattern: "[1-9]\\d{5}(?:19|20)\\d{2}(?:0[1-9]|1[0-2])(?:0[1-9]|[12]\\d|3[01])\\d{3}[\\dXx]",
    flags: ["g"],
    sample: "身份证号：110101199001011234",
    desc: "匹配 18 位身份证",
  },
  {
    name: "数字",
    pattern: "-?\\d+(?:\\.\\d+)?",
    flags: ["g"],
    sample: "价格 12.5 元，数量 -3，总计 100",
    desc: "匹配整数和小数",
  },
  {
    name: "中文字符",
    pattern: "[\\u4e00-\\u9fa5]+",
    flags: ["g"],
    sample: "Hello 世界，this is 测试 text",
    desc: "匹配中文",
  },
  {
    name: "日期",
    pattern: "(\\d{4})-(\\d{2})-(\\d{2})",
    flags: ["g"],
    sample: "日期：2024-01-15 和 2024-12-31",
    desc: "匹配 YYYY-MM-DD",
  },
];

const applyPreset = (p: Preset) => {
  pattern.value = p.pattern;
  enabledFlags.value = [...p.flags];
  if (!testText.value) testText.value = p.sample;
  ElMessage.success(`已应用「${p.name}」预设`);
};

// ===== 匹配执行 =====
interface GroupInfo {
  name?: string;
  value: string;
}
interface MatchInfo {
  match: string;
  index: number;
  end: number;
  groups: GroupInfo[];
}

const matches = ref<MatchInfo[]>([]);
const elapsed = ref(0); // 耗时 ms

const run = () => {
  errorMsg.value = "";
  matches.value = [];

  if (!pattern.value || !testText.value) return;

  const t0 = performance.now();
  try {
    const re = new RegExp(pattern.value, currentFlags.value);
    const found: MatchInfo[] = [];
    const global = currentFlags.value.includes("g");

    if (global) {
      let m: RegExpExecArray | null;
      let safety = 0;
      while ((m = re.exec(testText.value)) !== null && safety < 10000) {
        found.push(buildMatch(m));
        if (m[0] === "") re.lastIndex++; // 防零宽死循环
        safety++;
      }
    } else {
      const m = re.exec(testText.value);
      if (m) found.push(buildMatch(m));
    }
    matches.value = found;
  } catch (e: any) {
    errorMsg.value = e.message;
  }
  elapsed.value = performance.now() - t0;
};

// 从 RegExpExecArray 构造 MatchInfo（含命名捕获组）
const buildMatch = (m: RegExpExecArray): MatchInfo => {
  const groups: GroupInfo[] = [];

  // 索引捕获组
  for (let i = 1; i < m.length; i++) {
    groups.push({ value: m[i] ?? "" });
  }

  // 命名捕获组：通过 indices 映射到对应索引位置，避免重复列出
  const indices = (m as any).indices as [number, number][] | undefined;
  const groupIndices = (m as any).indices?.groups as
    | Record<string, [number, number]>
    | undefined;
  const named = m.groups || {};

  if (groupIndices && indices) {
    for (const [name, range] of Object.entries(groupIndices)) {
      const matchedIdx = indices.findIndex(
        (r, idx) => idx > 0 && r && r[0] === range[0] && r[1] === range[1]
      );
      if (matchedIdx >= 1 && matchedIdx - 1 < groups.length) {
        groups[matchedIdx - 1].name = name;
      } else {
        groups.push({ name, value: named[name] ?? "" });
      }
    }
  } else {
    // 降级：无 indices 支持时直接追加命名组
    for (const [name, value] of Object.entries(named)) {
      groups.push({ name, value: value ?? "" });
    }
  }

  return {
    match: m[0],
    index: m.index,
    end: m.index + m[0].length,
    groups,
  };
};

// 替换结果
const replaceResult = computed(() => {
  if (!pattern.value || !testText.value || !replaceTemplate.value) return "";
  try {
    const re = new RegExp(pattern.value, currentFlags.value);
    return testText.value.replace(re, replaceTemplate.value);
  } catch {
    return "";
  }
});

// 高亮 HTML：先对原文分段转义，再插入 mark，避免 HTML 转义导致索引偏移
const highlightedHtml = computed(() => {
  const text = testText.value;
  if (!text || matches.value.length === 0) {
    return escapeHtml(text);
  }
  const sorted = [...matches.value].sort((a, b) => a.index - b.index);
  let html = "";
  let last = 0;
  for (const m of sorted) {
    html += escapeHtml(text.slice(last, m.index));
    html += `<mark class="mk">${escapeHtml(m.match)}</mark>`;
    last = m.end;
  }
  html += escapeHtml(text.slice(last));
  return html;
});

const clearAll = () => {
  pattern.value = "";
  testText.value = "";
  replaceTemplate.value = "";
  matches.value = [];
  errorMsg.value = "";
};

// 防抖执行
let timer: ReturnType<typeof setTimeout> | null = null;
watch([pattern, testText, enabledFlags], () => {
  if (timer) clearTimeout(timer);
  timer = setTimeout(run, 200);
});

const selectedMatch = ref<number | null>(null);
</script>

<template>
<ToolPage
    title="正则表达式测试"
    description="实时匹配高亮、捕获组查看、替换测试，附常用正则预设"
    icon="i-mdi-regex"
  >
    <div class="regex-wrap">
      <!-- 正则输入面板 -->
      <div class="panel regex-panel">
        <div class="regex-body">
          <div class="regex-row">
            <span class="regex-slash">/</span>
            <el-input
              v-model="pattern"
              placeholder="输入正则表达式，例如 \d+"
              class="regex-input mono-input"
              :class="{ invalid: errorMsg }"
            />
            <span class="regex-slash">/</span>
            <span class="flags-badge mono">{{ currentFlags || "无" }}</span>
          </div>

          <div class="flags-row">
            <span class="tool-label">标志</span>
            <div class="flags-chips">
              <button
                v-for="f in flagOptions"
                :key="f.value"
                class="chip"
                :class="{ active: enabledFlags.includes(f.value) }"
                @click="toggleFlag(f.value)"
                :title="f.desc"
              >
                <span class="flag-letter mono">{{ f.label }}</span>
                <span class="flag-desc">{{ f.desc }}</span>
              </button>
            </div>
          </div>

          <div v-if="errorMsg" class="error-tip">
            <span class="i-mdi-alert-circle-outline"></span>
            <span>{{ errorMsg }}</span>
          </div>
        </div>
      </div>

      <!-- 常用预设 -->
      <div class="presets-row">
        <span class="tool-label">常用</span>
        <div class="presets-chips">
          <button
            v-for="p in presets"
            :key="p.name"
            class="chip"
            :title="p.desc"
            @click="applyPreset(p)"
          >
            {{ p.name }}
          </button>
        </div>
      </div>

      <!-- 测试文本 -->
      <div class="panel editor-panel">
        <div class="panel-head">
          <span class="panel-title">测试文本</span>
          <div class="panel-actions">
            <span v-if="matches.length" class="stat-chip ok"><b>{{ matches.length }}</b> 处匹配</span>
            <span v-if="elapsed" class="stat-chip">{{ elapsed.toFixed(2) }} ms</span>
            <el-button text size="small" @click="showReplace = !showReplace">
              {{ showReplace ? "隐藏替换" : "替换测试" }}
            </el-button>
            <el-button text size="small" :icon="Delete" @click="clearAll">清空</el-button>
          </div>
        </div>
        <div class="editor-body">
          <textarea
            v-model="testText"
            class="editor-input mono"
            placeholder="粘贴要匹配的文本..."
            spellcheck="false"
          ></textarea>
          <div class="editor-highlight mono" v-html="highlightedHtml || '&nbsp;'"></div>
        </div>
      </div>

      <!-- 替换测试 -->
      <transition name="expand">
        <div v-if="showReplace" class="replace-card panel">
          <div class="panel-head">
            <span class="panel-title">替换测试</span>
            <span class="replace-hint">支持 $1、$2 捕获组引用、$& 整体匹配</span>
          </div>
          <div class="replace-body">
            <el-input v-model="replaceTemplate" placeholder="替换模板，例如 $1-$2-$3" class="mono-input" />
            <div v-if="replaceResult" class="replace-result">
              <div class="result-label">替换结果</div>
              <div class="result-value mono">{{ replaceResult }}</div>
              <el-button text size="small" @click="copy(replaceResult)">复制</el-button>
            </div>
          </div>
        </div>
      </transition>

      <!-- 匹配详情 -->
      <div v-if="matches.length" class="match-panel panel">
        <div class="panel-head">
          <span class="panel-title">匹配详情</span>
          <span class="match-hint">点击任意匹配项复制</span>
        </div>
        <div class="match-list">
          <div
            v-for="(m, i) in matches"
            :key="i"
            class="match-item"
            :class="{ selected: selectedMatch === i }"
            @click="selectedMatch = selectedMatch === i ? null : i; copy(m.match)"
          >
            <span class="match-no mono">#{{ i + 1 }}</span>
            <div class="match-content">
              <code class="match-text mono">{{ m.match || "(零宽匹配)" }}</code>
              <div class="match-meta">
                <span>位置 {{ m.index }}-{{ m.end }}</span>
                <span v-if="m.groups.length" class="groups">
                  <span v-for="(g, gi) in m.groups" :key="gi" class="group-chip mono">
                    <template v-if="g.name">${{ g.name }}=</template>
                    <template v-else>${{ gi + 1 }}=</template>{{ g.value || "(空)" }}
                  </span>
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </ToolPage>
</template>

<style scoped>
.regex-wrap {
  @apply flex-1 min-h-0 flex flex-col gap-3 overflow-y-auto;
}

.regex-panel {
  flex-shrink: 0;
}
.regex-body {
  @apply p-4 flex flex-col gap-3;
}
.regex-row {
  @apply flex items-center gap-2.5;
}
.regex-slash {
  font-family: var(--app-font-mono);
  font-size: 18px;
  color: var(--app-text-tertiary);
}
.regex-input {
  flex: 1;
}
.regex-input.invalid :deep(.el-input__wrapper) {
  box-shadow: 0 0 0 1px var(--app-danger) inset;
}
.flags-badge {
  @apply text-xs text-center flex-shrink-0 rounded-md px-2.5 py-1;
  min-width: 40px;
  background-color: var(--app-surface-secondary);
  border: 1px solid var(--app-border-light);
  color: var(--app-text-secondary);
}

.flags-row {
  @apply flex items-center gap-3 flex-wrap;
}
.flags-chips {
  @apply flex items-center gap-2 flex-wrap;
}
.flag-letter {
  font-size: 12px;
  font-weight: 600;
}
.flag-desc {
  font-size: 12px;
}

.error-tip {
  @apply flex items-center gap-1.5 text-xs px-2.5 py-1.5 rounded-md;
  background-color: var(--el-color-danger-light-9);
  color: var(--app-danger);
}

.presets-row {
  @apply flex items-center gap-3 flex-wrap flex-shrink-0;
}
.presets-chips {
  @apply flex items-center gap-2 flex-wrap;
}

.editor-panel {
  flex: 1;
  min-height: 160px;
}
.editor-body {
  @apply relative flex-1 min-h-[120px] overflow-hidden;
  background-color: var(--app-surface);
}
.editor-input,
.editor-highlight {
  @apply absolute inset-0 m-0 p-3.5 overflow-auto;
  font-family: var(--app-font-mono);
  font-size: 13px;
  line-height: 1.65;
  white-space: pre-wrap;
  word-break: break-all;
  border: none;
  outline: none;
  resize: none;
}
.editor-input {
  color: transparent;
  caret-color: var(--app-text-primary);
  background: transparent;
  z-index: 2;
  user-select: text;
  -webkit-user-select: text;
}
.editor-highlight {
  color: var(--app-text-primary);
  z-index: 1;
  pointer-events: none;
}
.editor-highlight :deep(.mk) {
  background-color: color-mix(in srgb, var(--app-primary) 12%, transparent);
  border-radius: 3px;
  box-shadow: 0 0 0 1px color-mix(in srgb, var(--app-primary) 20%, transparent);
}

.replace-card,
.match-panel {
  flex-shrink: 0;
}
.replace-body {
  @apply p-3.5 flex flex-col gap-3;
}
.replace-hint,
.match-hint {
  font-size: 12px;
  font-weight: 400;
  color: var(--app-text-tertiary);
}
.replace-result {
  @apply flex items-center gap-3 px-3 py-2 rounded-lg;
  background-color: var(--app-surface-secondary);
  border: 1px solid var(--app-border-light);
}
.result-label {
  font-size: 12px;
  color: var(--app-text-secondary);
}
.result-value {
  @apply flex-1 text-[13px] break-all;
  color: var(--app-text-primary);
}

.match-panel {
  max-height: 220px;
}
.match-list {
  overflow-y: auto;
}
.match-item {
  @apply flex items-start gap-3 px-4 py-2.5 cursor-pointer;
  border-bottom: 1px solid var(--app-border-light);
  transition: background-color var(--app-transition-fast);
}
.match-item:last-child {
  border-bottom: none;
}
.match-item:hover,
.match-item.selected {
  background-color: var(--app-surface-secondary);
}
.match-no {
  width: 32px;
  flex-shrink: 0;
  font-size: 11px;
  font-weight: 600;
  color: var(--app-text-tertiary);
  padding-top: 2px;
}
.match-content {
  @apply flex-1 min-w-0;
}
.match-text {
  @apply text-[13px] break-all block;
  color: var(--app-text-primary);
}
.match-meta {
  @apply flex items-center gap-2 flex-wrap mt-1 text-[11px];
  color: var(--app-text-tertiary);
}
.groups {
  @apply inline-flex gap-1 flex-wrap;
}
.group-chip {
  @apply px-1.5 rounded text-[11px];
  background-color: var(--app-primary-light-9);
  color: var(--app-text-secondary);
}
</style>
