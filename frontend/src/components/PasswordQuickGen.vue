<script setup lang="ts">
import { reactive, ref } from "vue";
import { ElMessage } from "element-plus";
import { MagicStick } from "@element-plus/icons-vue";
import {
  generatePassword,
  DEFAULT_PASSWORD_OPTIONS,
} from "../utils/password";

const emit = defineEmits<{
  (e: "generate", password: string): void;
}>();

// 快速生成用独立选项状态，不影响工具页
const options = reactive({ ...DEFAULT_PASSWORD_OPTIONS, length: 24 });
const popoverVisible = ref(false);

const handleGenerate = () => {
  try {
    const pwd = generatePassword(options);
    emit("generate", pwd);
    popoverVisible.value = false;
  } catch (e) {
    ElMessage.warning((e as Error).message);
  }
};
</script>

<template>
  <el-popover v-model:visible="popoverVisible" width="280" trigger="click">
    <template #reference>
      <el-button link type="primary" size="small" :icon="MagicStick">
        随机生成
      </el-button>
    </template>

    <div class="quick-gen">
      <div class="row">
        <span class="label">长度</span>
        <div class="length-row">
          <el-slider
            v-model="options.length"
            :min="8"
            :max="64"
            show-input
            :show-input-controls="false"
            input-size="small"
            class="length-slider"
          />
        </div>
      </div>

      <div class="row">
        <span class="label">字符</span>
        <div class="charset-row">
          <el-checkbox v-model="options.lowercase" size="small">小写</el-checkbox>
          <el-checkbox v-model="options.uppercase" size="small">大写</el-checkbox>
          <el-checkbox v-model="options.numbers" size="small">数字</el-checkbox>
          <el-checkbox v-model="options.symbols" size="small">符号</el-checkbox>
        </div>
      </div>

      <div class="row">
        <span class="label">选项</span>
        <el-checkbox v-model="options.excludeAmbiguous" size="small">
          排除易混淆字符 (0O1lI)
        </el-checkbox>
      </div>

      <el-button type="primary" size="small" class="gen-btn" @click="handleGenerate">
        生成并填入
      </el-button>
    </div>
  </el-popover>
</template>

<style scoped>
.quick-gen {
  @apply flex flex-col gap-2;
}
.row {
  @apply flex items-start gap-2;
}
.label {
  @apply text-xs text-right flex-shrink-0 pt-1 w-8;
  color: var(--app-text-secondary);
}
.length-row {
  flex: 1;
  min-width: 0;
}
.length-row :deep(.el-input-number) {
  width: 52px;
}
.charset-row {
  @apply flex flex-wrap gap-x-2;
}
.gen-btn {
  align-self: stretch;
}
</style>
