<script setup lang="ts">
import { ref, computed, watch } from "vue";
import { ElMessage } from "element-plus";
import { Upload, Delete, Check, Close } from "@element-plus/icons-vue";
import { md5 } from "js-md5";
import ToolPage from "@/components/ToolPage.vue";
import CopyButton from "@/components/CopyButton.vue";
import { formatSize } from "@/utils";

type Algo = "md5" | "sha1" | "sha256" | "sha512";

// ===== 模式与选项 =====
type Mode = "text" | "file";
const mode = ref<Mode>("text");
const uppercase = ref(false);

const textInput = ref<string>("");
const results = ref<Record<Algo, string>>({
  md5: "",
  sha1: "",
  sha256: "",
  sha512: "",
});
const loading = ref(false);

// 文件模式
const fileInfo = ref<{ name: string; size: number } | null>(null);
const fileProgress = ref(0); // 文件读取进度百分比

// hash 校验
const expectedHash = ref<string>("");
const fileInput = ref<HTMLInputElement | null>(null);
const isDragging = ref(false);

const algorithms: { key: Algo; label: string; bit: string }[] = [
  { key: "md5", label: "MD5", bit: "128" },
  { key: "sha1", label: "SHA-1", bit: "160" },
  { key: "sha256", label: "SHA-256", bit: "256" },
  { key: "sha512", label: "SHA-512", bit: "512" },
];

const bytesToHex = (bytes: Uint8Array): string =>
  Array.from(bytes)
    .map((b) => b.toString(16).padStart(2, "0"))
    .join("");

const applyCase = (hex: string): string =>
  uppercase.value ? hex.toUpperCase() : hex;

// ===== 文本 hash =====
const calcShaText = async (
  algo: "SHA-1" | "SHA-256" | "SHA-512",
  text: string
): Promise<string> => {
  const buf = new TextEncoder().encode(text);
  const digest = await crypto.subtle.digest(algo, buf);
  return bytesToHex(new Uint8Array(digest));
};

const computeText = async () => {
  const text = textInput.value;
  if (!text) {
    clearResults();
    return;
  }
  loading.value = true;
  try {
    results.value = {
      md5: applyCase(md5(text)),
      sha1: applyCase(await calcShaText("SHA-1", text)),
      sha256: applyCase(await calcShaText("SHA-256", text)),
      sha512: applyCase(await calcShaText("SHA-512", text)),
    };
  } catch {
    ElMessage.error("计算失败");
  } finally {
    loading.value = false;
  }
};

// ===== 文件 hash（用 crypto.subtle 支持流式分块）=====
const LARGE_FILE_THRESHOLD = 100 * 1024 * 1024; // 100 MB

const computeFile = async (file: File) => {
  fileInfo.value = { name: file.name, size: file.size };
  clearResults();
  loading.value = true;
  fileProgress.value = 0;

  if (file.size > LARGE_FILE_THRESHOLD) {
    ElMessage.warning("文件较大，读取和计算可能需要一些时间");
  }

  try {
    // 读取整个文件为 ArrayBuffer（小文件直接读；大文件 webcrypto 也只能整块）
    const buf = await readWithProgress(file);
    const bytes = new Uint8Array(buf);

    // MD5（js-md5 接受 Uint8Array）
    const md5Hex = md5(bytes);
    // SHA 系列
    const [sha1, sha256, sha512] = await Promise.all([
      crypto.subtle.digest("SHA-1", buf),
      crypto.subtle.digest("SHA-256", buf),
      crypto.subtle.digest("SHA-512", buf),
    ]);

    results.value = {
      md5: applyCase(md5Hex),
      sha1: applyCase(bytesToHex(new Uint8Array(sha1))),
      sha256: applyCase(bytesToHex(new Uint8Array(sha256))),
      sha512: applyCase(bytesToHex(new Uint8Array(sha512))),
    };
  } catch (e) {
    ElMessage.error("文件读取失败");
  } finally {
    loading.value = false;
    fileProgress.value = 100;
  }
};

const readWithProgress = (file: File): Promise<ArrayBuffer> => {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onprogress = (e) => {
      if (e.lengthComputable) {
        fileProgress.value = Math.round((e.loaded / e.total) * 100);
      }
    };
    reader.onload = () => resolve(reader.result as ArrayBuffer);
    reader.onerror = () => reject(reader.error);
    reader.readAsArrayBuffer(file);
  });
};

const onFileSelected = (e: Event) => {
  const file = (e.target as HTMLInputElement).files?.[0];
  if (file) computeFile(file);
  (e.target as HTMLInputElement).value = "";
};

const onDrop = (e: DragEvent) => {
  isDragging.value = false;
  const file = e.dataTransfer?.files?.[0];
  if (file) computeFile(file);
};

const onDragOver = () => {
  isDragging.value = true;
};
const onDragLeave = () => {
  isDragging.value = false;
};

const clearResults = () => {
  results.value = { md5: "", sha1: "", sha256: "", sha512: "" };
};

const clearAll = () => {
  textInput.value = "";
  fileInfo.value = null;
  expectedHash.value = "";
  clearResults();
};

// 大小写切换时重格式化已有结果
watch(uppercase, () => {
  for (const k of Object.keys(results.value) as Algo[]) {
    if (results.value[k]) {
      results.value[k] = uppercase.value
        ? results.value[k].toUpperCase()
        : results.value[k].toLowerCase();
    }
  }
});

// 文本输入防抖
let timer: ReturnType<typeof setTimeout> | null = null;
watch(textInput, () => {
  if (mode.value !== "text") return;
  if (timer) clearTimeout(timer);
  timer = setTimeout(computeText, 200);
});

// ===== 派生展示 =====
// 字符 / 字节统计
const stats = computed(() => {
  const text = textInput.value;
  return {
    chars: text.length,
    bytes: new TextEncoder().encode(text).length,
  };
});

// hash 比对结果
const matchResult = computed<{ matched: boolean; algo: Algo } | null>(() => {
  const expected = expectedHash.value.trim().toLowerCase();
  if (!expected) return null;
  for (const algo of Object.keys(results.value) as Algo[]) {
    const val = results.value[algo].toLowerCase();
    if (val && val === expected) return { matched: true, algo };
  }
  // 只要有结果但都不匹配
  const hasAny = (Object.keys(results.value) as Algo[]).some(
    (k) => results.value[k]
  );
  return hasAny ? { matched: false, algo: "sha256" } : null;
});

// 主结果用 SHA-256
const mainResult = computed(() => results.value.sha256);
const hasResult = computed(() =>
  (Object.keys(results.value) as Algo[]).some((k) => results.value[k])
);
</script>

<template>
<ToolPage
    title="Hash 计算"
    description="计算文本或文件的 MD5 / SHA-1 / SHA-256 / SHA-512，支持校验比对"
    icon="i-mdi-fingerprint"
  >
    <div class="hash-tool">
      <div class="tool-bar">
        <div class="seg-bar">
          <button class="seg-item" :class="{ active: mode === 'text' }" @click="mode = 'text'">文本</button>
          <button class="seg-item" :class="{ active: mode === 'file' }" @click="mode = 'file'">文件</button>
        </div>
        <div class="tool-bar-group switch-group">
          <el-switch v-model="uppercase" />
          <span class="tool-label">大写输出</span>
        </div>
        <div class="spacer"></div>
        <el-button text :icon="Delete" @click="clearAll">清空</el-button>
      </div>

      <!-- 输入面板 -->
      <div class="panel panel-focus hash-input-panel">
        <div class="panel-head">
          <span class="panel-title">{{ mode === "text" ? "输入文本" : "选择文件" }}</span>
          <div v-if="mode === 'text' && textInput" class="panel-actions">
            <span class="stat-chip"><b>{{ stats.chars }}</b> 字符</span>
            <span class="stat-chip"><b>{{ stats.bytes }}</b> 字节</span>
          </div>
        </div>
        <div class="panel-body">
          <el-input
            v-if="mode === 'text'"
            v-model="textInput"
            type="textarea"
            :rows="4"
            resize="none"
            placeholder="输入要计算摘要的文本，结果实时更新"
            class="panel-auto-input"
          />
          <template v-else>
            <div
              class="dropzone"
              :class="{ dragging: isDragging, hasfile: !!fileInfo }"
              @click="fileInput?.click()"
              @drop.prevent="onDrop"
              @dragover.prevent="onDragOver"
              @dragleave="onDragLeave"
            >
              <input ref="fileInput" type="file" class="hidden-input" @change="onFileSelected" />
              <template v-if="!fileInfo">
                <span class="i-mdi-tray-arrow-up dropzone-icon"></span>
                <p class="dropzone-text">点击选择文件，或拖拽文件到此处</p>
                <p class="dropzone-hint">支持任意类型文件</p>
              </template>
              <template v-else>
                <span class="i-mdi-file-check-outline dropzone-icon small"></span>
                <div class="file-info">
                  <div class="file-name">{{ fileInfo.name }}</div>
                  <div class="file-meta">{{ formatSize(fileInfo.size) }}</div>
                </div>
                <el-button size="small" @click.stop="fileInput?.click()">更换文件</el-button>
              </template>
            </div>
            <div v-if="loading && fileProgress < 100" class="progress-bar">
              <el-progress :percentage="fileProgress" :show-text="false" />
              <span class="progress-text">读取中 {{ fileProgress }}%</span>
            </div>
          </template>
        </div>
      </div>

      <div class="lower-scroll">
        <!-- Hash 校验 -->
        <div class="verify-section" v-if="hasResult">
          <div class="verify-head">
            <span class="panel-title">Hash 校验比对</span>
            <span v-if="matchResult" class="verify-badge" :class="{ ok: matchResult.matched, bad: !matchResult.matched }">
              <span :class="matchResult.matched ? 'i-mdi-check-circle-outline' : 'i-mdi-close-circle-outline'"></span>
              {{ matchResult.matched ? "匹配 " + matchResult.algo.toUpperCase() : "不匹配" }}
            </span>
          </div>
          <el-input
            v-model="expectedHash"
            placeholder="粘贴预期的 hash 值，自动比对是否匹配"
            clearable
            class="mono-input verify-input"
          />
        </div>

        <!-- 结果区 -->
        <template v-if="hasResult">
          <div class="hero-card result-hero-card">
            <div class="hero-card-head">
              <span class="hero-card-label">SHA-256（最常用）</span>
              <CopyButton :text="mainResult" size="small" />
            </div>
            <code class="hero-card-value">{{ mainResult }}</code>
          </div>

          <div class="rows-card result-list">
            <div
              v-for="algo in algorithms.filter((a) => a.key !== 'sha256')"
              :key="algo.key"
              class="data-row algo-row"
            >
              <div class="algo-meta">
                <span class="algo-name">{{ algo.label }}</span>
                <span class="algo-bit">{{ algo.bit }} bit</span>
              </div>
              <code class="data-value">{{ results[algo.key] }}</code>
              <CopyButton :text="results[algo.key]" size="small" />
            </div>
          </div>
        </template>

        <div v-else-if="!loading" class="empty-state result-empty">
          <span class="i-mdi-fingerprint"></span>
          <p>{{ mode === "text" ? "输入文本后，4 种 hash 结果会显示在这里" : "选择文件后，4 种 hash 结果会显示在这里" }}</p>
        </div>
      </div>
    </div>
  </ToolPage>
</template>

<style scoped>
.hash-tool {
  @apply flex-1 min-h-0 flex flex-col overflow-hidden;
}

.switch-group {
  gap: 6px;
}

.hash-input-panel {
  flex-shrink: 0;
  margin-bottom: 16px;
}

.dropzone {
  @apply m-3.5 flex flex-col items-center justify-center gap-1.5 p-6 cursor-pointer;
  border: 1.5px dashed var(--app-border);
  border-radius: 8px;
  background-color: var(--app-surface);
  min-height: 124px;
  transition: border-color var(--app-transition-fast), background-color var(--app-transition-fast);
}
.dropzone:hover,
.dropzone.dragging {
  border-color: var(--app-primary-light-7);
  background-color: var(--app-surface-secondary);
}
.dropzone.hasfile {
  flex-direction: row;
  gap: 14px;
  padding: 16px;
  border-style: solid;
  min-height: 0;
}
.dropzone-icon {
  font-size: 32px;
  color: var(--app-text-tertiary);
}
.dropzone-icon.small {
  font-size: 28px;
  color: var(--app-primary);
}
.dropzone-text {
  font-size: 13px;
  font-weight: 500;
  margin: 0;
  color: var(--app-text-primary);
}
.dropzone-hint {
  font-size: 12px;
  margin: 0;
  color: var(--app-text-secondary);
}
.hidden-input {
  display: none;
}
.file-info {
  @apply flex flex-col flex-1 min-w-0;
}
.file-name {
  @apply text-sm font-semibold truncate;
  color: var(--app-text-primary);
}
.file-meta {
  @apply text-xs mt-0.5;
  color: var(--app-text-secondary);
}

.progress-bar {
  @apply flex items-center gap-3 px-3.5 pb-3;
}
.progress-bar :deep(.el-progress) {
  flex: 1;
}
.progress-text {
  font-size: 12px;
  color: var(--app-text-secondary);
}

.lower-scroll {
  @apply flex-1 min-h-0 overflow-y-auto flex flex-col gap-3 pr-0.5;
}

.verify-section {
  @apply p-4 rounded-xl flex-shrink-0;
  background-color: var(--app-surface);
  border: 1px solid var(--app-border);
}
.verify-head {
  @apply flex items-center justify-between gap-3 mb-2.5;
}
.verify-badge {
  @apply inline-flex items-center gap-1 text-xs font-medium px-2 rounded-md;
  height: 22px;
}
.verify-badge.ok {
  background-color: var(--el-color-success-light-9);
  color: var(--app-success);
}
.verify-badge.bad {
  background-color: var(--el-color-danger-light-9);
  color: var(--app-danger);
}

.result-hero-card {
  flex-shrink: 0;
}

.result-list {
  flex-shrink: 0;
}

.algo-meta {
  @apply flex flex-col flex-shrink-0;
  width: 96px;
}
.algo-name {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--app-text-primary);
}
.algo-bit {
  font-size: 11px;
  font-family: var(--app-font-mono);
  color: var(--app-text-tertiary);
}

.result-empty {
  min-height: 180px;
}
.result-empty p {
  margin: 0;
  font-size: 12.5px;
  color: var(--app-text-tertiary);
}
</style>
