<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from "vue";
import type { CloudEntry, ShareResult } from "../../bindings/github.com/anAI9527/baidupanTools/internal/app/models";

const props = defineProps<{
  directory: string;
  selectedEntries: CloudEntry[];
  busy: boolean;
  shareResult: ShareResult | null;
}>();

const emit = defineEmits<{
  rename: [source: string, newName: string];
  delete: [paths: string[]];
  move: [paths: string[], targetDirectory: string];
  share: [paths: string[], period: number];
  export: [fullPath: boolean, recursive: boolean];
  clearShare: [];
}>();

const newName = ref("");
const targetDirectory = ref("/");
const period = ref(0);
const exportFullPath = ref(false);
const exportRecursive = ref(false);
const deleteConfirmed = ref(false);
const shareCopied = ref(false);
const exportConfirmOpen = ref(false);
const exportConfirmButton = ref<HTMLButtonElement | null>(null);

const selectedPaths = computed(() => props.selectedEntries.map((entry) => entry.path));
const canOperate = computed(() => !props.busy && props.selectedEntries.length > 0);

watch(
  () => props.selectedEntries,
  (entries) => {
    newName.value = entries.length === 1 ? entries[0].name : "";
    deleteConfirmed.value = false;
    shareCopied.value = false;
  },
);

function rename() {
  if (props.selectedEntries.length === 1) {
    emit("rename", props.selectedEntries[0].path, newName.value);
  }
}

function requestExport() {
  if (!props.busy) exportConfirmOpen.value = true;
}

function closeExportConfirm() {
  if (!props.busy) exportConfirmOpen.value = false;
}

function confirmExport() {
  if (props.busy) return;
  exportConfirmOpen.value = false;
  emit("export", exportFullPath.value, exportRecursive.value);
}

function handleKeydown(event: KeyboardEvent) {
  if (event.key === "Escape") closeExportConfirm();
}

function cleanupExportDialog() {
  document.removeEventListener("keydown", handleKeydown);
  document.body.style.overflow = "";
}

watch(exportConfirmOpen, async (open) => {
  cleanupExportDialog();
  if (!open) return;
  document.addEventListener("keydown", handleKeydown);
  document.body.style.overflow = "hidden";
  await nextTick();
  exportConfirmButton.value?.focus();
});

onBeforeUnmount(cleanupExportDialog);

async function copyShare() {
  if (!props.shareResult) return;
  await navigator.clipboard.writeText(`${props.shareResult.link} 提取码: ${props.shareResult.password}`);
  shareCopied.value = true;
}
</script>

<template>
  <section class="panel file-actions" aria-labelledby="file-actions-title">
    <div class="section-heading">
      <div>
        <h2 id="file-actions-title">文件操作</h2>
        <p class="section-subtitle">已选择 {{ selectedEntries.length }} 项</p>
      </div>
    </div>

    <div class="file-action-grid">
      <form class="action-card" @submit.prevent="rename">
        <strong>修改名称</strong>
        <div class="action-inline">
          <label class="field compact-field">
            <span>新名称</span>
            <input v-model="newName" type="text" :disabled="!canOperate || selectedEntries.length !== 1 || busy" />
          </label>
          <button class="button secondary" type="submit" :disabled="!canOperate || selectedEntries.length !== 1 || !newName.trim()">
            修改
          </button>
        </div>
      </form>

      <form class="action-card" @submit.prevent="emit('move', selectedPaths, targetDirectory)">
        <strong>移动到目录</strong>
        <div class="action-inline">
          <label class="field compact-field">
            <span>目标目录</span>
            <input v-model="targetDirectory" type="text" placeholder="/目标目录" :disabled="!canOperate || busy" />
          </label>
          <button class="button secondary" type="submit" :disabled="!canOperate || !targetDirectory.trim()">移动</button>
        </div>
      </form>

      <form class="action-card" @submit.prevent="emit('share', selectedPaths, period)">
        <strong>生成分享链接</strong>
        <div class="action-inline">
          <label class="field compact-field">
            <span>有效天数（0=永久）</span>
            <input v-model.number="period" type="number" min="0" placeholder="0 表示永久" :disabled="!canOperate || busy" />
          </label>
          <button class="button secondary" type="submit" :disabled="!canOperate">生成</button>
        </div>
      </form>

      <form class="action-card danger-card" @submit.prevent="emit('delete', selectedPaths)">
        <strong>删除选中项目</strong>
        <div class="action-inline">
          <label class="check-inline">
            <input v-model="deleteConfirmed" type="checkbox" :disabled="!canOperate" />
            <span>确认删除</span>
          </label>
          <button class="button danger" type="submit" :disabled="!canOperate || !deleteConfirmed">删除</button>
        </div>
      </form>
    </div>

    <div class="export-row">
      <strong>导出文件名列表</strong>
      <label class="check-inline"><input v-model="exportFullPath" type="checkbox" /><span>使用完整路径</span></label>
      <label class="check-inline"><input v-model="exportRecursive" type="checkbox" /><span>递归子目录</span></label>
      <button class="button secondary" type="button" :disabled="busy" @click="requestExport">
        导出 TXT
      </button>
    </div>

    <div v-if="shareResult" class="share-result" role="status">
      <p><strong>分享链接：</strong><a :href="shareResult.link" target="_blank">{{ shareResult.link }}</a></p>
      <p><strong>提取码：</strong>{{ shareResult.password }}</p>
      <div class="dialog-actions">
        <button class="button secondary" type="button" @click="copyShare">{{ shareCopied ? "已复制" : "复制链接和提取码" }}</button>
        <button class="button secondary" type="button" @click="emit('clearShare')">关闭</button>
      </div>
    </div>
  </section>

  <div v-if="exportConfirmOpen" class="dialog-backdrop" @click.self="closeExportConfirm">
    <section class="account-dialog export-confirm-dialog" role="dialog" aria-modal="true" aria-labelledby="export-confirm-title">
      <div class="section-heading">
        <div>
          <h2 id="export-confirm-title">确认导出文件名列表</h2>
          <p class="section-subtitle">确认目录和范围后，再选择本地保存位置。</p>
        </div>
        <button class="icon-button" type="button" aria-label="关闭导出确认窗口" :disabled="busy" @click="closeExportConfirm">×</button>
      </div>

      <dl class="export-confirm-summary">
        <div>
          <dt>导出目录</dt>
          <dd class="export-directory">{{ directory || "/" }}</dd>
        </div>
        <div>
          <dt>文件名</dt>
          <dd>{{ exportFullPath ? "完整路径" : "仅文件名" }}</dd>
        </div>
        <div>
          <dt>处理范围</dt>
          <dd>{{ exportRecursive ? "包含子目录" : "仅当前目录" }}</dd>
        </div>
      </dl>

      <div class="dialog-actions">
        <button class="button secondary" type="button" :disabled="busy" @click="closeExportConfirm">取消</button>
        <button ref="exportConfirmButton" class="button primary" type="button" :disabled="busy" @click="confirmExport">
          继续并选择保存位置
        </button>
      </div>
    </section>
  </div>
</template>
