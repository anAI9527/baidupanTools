<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import * as RenameService from "../../bindings/github.com/anAI9527/baidupanTools/internal/app/renameservice";
import type { CloudEntry, ExecutionResult } from "../../bindings/github.com/anAI9527/baidupanTools/internal/app/models";
import type { Preview, Rule } from "../../bindings/github.com/anAI9527/baidupanTools/internal/renamer/models";
import { ConflictPolicy, MatchMode, Scope } from "../../bindings/github.com/anAI9527/baidupanTools/internal/renamer/models";
import DirectoryList from "./DirectoryList.vue";
import PreviewTable from "./PreviewTable.vue";
import ResultTable from "./ResultTable.vue";

const directory = ref("/");
const entries = ref<CloudEntry[]>([]);
const page = ref(0);
const hasMore = ref(false);
const loadingMore = ref(false);
const matchMode = ref<MatchMode>(MatchMode.MatchLiteral);
const scope = ref<Scope>(Scope.ScopeStem);
const pattern = ref("");
const replacement = ref("");
const preview = ref<Preview | null>(null);
const policy = ref<ConflictPolicy>(ConflictPolicy.ConflictPolicyAutoSuffix);
const result = ref<ExecutionResult | null>(null);
const message = ref("");
const messageKind = ref<"info" | "error">("info");
const busy = ref(false);
const canPreview = computed(() => directory.value.trim() !== "" && pattern.value !== "" && !busy.value);
const pageSize = 50;

function currentRule(): Rule {
  return {
    matchMode: matchMode.value,
    scope: scope.value,
    pattern: pattern.value,
    replacement: replacement.value,
  };
}

function showError(error: unknown) {
  messageKind.value = "error";
  message.value = error instanceof Error ? error.message : String(error);
}

async function loadEntries(reset = true) {
  if (reset) busy.value = true;
  else loadingMore.value = true;
  try {
    const nextPage = reset ? 1 : page.value + 1;
    const response = await RenameService.ListEntriesPage(directory.value, nextPage, pageSize);
    const incoming = response.entries ?? [];
    if (reset) {
      entries.value = incoming;
      preview.value = null;
      result.value = null;
    } else {
      const existing = new Set(entries.value.map((entry) => entry.path));
      entries.value.push(...incoming.filter((entry) => !existing.has(entry.path)));
    }
    page.value = response.page;
    hasMore.value = response.hasMore;
    messageKind.value = "info";
    const folders = entries.value.filter((entry) => entry.isDir).length;
    message.value = `已读取 ${entries.value.length} 项：${folders} 个文件夹，${entries.value.length - folders} 个文件`;
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
    loadingMore.value = false;
  }
}

async function openDirectory(entry: CloudEntry) {
  directory.value = entry.path;
  await loadEntries(true);
}

async function navigateToPath(path: string) {
  directory.value = path;
  await loadEntries(true);
}

async function buildPreview() {
  busy.value = true;
  result.value = null;
  try {
    preview.value = await RenameService.PreviewRename(directory.value, currentRule());
    messageKind.value = preview.value.conflictCount > 0 ? "error" : "info";
    message.value = `预览已生成：${preview.value.readyCount} 项待执行，${preview.value.conflictCount} 项冲突`;
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

async function execute() {
  busy.value = true;
  try {
    result.value = await RenameService.ExecuteRename(directory.value, currentRule(), policy.value);
    const refreshed = await RenameService.ListEntriesPage(directory.value, 1, pageSize);
    entries.value = refreshed.entries ?? [];
    page.value = refreshed.page;
    hasMore.value = refreshed.hasMore;
    messageKind.value = result.value.failedCount > 0 ? "error" : "info";
    message.value = `执行完成：成功 ${result.value.successCount}，失败 ${result.value.failedCount}，跳过 ${result.value.skippedCount}`;
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

onMounted(() => loadEntries(true));
</script>

<template>
  <section class="workspace-view" aria-labelledby="workspace-title">
    <header class="workspace-heading">
      <div>
        <p class="workspace-path">工作区 / 批量改名</p>
        <h1 id="workspace-title">批量改名</h1>
        <p>对当前目录中的普通文件执行替换，确认预览后再写入网盘。</p>
      </div>
      <span class="file-total">{{ entries.length }} 个条目</span>
    </header>

    <p v-if="message" class="notice" :class="messageKind" role="status" aria-live="polite">{{ message }}</p>

    <section class="setup-panel" aria-labelledby="setup-title">
      <div class="setup-heading">
        <div><h2 id="setup-title">操作设置</h2><p>先定位目录，再定义替换规则。</p></div>
      </div>
      <div class="setup-grid">
        <form class="setup-block directory-block" @submit.prevent="loadEntries(true)">
          <label class="field">
            <span>百度网盘目录</span>
            <input v-model="directory" type="text" placeholder="/我的资源" :disabled="busy" />
          </label>
          <button class="button secondary" type="submit" :disabled="busy">读取文件</button>
        </form>

        <form class="setup-block rule-block" @submit.prevent="buildPreview">
          <div class="field-grid">
            <label class="field">
              <span>匹配方式</span>
              <select v-model="matchMode" :disabled="busy">
                <option :value="MatchMode.MatchLiteral">普通替换</option>
                <option :value="MatchMode.MatchRegex">正则替换</option>
              </select>
            </label>
            <label class="field">
              <span>作用范围</span>
              <select v-model="scope" :disabled="busy">
                <option :value="Scope.ScopeStem">文件名主体</option>
                <option :value="Scope.ScopeFull">完整文件名</option>
              </select>
            </label>
            <label class="field">
              <span>查找内容</span>
              <input v-model="pattern" type="text" :disabled="busy" required />
            </label>
            <label class="field">
              <span>替换为</span>
              <input v-model="replacement" type="text" :disabled="busy" placeholder="留空表示删除" />
            </label>
          </div>
          <div class="rule-footer">
            <p v-if="matchMode === MatchMode.MatchRegex" class="helper">Go RE2 语法，捕获组写作 $1。预览不受列表分页限制。</p>
            <span v-else class="helper">预览和改名会扫描当前目录全部文件，不受列表分页限制。</span>
            <button class="button primary" type="submit" :disabled="!canPreview">生成预览</button>
          </div>
        </form>
      </div>
    </section>

    <DirectoryList
      :directory="directory"
      :entries="entries"
      :has-more="hasMore"
      :loading-more="loadingMore"
      @open="openDirectory"
      @navigate="navigateToPath"
      @load-more="loadEntries(false)"
    />
    <PreviewTable
      :preview="preview"
      :policy="policy"
      :busy="busy"
      @update:policy="policy = $event"
      @execute="execute"
    />
    <ResultTable :result="result" />
  </section>
</template>
