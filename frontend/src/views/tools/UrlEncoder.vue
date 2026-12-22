<script setup lang="ts">
import { ref, watch } from "vue";
import { ElMessage } from "element-plus";
import { Delete } from "@element-plus/icons-vue";
import ToolPage from "@/components/ToolPage.vue";
import CopyButton from "@/components/CopyButton.vue";

const input = ref<string>("");
const output = ref<string>("");
// encodeURIComponent 会编码更多字符（包括 :/?# 等），encodeURI 保留 URL 结构
const mode = ref<"component" | "uri">("component");

const encode = () => {
  if (!input.value) {
    output.value = "";
    return;
  }
  try {
    output.value =
      mode.value === "component"
        ? encodeURIComponent(input.value)
        : encodeURI(input.value);
  } catch {
    ElMessage.error("编码失败");
  }
};

const decode = () => {
  if (!input.value) {
    output.value = "";
    return;
  }
  try {
    output.value =
      mode.value === "component"
        ? decodeURIComponent(input.value)
        : decodeURI(input.value);
  } catch {
    ElMessage.error("解码失败：字符串包含非法的转义序列");
  }
};

// 将输出结果复用为输入，便于继续转换
const reuseOutput = () => {
  if (output.value) {
    input.value = output.value;
    output.value = "";
  }
};

const clear = () => {
  input.value = "";
  output.value = "";
};

// 防抖实时编码
let timer: ReturnType<typeof setTimeout> | null = null;
watch([input, mode], () => {
  if (timer) clearTimeout(timer);
  timer = setTimeout(() => {
    if (input.value) encode();
    else output.value = "";
  }, 200);
});
</script>

<template>
<ToolPage
    title="URL 编解码"
    description="encodeURI / encodeURIComponent 编码与解码"
    icon="i-mdi-link-variant"
  >
    <div class="tool-bar">
      <el-radio-group v-model="mode">
        <el-radio-button value="component">encodeURIComponent</el-radio-button>
        <el-radio-button value="uri">encodeURI</el-radio-button>
      </el-radio-group>
      <div class="tool-bar-group">
        <el-button type="primary" @click="encode">编码</el-button>
        <el-button @click="decode">解码</el-button>
      </div>
      <div class="spacer"></div>
      <div class="tool-bar-group">
        <el-button text @click="reuseOutput">作为输入</el-button>
        <el-button text :icon="Delete" @click="clear">清空</el-button>
      </div>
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
            placeholder="输入要编码 / 解码的 URL 或字符串"
            class="panel-fill-input mono"
          />
        </div>
      </div>
      <div class="panel">
        <div class="panel-head">
          <span class="panel-title">输出</span>
          <div class="panel-actions" v-if="output">
            <el-button text size="small" @click="reuseOutput">作为输入</el-button>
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
