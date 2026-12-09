<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { Dialogs } from "@wailsio/runtime";
import * as FileService from "../../bindings/github.com/anAI9527/baidupanTools/internal/app/fileservice";
import type {
  CloudEntry,
  FileOperationResult,
  ShareResult,
} from "../../bindings/github.com/anAI9527/baidupanTools/internal/app/models";
import DirectoryList from "./DirectoryList.vue";
import FileActionPanel from "./FileActionPanel.vue";
import FileOperationTable from "./FileOperationTable.vue";

const directory = ref("/");
const entries = ref<CloudEntry[]>([]);
const page = ref(0);
const hasMore = ref(false);
const loadingMore = ref(false);
const selectedPaths = ref<string[]>([]);
const searchKeyword = ref("");
const searchRecursive = ref(false);
const searchActive = ref(false);
const busy = ref(false);
const message = ref("");
const messageKind = ref<"info" | "error">("info");
const shareResult = ref<ShareResult | null>(null);
const operationResult = ref<FileOperationResult | null>(null);
const pageSize = 50;

const selectedEntries = computed(() => entries.value.filter((entry) => selectedPaths.value.includes(entry.path)));

function showError(error: unknown) {
  messageKind.value = "error";
  message.value = error instanceof Error ? error.message : String(error);
}

watch(entries, (items) => {
  const paths = new Set(items.map((item) => item.path));
  selectedPaths.value = selectedPaths.value.filter((path) => paths.has(path));
});

async function loadEntries(reset = true) {
  searchActive.value = false;
  if (reset) busy.value = true;
  else loadingMore.value = true;
  try {
    const response = await FileService.ListEntriesPage(directory.value, reset ? 1 : page.value + 1, pageSize);
    const incoming = response.entries ?? [];
    if (reset) {
      entries.value = incoming;
      selectedPaths.value = [];
      operationResult.value = null;
    } else {
      const existing = new Set(entries.value.map((entry) => entry.path));
      entries.value.push(...incoming.filter((entry) => !existing.has(entry.path)));
    }
    page.value = response.page;
    hasMore.value = response.hasMore;
    messageKind.value = "info";
    message.value = `已读取 ${entries.value.length} 项`;
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
    loadingMore.value = false;
  }
}

async function searchFiles() {
  if (!searchKeyword.value.trim()) return;
  busy.value = true;
  try {
    entries.value = (await FileService.SearchFiles(directory.value, searchKeyword.value, searchRecursive.value)) ?? [];
    searchActive.value = true;
    page.value = 0;
    hasMore.value = false;
    selectedPaths.value = [];
    operationResult.value = null;
    messageKind.value = "info";
    message.value = `搜索到 ${entries.value.length} 个文件`;
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

async function refreshCurrent() {
  if (searchActive.value) await searchFiles();
  else await loadEntries(true);
}

async function openDirectory(entry: CloudEntry) {
  directory.value = entry.path;
  await loadEntries(true);
}

async function navigateToPath(path: string) {
  directory.value = path;
  await loadEntries(true);
}

function togglePath(path: string) {
  selectedPaths.value = selectedPaths.value.includes(path)
    ? selectedPaths.value.filter((item) => item !== path)
    : [...selectedPaths.value, path];
  shareResult.value = null;
}

function toggleAll() {
  selectedPaths.value = selectedPaths.value.length === entries.value.length
    ? []
    : entries.value.map((entry) => entry.path);
  shareResult.value = null;
}

async function renameEntry(source: string, newName: string) {
  busy.value = true;
  try {
    await FileService.RenameEntry(source, newName);
    message.value = "名称修改成功";
    messageKind.value = "info";
    await refreshCurrent();
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

async function deleteSelected(paths: string[]) {
  busy.value = true;
  try {
    const outcome = await FileService.DeleteSelected(paths);
    await refreshCurrent();
    operationResult.value = outcome;
    messageKind.value = outcome.failedCount > 0 ? "error" : "info";
    message.value = `删除完成：成功 ${outcome.successCount}，失败 ${outcome.failedCount}`;
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

async function moveSelected(paths: string[], targetDirectory: string) {
  busy.value = true;
  try {
    const outcome = await FileService.MoveSelected(paths, targetDirectory);
    await refreshCurrent();
    operationResult.value = outcome;
    messageKind.value = outcome.failedCount > 0 ? "error" : "info";
    const created = outcome.targetCreated ? "，目标目录已自动创建" : "";
    message.value = `移动完成：成功 ${outcome.successCount}，失败 ${outcome.failedCount}${created}`;
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

async function shareSelected(paths: string[], period: number) {
  busy.value = true;
  try {
    shareResult.value = await FileService.ShareSelected(paths, period);
    message.value = "分享链接已生成";
    messageKind.value = "info";
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

async function exportNames(fullPath: boolean, recursive: boolean) {
  try {
    const destination = await Dialogs.SaveFile({
      Title: "导出文件名列表",
      Filename: "baidupan-filenames.txt",
      Filters: [{ DisplayName: "Text files", Pattern: "*.txt" }],
    });
    if (!destination) return;
    busy.value = true;
    const count = await FileService.ExportNames(directory.value, fullPath, recursive, destination);
    message.value = `已导出 ${count} 个文件名`;
    messageKind.value = "info";
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

onMounted(() => loadEntries(true));
</script>

<template>
  <section class="workspace-view" aria-labelledby="file-management-title">
    <header class="workspace-heading">
      <div>
        <p class="workspace-path">工作区 / 文件管理</p>
        <h1 id="file-management-title">文件管理</h1>
        <p>浏览、搜索和管理百度网盘中的文件和文件夹。</p>
      </div>
      <span class="file-total">{{ entries.length }} 个条目</span>
    </header>

    <p v-if="message" class="notice" :class="messageKind" role="status" aria-live="polite">{{ message }}</p>

    <section class="setup-panel" aria-labelledby="file-browse-title">
      <h2 id="file-browse-title" class="sr-only">目录浏览和搜索</h2>
      <div class="file-browse-controls">
        <label class="field">
          <span>当前目录</span>
          <input v-model="directory" type="text" :disabled="busy" @keyup.enter="loadEntries(true)" />
        </label>
        <button class="button secondary" type="button" :disabled="busy" @click="loadEntries(true)">读取目录</button>
        <label class="field">
          <span>搜索文件名</span>
          <input v-model="searchKeyword" type="search" :disabled="busy" @keyup.enter="searchFiles" />
        </label>
        <label class="check-inline"><input v-model="searchRecursive" type="checkbox" /><span>递归搜索</span></label>
        <button class="button primary" type="button" :disabled="busy || !searchKeyword.trim()" @click="searchFiles">搜索</button>
        <button v-if="searchActive" class="button secondary" type="button" :disabled="busy" @click="loadEntries(true)">返回目录</button>
      </div>
    </section>

    <FileActionPanel
      :directory="directory"
      :selected-entries="selectedEntries"
      :busy="busy"
      :share-result="shareResult"
      @rename="renameEntry"
      @delete="deleteSelected"
      @move="moveSelected"
      @share="shareSelected"
      @export="exportNames"
      @clear-share="shareResult = null"
    />

    <DirectoryList
      :directory="directory"
      :entries="entries"
      :has-more="hasMore"
      :loading-more="loadingMore"
      selectable
      :selected-paths="selectedPaths"
      @open="openDirectory"
      @navigate="navigateToPath"
      @toggle="togglePath"
      @toggle-all="toggleAll"
      @load-more="loadEntries(false)"
    />

    <FileOperationTable :result="operationResult" />
  </section>
</template>
