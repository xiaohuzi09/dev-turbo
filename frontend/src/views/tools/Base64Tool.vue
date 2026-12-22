<script setup lang="ts">
import { ref, watch } from "vue";
import { ElMessage } from "element-plus";
import { Delete } from "@element-plus/icons-vue";
import ToolPage from "@/components/ToolPage.vue";
import CopyButton from "@/components/CopyButton.vue";
import { base64Encode, base64Decode } from "@/utils";

const input = ref<string>("");
const output = ref<string>("");

const encode = () => {
  if (!input.value) {
    output.value = "";
    return;
  }
  const encoded = base64Encode(input.value);
  if (!encoded) {
    ElMessage.error("编码失败");
  }
  output.value = encoded;
};

const decode = () => {
  if (!input.value) {
    output.value = "";
    return;
  }
  const decoded = base64Decode(input.value.trim());
  if (!decoded && input.value.trim()) {
    ElMessage.error("解码失败：不是合法的 Base64 字符串");
  }
  output.value = decoded;
};

const clear = () => {
  input.value = "";
  output.value = "";
};

// 防抖实时编码
let timer: ReturnType<typeof setTimeout> | null = null;
watch(input, (val) => {
  if (timer) clearTimeout(timer);
  timer = setTimeout(() => {
    if (val) encode();
    else output.value = "";
  }, 200);
});
</script>

<template>
<ToolPage
    title="Base64 编解码"
    description="Base64 编码与解码，正确支持 UTF-8（中文）"
    icon="i-mdi-swap-horizontal"
  >
    <div class="tool-bar">
      <div class="tool-bar-group">
        <el-button type="primary" @click="encode">编码</el-button>
        <el-button @click="decode">解码</el-button>
      </div>
      <div class="spacer"></div>
      <el-button text :icon="Delete" @click="clear">清空</el-button>
    </div>

    <div class="panes">
      <div class="panel panel-focus">
        <div class="panel-head">
          <span class="panel-title">输入</span>
        </div>
        <div class="panel-body">
          <el-input
            v-model="input"
            type="textarea"
            resize="none"
            placeholder="输入要编码 / 解码的文本"
            class="panel-fill-input mono"
          />
        </div>
      </div>
      <div class="panel">
        <div class="panel-head">
          <span class="panel-title">输出</span>
          <div class="panel-actions" v-if="output">
            <CopyButton :text="output" size="small" />
          </div>
        </div>
        <div class="panel-body">
          <el-input
            v-model="output"
            type="textarea"
            resize="none"
            readonly
            placeholder="结果将显示在这里"
            class="panel-fill-input mono"
          />
        </div>
      </div>
    </div>
  </ToolPage>
</template>

<style scoped>
.panes {
  @apply grid grid-cols-1 md:grid-cols-2 gap-3 flex-1 min-h-0;
}
</style>
