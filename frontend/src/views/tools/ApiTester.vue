<script setup lang="ts">
import { ref, computed, onMounted } from "vue";
import { ElMessage } from "element-plus";
import ToolPage from "@/components/ToolPage.vue";
import { useClipboard } from "@/composables/useClipboard";
import { escapeHtml, highlightJson, formatSize, getErrorMessage } from "@/utils";

const { copy } = useClipboard();

// ===== 请求配置 =====
type Method = "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
const methods: { value: Method; color: string }[] = [
  { value: "GET", color: "#10b981" },
  { value: "POST", color: "#0a84ff" },
  { value: "PUT", color: "#f59e0b" },
  { value: "PATCH", color: "#a855f7" },
  { value: "DELETE", color: "#ef4444" },
];

const method = ref<Method>("GET");
const url = ref<string>("https://httpbin.org/get");
const methodColor = computed(
  () => methods.find((m) => m.value === method.value)?.color || "#333"
);

// 当前激活的左侧 Tab
type ReqTab = "headers" | "body" | "history";
const activeTab = ref<ReqTab>("headers");

// Headers
interface KV {
  key: string;
  value: string;
  enabled: boolean;
}
const headers = ref<KV[]>([
  { key: "Content-Type", value: "application/json", enabled: true },
  { key: "", value: "", enabled: true },
]);
const addHeader = () => headers.value.push({ key: "", value: "", enabled: true });
const removeHeader = (i: number) => headers.value.splice(i, 1);
const enabledHeaderCount = computed(
  () => headers.value.filter((h) => h.enabled && h.key.trim()).length
);

// Body
type BodyType = "none" | "json" | "form" | "text";
const bodyType = ref<BodyType>("json");
const jsonBody = ref<string>('{"key": "value"}');
const rawBody = ref<string>("");
const formBody = ref<KV[]>([{ key: "", value: "", enabled: true }]);
const addFormRow = () => formBody.value.push({ key: "", value: "", enabled: true });
const removeFormRow = (i: number) => formBody.value.splice(i, 1);

const hasBody = computed(
  () => method.value !== "GET" && method.value !== "DELETE" && bodyType.value !== "none"
);

// 大小写不敏感的请求头查找
const hasHeader = (name: string): boolean =>
  headers.value.some(
    (h) => h.enabled && h.key.trim().toLowerCase() === name.toLowerCase()
  );

// 状态
const loading = ref(false);
interface ResponseData {
  status: number;
  statusText: string;
  headers: Record<string, string>;
  body: string;
  time: number;
  size: number;
  ok: boolean;
}
const response = ref<ResponseData | null>(null);
const responseBodyTab = ref<"preview" | "raw" | "headers">("preview");

// 预设
interface Preset {
  name: string;
  method: Method;
  url: string;
}
const presets: Preset[] = [
  { name: "GET 测试", method: "GET", url: "https://httpbin.org/get" },
  { name: "POST 测试", method: "POST", url: "https://httpbin.org/post" },
  { name: "随机用户", method: "GET", url: "https://api.randomuser.me/" },
  { name: "随机笑话", method: "GET", url: "https://official-joke-api.appspot.com/random_joke" },
  { name: "比特币价格", method: "GET", url: "https://api.coindesk.com/v1/bpi/currentprice.json" },
];
const applyPreset = (p: Preset) => {
  method.value = p.method;
  url.value = p.url;
  // POST 自动切到 Body tab
  activeTab.value = p.method === "GET" ? "headers" : "body";
};

// 发送
const send = async () => {
  if (!url.value.trim()) {
    ElMessage.warning("请输入 URL");
    return;
  }
  if (!/^https?:\/\//i.test(url.value.trim())) {
    ElMessage.warning("URL 需以 http:// 或 https:// 开头");
    return;
  }

  loading.value = true;
  response.value = null;
  const t0 = performance.now();

  const controller = new AbortController();
  const timeoutId = setTimeout(() => controller.abort(), 30000);

  try {
    const reqHeaders: Record<string, string> = {};
    for (const h of headers.value) {
      if (h.enabled && h.key.trim()) reqHeaders[h.key.trim()] = h.value;
    }

    const reqInit: RequestInit = {
      method: method.value,
      headers: reqHeaders,
      signal: controller.signal,
    };

    if (hasBody.value) {
      if (bodyType.value === "json") {
        try {
          JSON.parse(jsonBody.value);
        } catch {
          clearTimeout(timeoutId);
          ElMessage.error("JSON Body 格式错误");
          loading.value = false;
          return;
        }
        reqInit.body = jsonBody.value;
        if (!hasHeader("content-type"))
          reqHeaders["Content-Type"] = "application/json";
      } else if (bodyType.value === "form") {
        const params = new URLSearchParams();
        for (const f of formBody.value) {
          if (f.enabled && f.key.trim()) params.append(f.key.trim(), f.value);
        }
        reqInit.body = params.toString();
        reqHeaders["Content-Type"] = "application/x-www-form-urlencoded";
      } else if (bodyType.value === "text") {
        reqInit.body = rawBody.value;
        if (!hasHeader("content-type"))
          reqHeaders["Content-Type"] = "text/plain";
      }
    }

    const res = await fetch(url.value.trim(), reqInit);
    clearTimeout(timeoutId);
    const elapsed = performance.now() - t0;
    const text = await res.text();
    const resHeaders: Record<string, string> = {};
    res.headers.forEach((v, k) => (resHeaders[k] = v));

    response.value = {
      status: res.status,
      statusText: res.statusText,
      headers: resHeaders,
      body: text,
      time: elapsed,
      size: new Blob([text]).size,
      ok: res.ok,
    };
    saveHistory();
    responseBodyTab.value = "preview";
  } catch (e: any) {
    clearTimeout(timeoutId);
    const msg = getErrorMessage(e);
    response.value = {
      status: 0,
      statusText: "请求失败",
      headers: {},
      body: msg,
      time: performance.now() - t0,
      size: 0,
      ok: false,
    };
    if (msg.includes("Failed to fetch") || msg.includes("aborted") || msg.includes("The operation was aborted"))
      ElMessage.error("请求失败：可能是超时、CORS 跨域限制或网络错误");
  } finally {
    loading.value = false;
  }
};

// 响应美化
const isJsonResponse = computed(() => {
  if (!response.value) return false;
  const ct = response.value.headers["content-type"] || "";
  if (ct.includes("json")) return true;
  try {
    JSON.parse(response.value.body);
    return true;
  } catch {
    return false;
  }
});
const prettyBody = computed(() => {
  if (!response.value) return "";
  if (isJsonResponse.value) {
    try {
      return JSON.stringify(JSON.parse(response.value.body), null, 2);
    } catch {
      return response.value.body;
    }
  }
  return response.value.body;
});
const highlightedBody = computed(() => {
  if (!prettyBody.value || !isJsonResponse.value) return "";
  return highlightJson(escapeHtml(prettyBody.value));
});

const statusColor = computed(() => {
  if (!response.value) return "";
  const s = response.value.status;
  if (s === 0) return "#ef4444";
  if (s < 300) return "#10b981";
  if (s < 400) return "#f59e0b";
  return "#ef4444";
});

// 历史
interface HistoryItem {
  method: Method;
  url: string;
  time: number;
  status: number;
}
const history = ref<HistoryItem[]>([]);
const HISTORY_KEY = "api-tester-history";
const loadHistory = () => {
  try {
    const data = localStorage.getItem(HISTORY_KEY);
    if (data) history.value = JSON.parse(data);
  } catch {}
};
const saveHistory = () => {
  if (!response.value) return;
  const item: HistoryItem = {
    method: method.value,
    url: url.value,
    time: Date.now(),
    status: response.value.status,
  };
  history.value.unshift(item);
  history.value = history.value.slice(0, 20);
  try {
    localStorage.setItem(HISTORY_KEY, JSON.stringify(history.value));
  } catch {}
};
const restoreHistory = (h: HistoryItem) => {
  method.value = h.method;
  url.value = h.url;
  activeTab.value = "headers";
};
const clearHistory = () => {
  history.value = [];
  localStorage.removeItem(HISTORY_KEY);
};
const formatHistTime = (t: number): string => {
  const d = new Date(t);
  const now = new Date();
  if (d.toDateString() === now.toDateString()) {
    return d.toTimeString().slice(0, 5);
  }
  return `${d.getMonth() + 1}/${d.getDate()}`;
};

onMounted(loadHistory);
</script>

<template>
<ToolPage
    title="API 请求调试"
    description="发送 HTTP 请求，查看响应，支持 Headers / Body / 历史记录"
    icon="i-mdi-api"
  >
    <div class="api-tool">
      <div class="api-layout">
        <!-- 左侧：请求配置 -->
        <div class="req-panel">
          <div class="url-bar">
            <div class="method-wrap" :style="{ '--mc': methodColor }">
              <select v-model="method" class="method-select">
                <option v-for="m in methods" :key="m.value" :value="m.value">{{ m.value }}</option>
              </select>
            </div>
            <input
              v-model="url"
              class="url-input mono"
              placeholder="https://api.example.com/endpoint"
              @keyup.enter="send"
            />
            <el-button type="primary" size="large" :loading="loading" class="send-el-btn" @click="send">
              发送
            </el-button>
          </div>

          <div class="quick-row">
            <span class="tool-label">快速</span>
            <div class="quick-chips">
              <button v-for="p in presets" :key="p.name" class="chip" @click="applyPreset(p)">{{ p.name }}</button>
            </div>
          </div>

          <div class="panel req-tabs-panel">
            <div class="panel-head req-tabs-head">
              <div class="seg-bar">
                <button class="seg-item" :class="{ active: activeTab === 'headers' }" @click="activeTab = 'headers'">
                  请求头
                  <span v-if="enabledHeaderCount" class="tab-badge">{{ enabledHeaderCount }}</span>
                </button>
                <button class="seg-item" :class="{ active: activeTab === 'body' }" @click="activeTab = 'body'">Body</button>
                <button class="seg-item" :class="{ active: activeTab === 'history' }" @click="activeTab = 'history'">
                  历史
                  <span v-if="history.length" class="tab-badge">{{ history.length }}</span>
                </button>
              </div>
            </div>

            <div class="tab-content">
              <!-- Headers -->
              <div v-show="activeTab === 'headers'" class="kv-section">
                <div v-for="(h, i) in headers" :key="i" class="kv-row">
                  <input v-model="h.enabled" type="checkbox" class="kv-check" />
                  <input v-model="h.key" placeholder="Header 名" class="kv-input" />
                  <input v-model="h.value" placeholder="值" class="kv-input mono" />
                  <button class="kv-del" @click="removeHeader(i)" v-if="headers.length > 1" title="删除">
                    <span class="i-mdi-close"></span>
                  </button>
                </div>
                <button class="add-btn" @click="addHeader">
                  <span class="i-mdi-plus"></span> 添加 Header
                </button>
              </div>

              <!-- Body -->
              <div v-show="activeTab === 'body'" class="body-section">
                <template v-if="method === 'GET' || method === 'DELETE'">
                  <div class="body-disabled">
                    <span class="i-mdi-information-outline"></span>
                    <span>{{ method }} 请求通常不需要 Body</span>
                  </div>
                </template>
                <template v-else>
                  <div class="seg-bar body-seg">
                    <button
                      v-for="bt in (['none', 'json', 'form', 'text'] as BodyType[])"
                      :key="bt"
                      class="seg-item"
                      :class="{ active: bodyType === bt }"
                      @click="bodyType = bt"
                    >{{ bt === 'none' ? '无' : bt === 'json' ? 'JSON' : bt === 'form' ? '表单' : '文本' }}</button>
                  </div>
                  <textarea
                    v-if="bodyType === 'json'"
                    v-model="jsonBody"
                    class="body-input mono"
                    placeholder='{"key": "value"}'
                    spellcheck="false"
                  ></textarea>
                  <div v-else-if="bodyType === 'form'" class="form-rows">
                    <div v-for="(f, i) in formBody" :key="i" class="kv-row">
                      <input v-model="f.enabled" type="checkbox" class="kv-check" />
                      <input v-model="f.key" placeholder="字段名" class="kv-input" />
                      <input v-model="f.value" placeholder="值" class="kv-input mono" />
                      <button class="kv-del" @click="removeFormRow(i)" v-if="formBody.length > 1">
                        <span class="i-mdi-close"></span>
                      </button>
                    </div>
                    <button class="add-btn" @click="addFormRow">
                      <span class="i-mdi-plus"></span> 添加字段
                    </button>
                  </div>
                  <textarea
                    v-else-if="bodyType === 'text'"
                    v-model="rawBody"
                    class="body-input mono"
                    placeholder="原始文本"
                    spellcheck="false"
                  ></textarea>
                  <div v-else class="body-empty">
                    <span class="i-mdi-email-outline"></span>
                    <span>此请求不携带 Body</span>
                  </div>
                </template>
              </div>

              <!-- 历史 -->
              <div v-show="activeTab === 'history'" class="history-section">
                <div v-if="history.length === 0" class="history-empty">
                  <span class="i-mdi-history"></span>
                  <span>暂无历史记录</span>
                </div>
                <template v-else>
                  <div class="history-list">
                    <div v-for="(h, i) in history" :key="i" class="history-item" @click="restoreHistory(h)">
                      <span class="hist-method mono" :style="{ color: methods.find(m => m.value === h.method)?.color }">{{ h.method }}</span>
                      <div class="hist-content">
                        <span class="hist-url mono">{{ h.url }}</span>
                        <span class="hist-time">{{ formatHistTime(h.time) }}</span>
                      </div>
                      <span class="hist-status mono" :class="{ ok: h.status > 0 && h.status < 400 }">{{ h.status || 'ERR' }}</span>
                    </div>
                  </div>
                  <button class="add-btn danger" @click="clearHistory">
                    <span class="i-mdi-trash-can-outline"></span> 清空历史
                  </button>
                </template>
              </div>
            </div>
          </div>
        </div>

        <!-- 右侧：响应 -->
        <div class="panel resp-panel">
          <div class="panel-head resp-head">
            <template v-if="response">
              <div class="status-left">
                <span
                  class="resp-status-pill mono"
                  :class="{
                    'status-ok': response.status > 0 && response.status < 300,
                    'status-warn': response.status >= 300 && response.status < 400,
                    'status-err': response.status === 0 || response.status >= 400
                  }"
                >
                  {{ response.status || 'ERR' }} {{ response.statusText }}
                </span>
                <span class="resp-meta"><span class="i-mdi-timer-outline"></span>{{ response.time.toFixed(0) }} ms</span>
                <span class="resp-meta"><span class="i-mdi-download"></span>{{ formatSize(response.size) }}</span>
              </div>
              <div class="seg-bar resp-seg">
                <button class="seg-item" :class="{ active: responseBodyTab === 'preview' }" @click="responseBodyTab = 'preview'">预览</button>
                <button class="seg-item" :class="{ active: responseBodyTab === 'raw' }" @click="responseBodyTab = 'raw'">原始</button>
                <button class="seg-item" :class="{ active: responseBodyTab === 'headers' }" @click="responseBodyTab = 'headers'">
                  响应头 ({{ Object.keys(response.headers).length }})
                </button>
              </div>
            </template>
            <span v-else class="panel-title">响应结果</span>
          </div>

          <div v-if="!response && !loading" class="resp-empty">
            <span class="i-mdi-swap-vertical empty-icon"></span>
            <p>发送请求后，响应结果会显示在这里</p>
            <p class="resp-empty-hint">点击顶部「快速」可一键填入测试接口</p>
          </div>

          <div v-else-if="loading && !response" class="resp-loading">
            <span class="i-mdi-loading spin big"></span>
            <p>请求中...</p>
          </div>

          <div v-else-if="response" class="resp-body">
            <div v-if="responseBodyTab === 'preview' || responseBodyTab === 'raw'" class="code-block">
              <pre v-if="responseBodyTab === 'preview' && isJsonResponse" v-html="highlightedBody"></pre>
              <pre v-else>{{ response.body || '(空响应体)' }}</pre>
            </div>
            <div v-else class="headers-display">
              <div v-if="Object.keys(response.headers).length === 0" class="body-empty">
                <span>无响应头</span>
              </div>
              <div v-for="(v, k) in response.headers" :key="k" class="header-row">
                <span class="header-key">{{ k }}</span>
                <span class="header-val mono">{{ v }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </ToolPage>
</template>

<style scoped>
.api-tool {
  @apply flex-1 min-h-0 flex flex-col;
  --api-on-primary: var(--app-on-primary);
  --api-success: var(--app-success);
  --api-success-bg: color-mix(in srgb, var(--app-success) 12%, transparent);
  --api-warning: var(--app-warning);
  --api-warning-bg: color-mix(in srgb, var(--app-warning) 12%, transparent);
  --api-danger: var(--app-danger);
  --api-danger-bg: color-mix(in srgb, var(--app-danger) 12%, transparent);
  --api-json-key: var(--app-code-key);
  --api-json-string: var(--app-code-string);
  --api-json-number: var(--app-code-number);
  --api-json-bool: var(--app-code-bool);
}

.api-layout {
  @apply flex gap-3 flex-1 min-h-0;
}

.req-panel {
  @apply flex flex-col gap-3 w-[400px] flex-shrink-0 min-h-0;
}

/* URL 行：三件控件严格同高 36px */
.url-bar {
  @apply flex gap-2 flex-shrink-0;
}
.method-wrap {
  @apply relative flex-shrink-0;
}
.method-select {
  height: 36px;
  padding: 0 26px 0 10px;
  border-radius: 8px;
  font-size: 12.5px;
  font-weight: 700;
  font-family: var(--app-font-mono);
  cursor: pointer;
  outline: none;
  appearance: none;
  background-color: var(--app-surface);
  border: 1px solid color-mix(in srgb, var(--mc, var(--app-primary)) 45%, var(--app-surface));
  color: var(--mc, var(--app-primary));
  transition: border-color var(--app-transition-fast);
}
.method-select:focus {
  border-color: var(--mc, var(--app-primary));
}
.method-wrap::after {
  content: "";
  position: absolute;
  right: 10px;
  top: 50%;
  width: 6px;
  height: 6px;
  border-right: 1.5px solid var(--mc, var(--app-primary));
  border-bottom: 1.5px solid var(--mc, var(--app-primary));
  transform: translateY(-70%) rotate(45deg);
  pointer-events: none;
}
.url-input {
  height: 36px;
  flex: 1;
  padding: 0 12px;
  border-radius: 8px;
  font-size: 13px;
  outline: none;
  min-width: 0;
  background-color: var(--app-surface);
  border: none;
  box-shadow: 0 0 0 1px var(--app-border) inset;
  color: var(--app-text-primary);
  transition: box-shadow var(--app-transition-fast);
}
.url-input:hover {
  box-shadow: 0 0 0 1px var(--app-primary-light-7) inset;
}
.url-input:focus {
  box-shadow:
    0 0 0 1px var(--app-primary) inset,
    0 0 0 3px color-mix(in srgb, var(--app-primary) 8%, transparent);
}
.url-input::placeholder {
  color: var(--app-text-tertiary);
}
.send-el-btn {
  flex-shrink: 0;
  padding-left: 20px;
  padding-right: 20px;
}

/* 快速预设 */
.quick-row {
  @apply flex items-center gap-2.5 flex-wrap flex-shrink-0;
}
.quick-chips {
  @apply flex items-center gap-1.5 flex-wrap;
}

/* Tab 面板：分段器内嵌在面板标题栏里 */
.req-tabs-panel {
  flex: 1;
  min-height: 0;
}
.req-tabs-head {
  padding: 5px 12px;
  min-height: 44px;
}
.tab-badge {
  @apply text-[10px] font-medium px-1.5 rounded-full min-w-[16px] text-center leading-none py-0.5;
  background-color: var(--app-surface-hover);
  color: var(--app-text-secondary);
  font-family: var(--app-font-mono);
}
.seg-item.active .tab-badge {
  background-color: var(--app-primary-light-9);
  color: var(--app-text-primary);
}

.tab-content {
  @apply flex-1 min-h-0 p-3 overflow-y-auto flex flex-col;
}

/* 键值行 */
.kv-section,
.form-rows {
  @apply flex flex-col gap-2;
}
.form-rows {
  margin-top: 2px;
}
.kv-row {
  @apply flex items-center gap-2;
}
.kv-check {
  @apply w-3.5 h-3.5 cursor-pointer flex-shrink-0;
  accent-color: var(--app-primary);
}
.kv-input {
  height: 30px;
  flex: 1;
  padding: 0 9px;
  border-radius: 6px;
  font-size: 12.5px;
  outline: none;
  min-width: 0;
  background-color: var(--app-surface-secondary);
  border: none;
  box-shadow: 0 0 0 1px var(--app-border-light) inset;
  color: var(--app-text-primary);
  transition: box-shadow var(--app-transition-fast), background-color var(--app-transition-fast);
}
.kv-input:hover {
  box-shadow: 0 0 0 1px var(--app-border) inset;
}
.kv-input:focus {
  background-color: var(--app-surface);
  box-shadow: 0 0 0 1px var(--app-primary) inset;
}
.kv-input::placeholder {
  color: var(--app-text-tertiary);
}
.kv-del {
  width: 28px;
  height: 28px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  flex-shrink: 0;
  font-size: 13px;
  background: transparent;
  color: var(--app-text-tertiary);
  border: none;
  transition: background-color var(--app-transition-fast), color var(--app-transition-fast);
}
.kv-del:hover {
  color: var(--app-danger);
  background-color: var(--api-danger-bg);
}

.add-btn {
  @apply flex items-center gap-1 mt-1 px-2 py-1 text-xs rounded-md cursor-pointer self-start;
  background-color: transparent;
  color: var(--app-text-secondary);
  border: 1px dashed var(--app-border);
  transition: background-color var(--app-transition-fast), color var(--app-transition-fast), border-color var(--app-transition-fast);
}
.add-btn:hover {
  border-color: var(--app-primary-light-7);
  color: var(--app-text-primary);
  background-color: var(--app-surface-secondary);
}
.add-btn.danger:hover {
  border-color: var(--app-danger);
  color: var(--app-danger);
  background-color: var(--api-danger-bg);
}

/* Body */
.body-section {
  @apply flex flex-col gap-2.5 flex-1 min-h-0;
}
.body-seg {
  align-self: flex-start;
}
.body-input {
  width: 100%;
  flex: 1;
  min-height: 180px;
  padding: 10px 12px;
  border-radius: 8px;
  font-size: 12.5px;
  line-height: 1.6;
  outline: none;
  resize: none;
  background-color: var(--app-surface-secondary);
  border: none;
  box-shadow: 0 0 0 1px var(--app-border-light) inset;
  color: var(--app-text-primary);
  transition: box-shadow var(--app-transition-fast);
}
.body-input:focus {
  background-color: var(--app-surface);
  box-shadow: 0 0 0 1px var(--app-primary) inset;
}
.body-disabled,
.body-empty {
  @apply flex flex-col items-center justify-center gap-2 py-10 text-xs flex-1;
  color: var(--app-text-tertiary);
}
.body-disabled span:first-child,
.body-empty span:first-child {
  font-size: 26px;
  opacity: 0.5;
}

/* 历史 */
.history-section {
  @apply flex flex-col gap-2 flex-1;
}
.history-empty {
  @apply flex flex-col items-center justify-center gap-2 py-10 text-xs flex-1;
  color: var(--app-text-tertiary);
}
.history-empty span:first-child {
  font-size: 28px;
  opacity: 0.5;
}
.history-list {
  @apply flex flex-col;
}
.history-item {
  @apply flex items-center gap-2.5 px-2 py-2 rounded-md cursor-pointer;
  border-bottom: 1px solid var(--app-border-light);
  transition: background-color var(--app-transition-fast);
}
.history-item:hover {
  background-color: var(--app-surface-secondary);
}
.hist-method {
  @apply text-xs font-bold w-12 flex-shrink-0;
}
.hist-content {
  @apply flex flex-col gap-0.5 flex-1 min-w-0;
}
.hist-url {
  font-size: 12px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--app-text-primary);
}
.hist-time {
  font-size: 11px;
  color: var(--app-text-tertiary);
}
.hist-status {
  font-size: 11px;
  font-weight: 600;
  flex-shrink: 0;
  padding: 1px 6px;
  border-radius: 4px;
  background-color: var(--api-danger-bg);
  color: var(--api-danger);
}
.hist-status.ok {
  background-color: var(--api-success-bg);
  color: var(--api-success);
}

/* 右侧响应面板 */
.resp-panel {
  flex: 1;
  min-width: 0;
  flex-shrink: 1;
}
.resp-head {
  flex-wrap: wrap;
}
.status-left {
  @apply flex items-center gap-3 flex-wrap;
}
.resp-status-pill {
  font-size: 12px;
  font-weight: 600;
  padding: 3px 8px;
  border-radius: 5px;
}
.resp-status-pill.status-ok {
  background-color: var(--api-success-bg);
  color: var(--api-success);
}
.resp-status-pill.status-warn {
  background-color: var(--api-warning-bg);
  color: var(--api-warning);
}
.resp-status-pill.status-err {
  background-color: var(--api-danger-bg);
  color: var(--api-danger);
}
.resp-meta {
  @apply inline-flex items-center gap-1 text-xs;
  color: var(--app-text-secondary);
  font-family: var(--app-font-mono);
}
.resp-seg .seg-item {
  padding: 0 10px;
}

.resp-empty,
.resp-loading {
  @apply flex-1 flex flex-col items-center justify-center gap-2;
  color: var(--app-text-secondary);
  font-size: 12.5px;
}
.resp-empty p {
  margin: 0;
}
.empty-icon {
  font-size: 40px;
  opacity: 0.25;
}
.resp-empty-hint {
  font-size: 12px;
  color: var(--app-text-tertiary);
}
.spin {
  animation: spin 0.8s linear infinite;
  display: inline-block;
}
.spin.big {
  font-size: 28px;
  color: var(--app-primary);
}
@keyframes spin {
  to { transform: rotate(360deg); }
}

.resp-body {
  @apply flex-1 min-h-0 overflow-auto;
}
.code-block {
  min-height: 100%;
  padding: 14px 16px;
}
.code-block pre {
  @apply m-0 text-[13px] leading-relaxed whitespace-pre-wrap break-all;
  font-family: var(--app-font-mono);
  color: var(--app-text-primary);
}
.code-block :deep(.json-key) { color: var(--api-json-key); }
.code-block :deep(.json-string) { color: var(--api-json-string); }
.code-block :deep(.json-number) { color: var(--api-json-number); }
.code-block :deep(.json-bool) { color: var(--api-json-bool); }

.headers-display {
  @apply p-3 flex flex-col;
}
.header-row {
  @apply flex gap-3 text-xs py-1.5 px-2 rounded;
  border-bottom: 1px solid var(--app-border-light);
}
.header-key {
  @apply font-medium flex-shrink-0 w-36 truncate;
  color: var(--app-text-secondary);
  font-family: var(--app-font-mono);
}
.header-val {
  @apply break-all flex-1;
  color: var(--app-text-primary);
}

@media (max-width: 900px) {
  .api-layout { @apply flex-col overflow-y-auto; }
  .req-panel { @apply w-full flex-shrink-0; }
  .resp-panel { min-height: 320px; }
}
</style>
