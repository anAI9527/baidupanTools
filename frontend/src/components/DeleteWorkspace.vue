<script setup lang="ts">
import { computed, ref } from "vue";
import * as DeleteService from "../../bindings/github.com/anAI9527/baidupanTools/internal/app/deleteservice";
import type { DeletePreview, DeleteResult } from "../../bindings/github.com/anAI9527/baidupanTools/internal/app/models";
import { Mode } from "../../bindings/github.com/anAI9527/baidupanTools/internal/deleter/models";
import DeleteTable from "./DeleteTable.vue";

const directory = ref("/");
const mode = ref<Mode>(Mode.ModeSuffix);
const pattern = ref(".tmp");
const recursive = ref(false);
const includeDirectories = ref(false);
const preview = ref<DeletePreview | null>(null);
const result = ref<DeleteResult | null>(null);
const selectedPaths = ref<string[]>([]);
const confirmed = ref(false);
const busy = ref(false);
const message = ref("");
const messageKind = ref<"info" | "error">("info");

const canPreview = computed(() => directory.value.trim() !== "" && pattern.value.trim() !== "" && !busy.value);
const canDelete = computed(() => !busy.value && confirmed.value && selectedPaths.value.length > 0);
const resultItems = computed(() => result.value?.items ?? []);
const previewItems = computed(() => preview.value?.items ?? []);
const selectedItems = computed(() => previewItems.value.filter((item) => selectedPaths.value.includes(item.path)));
const hasSelectedDirectories = computed(() => selectedItems.value.some((item) => item.isDir));

function showError(error: unknown) {
  messageKind.value = "error";
  message.value = error instanceof Error ? error.message : String(error);
}

async function buildPreview() {
  busy.value = true;
  confirmed.value = false;
  result.value = null;
  try {
    preview.value = await DeleteService.PreviewDelete(
      directory.value,
      mode.value,
      pattern.value,
      recursive.value,
      includeDirectories.value,
    );
    selectedPaths.value = [];
    messageKind.value = "info";
    message.value = `找到 ${preview.value.matchCount} 个待删除文件`;
  } catch (error) {
    preview.value = null;
    showError(error);
  } finally {
    busy.value = false;
  }
}

async function executeDelete() {
  if (!confirmed.value || selectedPaths.value.length === 0) return;
  busy.value = true;
  try {
    result.value = await DeleteService.ExecuteDelete(
      directory.value,
      mode.value,
      pattern.value,
      recursive.value,
      includeDirectories.value,
      selectedPaths.value,
    );
    preview.value = null;
    selectedPaths.value = [];
    confirmed.value = false;
    messageKind.value = result.value.failedCount > 0 ? "error" : "info";
    message.value = `删除完成：成功 ${result.value.successCount}，失败 ${result.value.failedCount}`;
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

function togglePath(path: string) {
  selectedPaths.value = selectedPaths.value.includes(path)
    ? selectedPaths.value.filter((item) => item !== path)
    : [...selectedPaths.value, path];
  confirmed.value = false;
}

function toggleAll() {
  selectedPaths.value = selectedPaths.value.length === previewItems.value.length
    ? []
    : previewItems.value.map((item) => item.path);
  confirmed.value = false;
}
</script>

<template>
  <section class="workspace-view" aria-labelledby="delete-title">
    <header class="workspace-heading">
      <div>
        <p class="workspace-path">工作区 / 批量删除</p>
        <h1 id="delete-title">批量删除</h1>
        <p>按后缀或正则匹配网盘文件，预览并确认后删除到回收站。</p>
      </div>
    </header>

    <p v-if="message" class="notice" :class="messageKind" role="status" aria-live="polite">{{ message }}</p>

    <section class="setup-panel" aria-labelledby="delete-setup-title">
      <h2 id="delete-setup-title" class="sr-only">删除设置</h2>
      <div class="delete-controls">
        <label class="field">
          <span>百度网盘目录</span>
          <input v-model="directory" type="text" placeholder="/我的资源" :disabled="busy" />
        </label>
        <label class="field">
          <span>匹配方式</span>
          <select v-model="mode" :disabled="busy">
            <option :value="Mode.ModeSuffix">后缀匹配</option>
            <option :value="Mode.ModeRegex">正则匹配</option>
          </select>
        </label>
        <label class="field">
          <span>{{ mode === Mode.ModeSuffix ? "文件后缀" : "正则表达式" }}</span>
          <input v-model="pattern" type="text" :disabled="busy" :placeholder="mode === Mode.ModeSuffix ? '.tmp' : '\\.(tmp|log)$'" />
        </label>
        <button class="button primary" type="button" :disabled="!canPreview" @click="buildPreview">
          {{ busy ? "处理中…" : "生成删除预览" }}
        </button>
      </div>
      <div class="delete-options">
        <label class="check-inline">
          <input v-model="recursive" type="checkbox" :disabled="busy" />
          <span>递归处理子目录</span>
        </label>
        <label class="check-inline">
          <input v-model="includeDirectories" type="checkbox" :disabled="busy" />
          <span>包含目录</span>
        </label>
        <p class="helper">勾选目录后会递归删除目录及全部内容；删除项进入百度网盘回收站。</p>
      </div>
    </section>

    <section v-if="preview" class="panel" aria-labelledby="delete-preview-title">
      <div class="section-heading">
        <div>
          <h2 id="delete-preview-title">待删除预览</h2>
          <p class="section-subtitle">共 {{ preview.matchCount }} 个文件</p>
        </div>
      </div>
      <p class="delete-warning">删除操作不可在此页面撤销，请确认匹配范围。</p>
      <DeleteTable
        :items="previewItems"
        selectable
        :selected-paths="selectedPaths"
        @toggle="togglePath"
        @toggle-all="toggleAll"
      />
      <div class="delete-confirm">
        <label class="check-inline">
          <input v-model="confirmed" type="checkbox" :disabled="busy || selectedPaths.length === 0" />
          <span>确认删除已勾选的 {{ selectedPaths.length }} 个项目</span>
        </label>
        <p v-if="hasSelectedDirectories" class="delete-warning">已选择目录，目录中的全部内容也会被删除。</p>
        <button class="button danger" type="button" :disabled="!canDelete" @click="executeDelete">
          {{ busy ? "正在删除…" : "执行删除" }}
        </button>
      </div>
    </section>

    <section v-if="result" class="panel" aria-labelledby="delete-result-title">
      <div class="section-heading">
        <div>
          <h2 id="delete-result-title">删除结果</h2>
          <p class="section-subtitle">成功 {{ result.successCount }}，失败 {{ result.failedCount }}</p>
        </div>
      </div>
      <DeleteTable :items="resultItems" />
    </section>
  </section>
</template>
