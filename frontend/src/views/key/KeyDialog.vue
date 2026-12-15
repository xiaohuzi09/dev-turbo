<script setup lang="ts">
import { ref, computed, watch } from "vue";
import { ElMessage } from "element-plus";
import type { FormInstance, FormRules } from "element-plus";
import type { KeyItem } from "../../../bindings/github.com/xiaohuzi09/dev-turbo/service/models";
import * as TotpService from "../../../bindings/github.com/xiaohuzi09/dev-turbo/service/totpservice";
import * as SshService from "../../../bindings/github.com/xiaohuzi09/dev-turbo/service/sshservice";
import { getErrorMessage } from "../../utils";
import {
  DatabaseValue,
  SecretValue,
  TotpValue,
  KeyType,
  KEY_TYPES,
} from "../../types/key";
import CopyButton from "../../components/CopyButton.vue";
import TotpCode from "../../components/TotpCode.vue";
import PasswordQuickGen from "../../components/PasswordQuickGen.vue";

// Props
const props = defineProps<{
  modelValue: boolean;
  editKey: KeyItem | null;
}>();

// Emits
const emit = defineEmits<{
  (e: "update:modelValue", value: boolean): void;
  (e: "save", data: { isEdit: boolean; keyData: Partial<KeyItem> }): void;
}>();

// 对话框显示状态
const visible = ref(false);

// 是否编辑模式
const isEdit = ref(false);

// 私钥/公钥是否显示明文（默认掩码）
const showPrivateKey = ref(false);
const showPublicKey = ref(false);

// 掩码文本（固定长度，不暴露原文长度）
const SECRET_MASK = "•••••••••••••••••••••••••••••••";

// 私钥文本域绑定：隐藏态只读并显示掩码，明文态显示真实值可编辑
const privateKeyInput = computed({
  get: () =>
    showPrivateKey.value || !formData.value.privateKey
      ? formData.value.privateKey
      : SECRET_MASK,
  set: (v: string) => {
    if (showPrivateKey.value) formData.value.privateKey = v;
  },
});

// 公钥文本域绑定：逻辑同私钥
const publicKeyInput = computed({
  get: () =>
    showPublicKey.value || !formData.value.publicKey
      ? formData.value.publicKey
      : SECRET_MASK,
  set: (v: string) => {
    if (showPublicKey.value) formData.value.publicKey = v;
  },
});

// 隐藏态且内容为空时，点击文本域自动切换为明文输入
const onPrivateKeyFocus = () => {
  if (!showPrivateKey.value && !formData.value.privateKey) {
    showPrivateKey.value = true;
  }
};
const onPublicKeyFocus = () => {
  if (!showPublicKey.value && !formData.value.publicKey) {
    showPublicKey.value = true;
  }
};

// 表单引用
const formRef = ref<FormInstance>();

// 表单数据
const formData = ref({
  name: "",
  type: "api-key" as KeyType,
  value: "",
  description: "",
  accountType: "",
  username: "",
  database: "",
  password: "",
  privateKey: "",
  publicKey: "",
  // TOTP 专属字段
  totpSecret: "",
  totpDigits: 6,
  totpPeriod: 30,
  totpAlgorithm: "SHA1",
  totpIssuer: "",
  totpAccount: "",
});

// SSH 密钥对生成状态
const sshAlgorithm = ref<"ed25519" | "rsa">("ed25519");
const sshBits = ref(3072);
const sshComment = ref("");
const sshGenerating = ref(false);
const sshFingerprint = ref("");

// otpauth:// 链接导入
const otpauthInput = ref("");
const otpauthParsing = ref(false);

// TOTP 实时预览参数（密钥为空时不预览）
const totpPreview = computed<TotpValue | null>(() => {
  const secret = formData.value.totpSecret.trim().replace(/\s+/g, "");
  if (!secret) return null;
  return {
    secret,
    digits: formData.value.totpDigits,
    period: formData.value.totpPeriod,
    algorithm: formData.value.totpAlgorithm,
    issuer: formData.value.totpIssuer,
    account: formData.value.totpAccount,
  };
});

// 密钥类型选项
const keyTypes = KEY_TYPES;

// 表单校验规则
const rules: FormRules = {
  name: [{ required: true, message: "请输入密钥名称", trigger: "blur" }],
  accountType: [
    {
      validator: (_rule, value, callback) => {
        if (formData.value.type === "database" && !value?.trim()) {
          callback(new Error("请输入账号类型"));
        } else {
          callback();
        }
      },
      trigger: "blur",
    },
  ],
  username: [
    {
      validator: (_rule, value, callback) => {
        if (formData.value.type === "database" && !value?.trim()) {
          callback(new Error("请输入账号"));
        } else {
          callback();
        }
      },
      trigger: "blur",
    },
  ],
  database: [
    {
      validator: (_rule, value, callback) => {
        if (formData.value.type === "database" && !value?.trim()) {
          callback(new Error("请输入数据库"));
        } else {
          callback();
        }
      },
      trigger: "blur",
    },
  ],
  password: [
    {
      validator: (_rule, value, callback) => {
        if (formData.value.type === "database" && !value) {
          callback(new Error("请输入密码"));
        } else {
          callback();
        }
      },
      trigger: "blur",
    },
  ],
  privateKey: [
    {
      validator: (_rule, value, callback) => {
        if (formData.value.type === "secret" && !value?.trim()) {
          callback(new Error("请输入私钥"));
        } else {
          callback();
        }
      },
      trigger: "blur",
    },
  ],
  value: [
    {
      validator: (_rule, value, callback) => {
        if (
          formData.value.type !== "database" &&
          formData.value.type !== "secret" &&
          formData.value.type !== "totp" &&
          !value
        ) {
          callback(new Error("请输入密钥值"));
        } else {
          callback();
        }
      },
      trigger: "blur",
    },
  ],
  totpSecret: [
    {
      validator: (_rule, value, callback) => {
        if (formData.value.type === "totp" && !value?.trim()) {
          callback(new Error("请输入 TOTP 密钥"));
        } else {
          callback();
        }
      },
      trigger: "blur",
    },
  ],
};

// 监听外部 v-model
watch(
  () => props.modelValue,
  (val) => {
    visible.value = val;
    if (val) {
      // 打开时初始化数据
      if (props.editKey) {
        isEdit.value = true;
        initFormData(props.editKey);
      } else {
        isEdit.value = false;
        resetFormData();
      }
    }
  }
);

// 监听内部 visible 变化
watch(visible, (val) => {
  emit("update:modelValue", val);
});

// 切换类型时保留公共字段（名称、描述），清空类型专属字段
const onTypeChange = (type: KeyType) => {
  showPrivateKey.value = false;
  showPublicKey.value = false;
  sshFingerprint.value = "";
  const { name, description } = formData.value;
  formData.value = {
    name,
    type,
    description,
    value: "",
    accountType: "",
    username: "",
    database: "",
    password: "",
    privateKey: "",
    publicKey: "",
    totpSecret: "",
    totpDigits: 6,
    totpPeriod: 30,
    totpAlgorithm: "SHA1",
    totpIssuer: "",
    totpAccount: "",
  };
};

// 重置表单数据
const resetFormData = () => {
  showPrivateKey.value = false;
  showPublicKey.value = false;
  sshFingerprint.value = "";
  sshComment.value = "";
  otpauthInput.value = "";
  formData.value = {
    name: "",
    type: "api-key",
    value: "",
    description: "",
    accountType: "",
    username: "",
    database: "",
    password: "",
    privateKey: "",
    publicKey: "",
    totpSecret: "",
    totpDigits: 6,
    totpPeriod: 30,
    totpAlgorithm: "SHA1",
    totpIssuer: "",
    totpAccount: "",
  };
};

// 初始化表单数据（编辑模式）
const initFormData = (key: KeyItem) => {
  showPrivateKey.value = false;
  showPublicKey.value = false;
  sshFingerprint.value = "";
  otpauthInput.value = "";
  const baseData = {
    name: key.name,
    type: key.type as KeyType,
    value: "",
    description: key.description,
    accountType: "",
    username: "",
    database: "",
    password: "",
    privateKey: "",
    publicKey: "",
    totpSecret: "",
    totpDigits: 6,
    totpPeriod: 30,
    totpAlgorithm: "SHA1",
    totpIssuer: "",
    totpAccount: "",
  };

  // 根据类型解析 value
  if (key.type === "database") {
    try {
      const parsed: DatabaseValue = JSON.parse(key.value);
      baseData.accountType = parsed.accountType || "";
      baseData.username = parsed.username || "";
      baseData.database = parsed.database || "";
      baseData.password = parsed.password || "";
    } catch {
      baseData.password = "";
    }
  } else if (key.type === "secret") {
    try {
      const parsed: SecretValue = JSON.parse(key.value);
      baseData.privateKey = parsed.privateKey || "";
      baseData.publicKey = parsed.publicKey || "";
    } catch {
      baseData.privateKey = "";
    }
  } else if (key.type === "totp") {
    try {
      const parsed: TotpValue = JSON.parse(key.value);
      baseData.totpSecret = parsed.secret || "";
      baseData.totpDigits = parsed.digits || 6;
      baseData.totpPeriod = parsed.period || 30;
      baseData.totpAlgorithm = parsed.algorithm || "SHA1";
      baseData.totpIssuer = parsed.issuer || "";
      baseData.totpAccount = parsed.account || "";
    } catch {
      baseData.totpSecret = "";
    }
  } else {
    baseData.value = key.value;
  }

  formData.value = baseData;
};

// 构建要保存的 value 值
const buildValue = (): string => {
  const type = formData.value.type;

  if (type === "database") {
    const databaseValue: DatabaseValue = {
      accountType: formData.value.accountType.trim(),
      username: formData.value.username.trim(),
      database: formData.value.database.trim(),
      password: formData.value.password,
    };
    return JSON.stringify(databaseValue);
  } else if (type === "secret") {
    const secretValue: SecretValue = {
      privateKey: formData.value.privateKey.trim(),
      publicKey: formData.value.publicKey.trim(),
    };
    return JSON.stringify(secretValue);
  } else if (type === "totp") {
    const totpValue: TotpValue = {
      secret: formData.value.totpSecret.trim().replace(/\s+/g, ""),
      digits: formData.value.totpDigits,
      period: formData.value.totpPeriod,
      algorithm: formData.value.totpAlgorithm,
      issuer: formData.value.totpIssuer.trim(),
      account: formData.value.totpAccount.trim(),
    };
    return JSON.stringify(totpValue);
  } else {
    return formData.value.value;
  }
};

// 保存：先校验，通过后交给父组件保存，父组件在保存成功后再关闭对话框
const handleSave = async () => {
  if (!formRef.value) return;

  try {
    await formRef.value.validate();
  } catch {
    ElMessage.error("请检查表单填写是否完整");
    return;
  }

  const valueToSave = buildValue();
  const keyData: Partial<KeyItem> = {
    name: formData.value.name.trim(),
    type: formData.value.type,
    value: valueToSave,
    description: formData.value.description.trim(),
  };

  // 编辑模式需要保留 id 和 createdAt
  if (isEdit.value && props.editKey) {
    keyData.id = props.editKey.id;
    keyData.createdAt = props.editKey.createdAt;
    keyData.updatedAt = Date.now();
  }

  emit("save", { isEdit: isEdit.value, keyData });
};

// ===== TOTP 辅助 =====

// 生成随机 Base32 密钥
const genRandomSecret = async () => {
  try {
    formData.value.totpSecret = await TotpService.NewTotpSecret();
  } catch (e) {
    ElMessage.error("生成失败: " + getErrorMessage(e));
  }
};

// 解析 otpauth:// 链接并填充表单
const parseOtpauth = async () => {
  const uri = otpauthInput.value.trim();
  if (!uri) {
    ElMessage.warning("请先粘贴 otpauth:// 链接");
    return;
  }
  otpauthParsing.value = true;
  try {
    const params = await TotpService.ParseOtpauthUri(uri);
    if (!params) return;
    formData.value.totpSecret = params.secret;
    formData.value.totpDigits = params.digits || 6;
    formData.value.totpPeriod = params.period || 30;
    formData.value.totpAlgorithm = params.algorithm || "SHA1";
    formData.value.totpIssuer = params.issuer || "";
    formData.value.totpAccount = params.account || "";
    otpauthInput.value = "";
    ElMessage.success("解析成功");
  } catch (e) {
    ElMessage.error("解析失败: " + getErrorMessage(e));
  } finally {
    otpauthParsing.value = false;
  }
};

// ===== SSH 密钥对生成 =====

const generateSshKey = async () => {
  sshGenerating.value = true;
  try {
    const pair = await SshService.GenerateKeyPair({
      algorithm: sshAlgorithm.value,
      bits: sshAlgorithm.value === "rsa" ? sshBits.value : 0,
      comment: sshComment.value.trim() || formData.value.name.trim(),
    });
    if (!pair) return;
    formData.value.privateKey = pair.privateKey;
    formData.value.publicKey = pair.publicKey;
    sshFingerprint.value = pair.fingerprint;
    ElMessage.success("已生成 SSH 密钥对");
  } catch (e) {
    ElMessage.error("生成失败: " + getErrorMessage(e));
  } finally {
    sshGenerating.value = false;
  }
};

// 取消
const handleCancel = () => {
  visible.value = false;
};
</script>

<template>
  <el-dialog
    v-model="visible"
    :title="isEdit ? '编辑密钥' : '新增密钥'"
    width="90%"
    class="key-dialog"
    destroy-on-close
  >
    <el-form ref="formRef" :model="formData" :rules="rules" label-position="top">
      <el-form-item label="名称" prop="name">
        <el-input v-model="formData.name" placeholder="例如：OpenAI API Key" />
      </el-form-item>

      <el-form-item label="类型">
        <el-radio-group v-model="formData.type" @change="onTypeChange">
          <el-radio-button
            v-for="t in keyTypes"
            :key="t.value"
            :label="t.value"
          >
            {{ t.label }}
          </el-radio-button>
        </el-radio-group>
      </el-form-item>

      <!-- 数据库类型输入 -->
      <template v-if="formData.type === 'database'">
        <el-form-item label="账号类型" prop="accountType">
          <el-input
            v-model="formData.accountType"
            placeholder="例如：MySQL、PostgreSQL..."
          />
        </el-form-item>
        <el-form-item label="账号" prop="username">
          <el-input v-model="formData.username" placeholder="输入账号..." />
        </el-form-item>
        <el-form-item label="数据库" prop="database">
          <el-input
            v-model="formData.database"
            placeholder="输入数据库名称..."
          />
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input
            v-model="formData.password"
            type="password"
            show-password
            placeholder="输入密码..."
          />
        </el-form-item>
      </template>

      <!-- 密钥类型输入 -->
      <template v-else-if="formData.type === 'secret'">
        <!-- SSH 密钥对生成 -->
        <div class="ssh-gen-card">
          <div class="ssh-gen-title">
            <span class="i-mdi-key-star"></span>
            <span>生成 SSH 密钥对</span>
            <span class="ssh-gen-hint">生成后自动填入下方字段</span>
          </div>
          <div class="ssh-gen-form">
            <el-radio-group v-model="sshAlgorithm" size="small">
              <el-radio-button label="ed25519">Ed25519（推荐）</el-radio-button>
              <el-radio-button label="rsa">RSA</el-radio-button>
            </el-radio-group>
            <el-select
              v-if="sshAlgorithm === 'rsa'"
              v-model="sshBits"
              size="small"
              class="ssh-bits"
            >
              <el-option :value="2048" label="2048 位" />
              <el-option :value="3072" label="3072 位" />
              <el-option :value="4096" label="4096 位" />
            </el-select>
            <el-input
              v-model="sshComment"
              size="small"
              placeholder="备注（默认取名称）"
              class="ssh-comment"
            />
            <el-button
              type="primary"
              size="small"
              :loading="sshGenerating"
              @click="generateSshKey"
            >
              生成
            </el-button>
          </div>
          <div v-if="sshFingerprint" class="ssh-fingerprint mono">
            指纹 {{ sshFingerprint }}
          </div>
        </div>

        <el-form-item prop="privateKey">
          <template #label>
            <span class="label-row">
              私钥
              <CopyButton :text="formData.privateKey" size="small" />
              <el-button
                link
                type="primary"
                size="small"
                @click="showPrivateKey = !showPrivateKey"
              >
                {{ showPrivateKey ? "隐藏明文" : "显示明文" }}
              </el-button>
            </span>
          </template>
          <el-input
            v-model="privateKeyInput"
            type="textarea"
            :rows="4"
            :readonly="!showPrivateKey && !!formData.privateKey"
            placeholder="输入私钥..."
            @focus="onPrivateKeyFocus"
          />
        </el-form-item>
        <el-form-item>
          <template #label>
            <span class="label-row">
              公钥（可选）
              <CopyButton :text="formData.publicKey" size="small" />
              <el-button
                link
                type="primary"
                size="small"
                @click="showPublicKey = !showPublicKey"
              >
                {{ showPublicKey ? "隐藏明文" : "显示明文" }}
              </el-button>
            </span>
          </template>
          <el-input
            v-model="publicKeyInput"
            type="textarea"
            :rows="4"
            :readonly="!showPublicKey && !!formData.publicKey"
            placeholder="输入公钥（可选）..."
            @focus="onPublicKeyFocus"
          />
        </el-form-item>
      </template>

      <!-- TOTP 类型输入 -->
      <template v-else-if="formData.type === 'totp'">
        <div class="otpauth-import">
          <el-input
            v-model="otpauthInput"
            placeholder="粘贴 otpauth://totp/... 链接一键导入"
            clearable
          />
          <el-button :loading="otpauthParsing" @click="parseOtpauth">解析</el-button>
        </div>

        <el-form-item label="密钥（Base32）" prop="totpSecret">
          <el-input
            v-model="formData.totpSecret"
            placeholder="输入或生成 Base32 密钥..."
            class="mono-input"
          >
            <template #append>
              <el-button @click="genRandomSecret">随机生成</el-button>
            </template>
          </el-input>
        </el-form-item>

        <div class="totp-grid">
          <el-form-item label="服务方">
            <el-input v-model="formData.totpIssuer" placeholder="例如：GitHub" />
          </el-form-item>
          <el-form-item label="账号">
            <el-input v-model="formData.totpAccount" placeholder="例如：ken@example.com" />
          </el-form-item>
          <el-form-item label="位数">
            <el-select v-model="formData.totpDigits">
              <el-option :value="6" label="6 位" />
              <el-option :value="8" label="8 位" />
            </el-select>
          </el-form-item>
          <el-form-item label="周期">
            <el-select v-model="formData.totpPeriod">
              <el-option :value="30" label="30 秒" />
              <el-option :value="60" label="60 秒" />
            </el-select>
          </el-form-item>
          <el-form-item label="算法">
            <el-select v-model="formData.totpAlgorithm">
              <el-option value="SHA1" label="SHA1（默认）" />
              <el-option value="SHA256" label="SHA256" />
              <el-option value="SHA512" label="SHA512" />
            </el-select>
          </el-form-item>
          <el-form-item label="当前验证码">
            <div class="totp-preview">
              <TotpCode v-if="totpPreview" :value="totpPreview" size="lg" show-copy />
              <span v-else class="totp-preview-hint">填入密钥后实时预览</span>
            </div>
          </el-form-item>
        </div>
      </template>

      <!-- 其他类型输入 -->
      <template v-else>
        <el-form-item prop="value">
          <template #label>
            <span class="label-row">
              密钥值
              <PasswordQuickGen @generate="(pwd: string) => (formData.value = pwd)" />
            </span>
          </template>
          <el-input
            v-model="formData.value"
            type="textarea"
            :rows="3"
            placeholder="输入密钥值..."
          />
        </el-form-item>
      </template>

      <el-form-item label="描述">
        <el-input
          v-model="formData.description"
          placeholder="可选：添加描述信息"
        />
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="handleCancel">取消</el-button>
      <el-button type="primary" @click="handleSave">
        {{ isEdit ? "保存" : "添加" }}
      </el-button>
    </template>
  </el-dialog>
</template>


<style scoped>
/* 对话框容器 */
.key-dialog :deep(.el-dialog) {
  max-width: 560px;
  border-radius: 16px;
  overflow: hidden;
  background-color: var(--app-surface);
  box-shadow: var(--app-shadow-lg);
}

/* 对话框头部 */
.key-dialog :deep(.el-dialog__header) {
  padding: 20px 24px;
  margin-right: 0;
  border-bottom: 1px solid var(--app-border);
}
.key-dialog :deep(.el-dialog__title) {
  font-size: 16px;
  font-weight: 600;
  color: var(--app-text-primary);
  letter-spacing: -0.01em;
}
.key-dialog :deep(.el-dialog__headerbtn) {
  width: 32px;
  height: 32px;
  top: 16px;
  right: 16px;
  border-radius: 8px;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
}
.key-dialog :deep(.el-dialog__headerbtn:hover) {
  background-color: var(--app-surface-secondary);
  color: var(--el-color-primary);
}

/* 对话框主体 */
.key-dialog :deep(.el-dialog__body) {
  padding: 20px 24px;
}

/* 表单 */
.key-dialog :deep(.el-form-item__label) {
  color: var(--app-text-secondary);
  font-weight: 500;
  padding-bottom: 6px;
  line-height: 1.4;
}

/* 输入框 */
.key-dialog :deep(.el-input__wrapper) {
  background-color: var(--app-surface-secondary);
  border-radius: 12px;
  box-shadow: 0 0 0 1px transparent inset;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
}
.key-dialog :deep(.el-input__wrapper:hover) {
  box-shadow: 0 0 0 1px var(--app-border) inset;
}
.key-dialog :deep(.el-input__wrapper.is-focus) {
  box-shadow: 0 0 0 1px var(--el-color-primary) inset;
  background-color: var(--app-surface);
}
.key-dialog :deep(.el-input__inner) {
  color: var(--app-text-primary);
}
.key-dialog :deep(.el-input__inner::placeholder) {
  color: var(--app-text-secondary);
  opacity: 0.7;
}

/* 文本域 */
.key-dialog :deep(.el-textarea__inner) {
  background-color: var(--app-surface-secondary);
  border: 1px solid transparent;
  border-radius: 12px;
  padding: 12px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
  line-height: 1.6;
  color: var(--app-text-primary);
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
}
.key-dialog :deep(.el-textarea__inner::placeholder) {
  color: var(--app-text-secondary);
  opacity: 0.7;
}
.key-dialog :deep(.el-textarea__inner:hover) {
  border-color: var(--app-border);
}
.key-dialog :deep(.el-textarea__inner:focus) {
  border-color: var(--el-color-primary);
  background-color: var(--app-surface);
}

/* 表单标签行（标签 + 明文切换按钮） */
.label-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

/* 密码框眼睛图标 */
.key-dialog :deep(.el-input__password) {
  color: var(--app-text-secondary);
}
.key-dialog :deep(.el-input__password:hover) {
  color: var(--el-color-primary);
}

/* 单选按钮组 - 分段控制器风格 */
.key-dialog :deep(.el-radio-group) {
  @apply p-1 rounded-xl flex flex-wrap gap-1;
  background-color: var(--app-surface-secondary);
  border: 1px solid var(--app-border);
}
.key-dialog :deep(.el-radio-button__inner) {
  border: none;
  border-left: none;
  background-color: transparent;
  color: var(--app-text-secondary);
  border-radius: 10px;
  box-shadow: none;
  padding: 8px 16px;
  font-weight: 500;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
}
.key-dialog :deep(.el-radio-button:first-child .el-radio-button__inner),
.key-dialog :deep(.el-radio-button:last-child .el-radio-button__inner) {
  border-radius: 10px;
}
.key-dialog :deep(.el-radio-button__inner:hover) {
  color: var(--app-text-primary);
}
.key-dialog :deep(.el-radio-button__original-radio:checked + .el-radio-button__inner) {
  background-color: var(--app-surface);
  color: var(--el-color-primary);
  box-shadow: var(--app-shadow-sm);
}

/* 底部 */
.key-dialog :deep(.el-dialog__footer) {
  padding: 16px 24px;
  border-top: 1px solid var(--app-border);
}
.key-dialog :deep(.el-dialog__footer .el-button) {
  border-radius: 12px;
  padding: 10px 20px;
  font-weight: 500;
}
.key-dialog :deep(.el-dialog__footer .el-button--primary) {
  border: none;
}

/* ===== TOTP 表单 ===== */
.otpauth-import {
  @apply flex gap-2 mb-4 p-3 rounded-xl;
  background-color: var(--app-surface-secondary);
  border: 1px dashed var(--app-border);
}
.totp-grid {
  @apply grid grid-cols-1 gap-x-4 md:grid-cols-2;
}
.totp-preview {
  @apply h-8 flex items-center;
}
.totp-preview-hint {
  @apply text-xs;
  color: var(--app-text-secondary);
  opacity: 0.7;
}
.mono-input :deep(.el-input__inner) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  letter-spacing: 0.03em;
}

/* ===== SSH 密钥对生成卡片 ===== */
.ssh-gen-card {
  @apply mb-4 p-3 rounded-xl flex flex-col gap-2.5;
  background-color: var(--app-surface-secondary);
  border: 1px dashed var(--app-border);
}
.ssh-gen-title {
  @apply flex items-center gap-1.5 text-xs font-semibold;
  color: var(--app-text-primary);
}
.ssh-gen-title .i-mdi-key-star {
  font-size: 14px;
  color: var(--el-color-primary);
}
.ssh-gen-hint {
  @apply font-normal;
  color: var(--app-text-secondary);
  opacity: 0.8;
}
.ssh-gen-form {
  @apply flex flex-wrap items-center gap-2;
}
.ssh-bits {
  width: 104px;
}
.ssh-comment {
  flex: 1;
  min-width: 140px;
}
.ssh-fingerprint {
  @apply text-xs px-2 py-1 rounded-lg break-all;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  color: var(--app-text-secondary);
  background-color: var(--app-surface);
}
</style>
