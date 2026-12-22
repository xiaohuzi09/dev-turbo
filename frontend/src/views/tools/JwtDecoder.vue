<script setup lang="ts">
import { ref, computed, watch } from "vue";
import { ElMessage } from "element-plus";
import ToolPage from "@/components/ToolPage.vue";
import CopyButton from "@/components/CopyButton.vue";
import { base64Decode } from "@/utils";

const token = ref<string>("");
const errorMsg = ref<string>("");

interface JwtPart {
  raw: string;
  decoded: any;
  json: string;
}

interface DecodedJwt {
  header: JwtPart;
  payload: JwtPart;
  signature: string;
  exp: number | null;
  iat: number | null;
  expired: boolean | null;
}

const decoded = ref<DecodedJwt | null>(null);

// 安全 base64url -> 普通字符串（补齐 padding，转换字符集）
const base64UrlDecode = (str: string): string => {
  let s = str.replace(/-/g, "+").replace(/_/g, "/");
  while (s.length % 4) s += "=";
  return base64Decode(s);
};

const decode = () => {
  errorMsg.value = "";
  const raw = token.value.trim();
  if (!raw) {
    decoded.value = null;
    return;
  }
  const parts = raw.split(".");
  if (parts.length !== 2 && parts.length !== 3) {
    decoded.value = null;
    errorMsg.value = "JWT 应由 2 或 3 段组成（header.payload[.signature]）";
    return;
  }
  try {
    const makePart = (seg: string): JwtPart => {
      const jsonStr = base64UrlDecode(seg);
      const obj = JSON.parse(jsonStr);
      return { raw: seg, decoded: obj, json: JSON.stringify(obj, null, 2) };
    };

    const header = makePart(parts[0]);
    const payload = makePart(parts[1]);

    // 处理 exp / iat
    let exp: number | null = null;
    let iat: number | null = null;
    let expired: boolean | null = null;
    const expVal = payload.decoded?.exp;
    if (typeof expVal === "number") {
      exp = expVal;
      expired = expVal * 1000 < Date.now();
    }
    const iatVal = payload.decoded?.iat;
    if (typeof iatVal === "number") {
      iat = iatVal;
    }

    decoded.value = {
      header,
      payload,
      signature: parts[2] || "(无签名)",
      exp,
      iat,
      expired,
    };
  } catch (e: any) {
    decoded.value = null;
    errorMsg.value = "解析失败：" + e.message;
  }
};

// 输入时防抖解码
let timer: ReturnType<typeof setTimeout> | null = null;
watch(token, () => {
  if (timer) clearTimeout(timer);
  timer = setTimeout(decode, 200);
});

const expDisplay = computed(() => {
  if (!decoded.value || decoded.value.exp === null) return "";
  return new Date(decoded.value.exp * 1000).toLocaleString("zh-CN");
});

const iatDisplay = computed(() => {
  if (!decoded.value || decoded.value.iat === null) return "";
  return new Date(decoded.value.iat * 1000).toLocaleString("zh-CN");
});

// 示例 token
const fillSample = () => {
  // header.payload （无签名）的示例
  token.value =
    "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6ImRldi10dXJibyIsImlhdCI6MTcwMDAwMDAwMCwiZXhwIjoxOTAwMDAwMDAwfQ.signature_placeholder";
  decode();
};
</script>

<template>
<ToolPage
    title="JWT 解码"
    description="解析 JWT Token 的 Header 与 Payload（仅解码，不验证签名）"
    icon="i-mdi-shield-key-outline"
  >
    <div class="jwt-wrap">
      <div class="panel panel-focus input-panel">
        <div class="panel-head">
          <span class="panel-title">JWT Token</span>
          <div class="panel-actions">
            <el-button text size="small" @click="fillSample">填入示例</el-button>
            <el-button v-if="token" text size="small" @click="token = ''">清空</el-button>
          </div>
        </div>
        <div class="panel-body">
          <el-input
            v-model="token"
            type="textarea"
            :rows="4"
            resize="none"
            placeholder="eyJhbGciOi...eyJzdWIi..."
            class="panel-auto-input mono"
          />
        </div>
      </div>

      <el-alert
        v-if="errorMsg"
        :title="errorMsg"
        type="error"
        show-icon
        :closable="false"
        class="error-alert"
      />

      <div
        v-if="decoded && decoded.expired !== null"
        class="exp-status"
        :class="{ expired: decoded.expired }"
      >
        <span :class="decoded.expired ? 'i-mdi-alert-circle-outline' : 'i-mdi-check-circle-outline'"></span>
        <span v-if="decoded.expired">Token 已过期（{{ expDisplay }}）</span>
        <span v-else>Token 有效 · 过期时间：{{ expDisplay }}</span>
      </div>

      <div v-if="decoded" class="panes">
        <div class="panel">
          <div class="panel-head">
            <span class="panel-title">Header</span>
            <div class="panel-actions">
              <CopyButton :text="decoded.header.json" size="small" />
            </div>
          </div>
          <div class="panel-body">
            <pre class="panel-code">{{ decoded.header.json }}</pre>
          </div>
        </div>
        <div class="panel">
          <div class="panel-head">
            <span class="panel-title">Payload</span>
            <div class="panel-actions">
              <CopyButton :text="decoded.payload.json" size="small" />
            </div>
          </div>
          <div class="panel-body">
            <pre class="panel-code">{{ decoded.payload.json }}</pre>
          </div>
        </div>
      </div>

      <div v-if="decoded" class="rows-card meta-list">
        <div class="data-row">
          <span class="data-label meta-label">Signature</span>
          <code class="data-value">{{ decoded.signature }}</code>
        </div>
        <div v-if="iatDisplay" class="data-row">
          <span class="data-label meta-label">签发时间 (iat)</span>
          <code class="data-value">{{ iatDisplay }}</code>
        </div>
      </div>
    </div>
  </ToolPage>
</template>

<style scoped>
.jwt-wrap {
  @apply flex-1 min-h-0 flex flex-col overflow-y-auto;
}

.input-panel {
  flex-shrink: 0;
  margin-bottom: 12px;
}

.error-alert {
  margin-bottom: 12px;
  border-radius: 8px;
  flex-shrink: 0;
}

.exp-status {
  @apply flex items-center gap-2 px-3.5 rounded-lg text-xs font-medium flex-shrink-0 mb-3;
  min-height: 34px;
  background-color: var(--el-color-success-light-9);
  color: var(--app-success);
}
.exp-status.expired {
  background-color: var(--el-color-danger-light-9);
  color: var(--app-danger);
}

.panes {
  @apply grid grid-cols-1 md:grid-cols-2 gap-3 flex-1 min-h-0 mb-3;
  min-height: 200px;
}

.meta-list {
  margin-bottom: 2px;
}
.meta-label {
  width: 110px;
}
</style>
