<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import * as RecycleService from "../../bindings/github.com/anAI9527/baidupanTools/internal/app/recycleservice";
import type { RecycleItem } from "../../bindings/github.com/anAI9527/baidupanTools/internal/app/models";
import { formatBytes } from "../format";

const entries = ref<RecycleItem[]>([]);
const page = ref(1);
const selectedIDs = ref<number[]>([]);
const busy = ref(false);
const message = ref("");
const messageKind = ref<"info" | "error">("info");
const deleteConfirmed = ref(false);
const clearConfirmed = ref(false);

const allSelected = computed(() => entries.value.length > 0 && entries.value.every((item) => selectedIDs.value.includes(item.fsId)));
const hasNextPage = computed(() => entries.value.length > 0);

function showError(error: unknown) {
  messageKind.value = "error";
  message.value = error instanceof Error ? error.message : String(error);
}

function resetConfirmations() {
  deleteConfirmed.value = false;
  clearConfirmed.value = false;
}

async function loadPage(nextPage: number) {
  busy.value = true;
  try {
    const response = await RecycleService.ListRecycle(nextPage);
    entries.value = response.entries ?? [];
    page.value = response.page;
    selectedIDs.value = [];
    resetConfirmations();
    messageKind.value = "info";
    message.value = entries.value.length === 0 ? "回收站当前页没有项目" : `已读取 ${entries.value.length} 个回收站项目`;
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

function toggleID(fsID: number) {
  selectedIDs.value = selectedIDs.value.includes(fsID)
    ? selectedIDs.value.filter((id) => id !== fsID)
    : [...selectedIDs.value, fsID];
  resetConfirmations();
}

function toggleAll() {
  selectedIDs.value = allSelected.value ? [] : entries.value.map((item) => item.fsId);
  resetConfirmations();
}

async function restoreSelected() {
  busy.value = true;
  try {
    const count = await RecycleService.RestoreRecycle(selectedIDs.value);
    await loadPage(page.value);
    messageKind.value = "info";
    message.value = `已还原 ${count} 个项目`;
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

async function deleteSelected() {
  if (!deleteConfirmed.value) return;
  busy.value = true;
  try {
    const count = await RecycleService.DeleteRecycle(selectedIDs.value);
    await loadPage(page.value);
    messageKind.value = "info";
    message.value = `已从回收站永久删除 ${count} 个项目`;
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

async function clearRecycle() {
  if (!clearConfirmed.value) return;
  busy.value = true;
  try {
    const count = await RecycleService.ClearRecycle();
    await loadPage(1);
    messageKind.value = "info";
    message.value = `回收站已清空，共删除 ${count} 个项目`;
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

function formatTime(seconds: number) {
  if (!seconds) return "—";
  return new Date(seconds * 1000).toLocaleString("zh-CN", { hour12: false });
}

onMounted(() => loadPage(1));
</script>

<template>
  <section class="workspace-view" aria-labelledby="recycle-title">
    <header class="workspace-heading">
      <div>
        <p class="workspace-path">工作区 / 回收站</p>
        <h1 id="recycle-title">回收站</h1>
        <p>还原误删项目，或永久清理不再需要的文件。</p>
      </div>
      <span class="file-total">第 {{ page }} 页 · {{ entries.length }} 项</span>
    </header>

    <p v-if="message" class="notice" :class="messageKind" role="status" aria-live="polite">{{ message }}</p>

    <section class="panel recycle-toolbar" aria-label="回收站操作">
      <button class="button secondary" type="button" :disabled="busy || entries.length === 0" @click="toggleAll">
        {{ allSelected ? "取消全选" : "全选本页" }}
      </button>
      <button class="button primary" type="button" :disabled="busy || selectedIDs.length === 0" @click="restoreSelected">
        还原选中 {{ selectedIDs.length }} 项
      </button>
      <label class="check-inline">
        <input v-model="deleteConfirmed" type="checkbox" :disabled="busy || selectedIDs.length === 0" />
        <span>确认永久删除选中项</span>
      </label>
      <button class="button danger" type="button" :disabled="busy || selectedIDs.length === 0 || !deleteConfirmed" @click="deleteSelected">
        删除选中
      </button>
    </section>

    <section class="panel" aria-labelledby="recycle-list-title">
      <div class="section-heading">
        <div>
          <h2 id="recycle-list-title">回收站内容</h2>
          <p class="section-subtitle">永久删除后无法从回收站恢复。</p>
        </div>
      </div>

      <div v-if="entries.length === 0" class="empty-state">
        <p>当前页没有回收站项目。</p>
      </div>
      <div v-else class="table-wrap">
        <table>
          <thead>
            <tr>
              <th class="checkbox-cell">
                <input type="checkbox" :checked="allSelected" aria-label="全选回收站项目" @change="toggleAll" />
              </th>
              <th scope="col">名称</th>
              <th scope="col">类型</th>
              <th scope="col">大小</th>
              <th scope="col">原路径</th>
              <th scope="col">修改时间</th>
              <th scope="col">剩余天数</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in entries" :key="item.fsId">
              <td class="checkbox-cell">
                <input
                  type="checkbox"
                  :checked="selectedIDs.includes(item.fsId)"
                  :aria-label="`选择 ${item.name}`"
                  @change="toggleID(item.fsId)"
                />
              </td>
              <td class="filename">{{ item.name }}</td>
              <td><span class="type-badge" :class="{ folder: item.isDir }">{{ item.isDir ? "目录" : "文件" }}</span></td>
              <td class="reason">{{ item.isDir ? "—" : formatBytes(item.size) }}</td>
              <td class="reason">{{ item.path }}</td>
              <td class="reason">{{ formatTime(item.modifiedAt) }}</td>
              <td class="reason">{{ item.leftTime || "—" }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="pager">
        <button class="button secondary" type="button" :disabled="busy || page <= 1" @click="loadPage(page - 1)">上一页</button>
        <span>第 {{ page }} 页</span>
        <button class="button secondary" type="button" :disabled="busy || !hasNextPage" @click="loadPage(page + 1)">下一页</button>
      </div>
    </section>

    <section class="panel danger-zone" aria-labelledby="recycle-clear-title">
      <div>
        <h2 id="recycle-clear-title">清空回收站</h2>
        <p>永久删除回收站中的全部项目，此操作无法撤销。</p>
      </div>
      <div class="danger-zone-actions">
        <label class="check-inline">
          <input v-model="clearConfirmed" type="checkbox" :disabled="busy" />
          <span>我已了解后果</span>
        </label>
        <button class="button danger" type="button" :disabled="busy || !clearConfirmed" @click="clearRecycle">清空回收站</button>
      </div>
    </section>
  </section>
</template>
