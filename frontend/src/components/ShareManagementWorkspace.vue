<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import * as ShareService from "../../bindings/github.com/anAI9527/baidupanTools/internal/app/shareservice";
import type { ShareItem } from "../../bindings/github.com/anAI9527/baidupanTools/internal/app/models";

const items = ref<ShareItem[]>([]);
const page = ref(1);
const selectedIDs = ref<number[]>([]);
const cancelConfirmed = ref(false);
const expiredIDs = ref<number[]>([]);
const cleanupOpen = ref(false);
const cleanupConfirmButton = ref<HTMLButtonElement | null>(null);
const busy = ref(false);
const scanningExpired = ref(false);
const message = ref("");
const messageKind = ref<"info" | "error">("info");

const allSelected = computed(() => items.value.length > 0 && items.value.every((item) => selectedIDs.value.includes(item.shareId)));
const hasNextPage = computed(() => items.value.length > 0);

function showError(error: unknown) {
  messageKind.value = "error";
  message.value = error instanceof Error ? error.message : String(error);
}

async function loadPage(nextPage: number) {
  busy.value = true;
  try {
    const response = await ShareService.ListShares(nextPage);
    items.value = response.items ?? [];
    page.value = response.page;
    selectedIDs.value = [];
    cancelConfirmed.value = false;
    messageKind.value = "info";
    message.value = items.value.length === 0 ? "分享记录当前页为空" : `已读取 ${items.value.length} 条分享记录`;
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

function toggleID(shareID: number) {
  selectedIDs.value = selectedIDs.value.includes(shareID)
    ? selectedIDs.value.filter((id) => id !== shareID)
    : [...selectedIDs.value, shareID];
  cancelConfirmed.value = false;
}

function toggleAll() {
  selectedIDs.value = allSelected.value ? [] : items.value.map((item) => item.shareId);
  cancelConfirmed.value = false;
}

async function cancelSelected() {
  if (!cancelConfirmed.value || selectedIDs.value.length === 0) return;
  busy.value = true;
  try {
    const count = await ShareService.CancelShares(selectedIDs.value);
    await loadPage(page.value);
    messageKind.value = "info";
    message.value = `已取消 ${count} 条分享`;
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

async function findExpiredShares() {
  busy.value = true;
  scanningExpired.value = true;
  try {
    const ids = (await ShareService.FindExpiredShares()) ?? [];
    if (ids.length === 0) {
      messageKind.value = "info";
      message.value = "没有需要清理的已失效分享";
      return;
    }
    expiredIDs.value = ids;
    busy.value = false;
    scanningExpired.value = false;
    cleanupOpen.value = true;
  } catch (error) {
    showError(error);
  } finally {
    scanningExpired.value = false;
    busy.value = false;
  }
}

function closeCleanup() {
  if (!busy.value) cleanupOpen.value = false;
}

async function cleanupExpired() {
  if (expiredIDs.value.length === 0 || busy.value) return;
  busy.value = true;
  try {
    const count = await ShareService.CancelShares(expiredIDs.value);
    cleanupOpen.value = false;
    await loadPage(1);
    messageKind.value = "info";
    message.value = `已清理 ${count} 条已失效分享`;
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

function handleCleanupKeydown(event: KeyboardEvent) {
  if (event.key === "Escape") closeCleanup();
}

function cleanupDialog() {
  document.removeEventListener("keydown", handleCleanupKeydown);
  document.body.style.overflow = "";
}

watch(cleanupOpen, async (open) => {
  cleanupDialog();
  if (!open) return;
  document.addEventListener("keydown", handleCleanupKeydown);
  document.body.style.overflow = "hidden";
  await nextTick();
  cleanupConfirmButton.value?.focus();
});

onBeforeUnmount(cleanupDialog);

function expiryLabel(item: ShareItem) {
  if (item.expired) return "已失效";
  if (item.expireTime <= 0) return "永久";
  return new Date(Date.now() + item.expireTime * 1000).toLocaleString("zh-CN", { hour12: false });
}

onMounted(() => loadPage(1));
</script>

<template>
  <section class="workspace-view" aria-labelledby="share-management-title">
    <header class="workspace-heading">
      <div>
        <p class="workspace-path">工作区 / 分享管理</p>
        <h1 id="share-management-title">分享管理</h1>
        <p>查看已创建的分享链接，并批量取消不再需要的分享。</p>
      </div>
      <span class="file-total">第 {{ page }} 页 · {{ items.length }} 条</span>
    </header>

    <p v-if="message" class="notice" :class="messageKind" role="status" aria-live="polite">{{ message }}</p>

    <section class="panel share-toolbar" aria-label="分享管理操作">
      <button class="button secondary" type="button" :disabled="busy || items.length === 0" @click="toggleAll">
        {{ allSelected ? "取消全选" : "全选本页" }}
      </button>
      <span class="muted-count">已选择 {{ selectedIDs.length }} 条</span>
      <label class="check-inline">
        <input v-model="cancelConfirmed" type="checkbox" :disabled="busy || selectedIDs.length === 0" />
        <span>确认取消选中的分享</span>
      </label>
      <button
        class="button danger"
        type="button"
        :disabled="busy || selectedIDs.length === 0 || !cancelConfirmed"
        @click="cancelSelected"
      >
        {{ busy ? "正在处理…" : "取消分享" }}
      </button>
      <button class="button secondary" type="button" :disabled="busy" @click="findExpiredShares">
        {{ scanningExpired ? "正在扫描…" : "清理已失效分享" }}
      </button>
    </section>

    <section class="panel" aria-labelledby="share-list-title">
      <div class="section-heading">
        <div>
          <h2 id="share-list-title">已创建的分享</h2>
          <p class="section-subtitle">取消后分享链接立即失效，不能在本页面恢复。</p>
        </div>
      </div>

      <div v-if="items.length === 0" class="empty-state">
        <p>当前页没有分享记录。</p>
      </div>
      <div v-else class="table-wrap">
        <table>
          <thead>
            <tr>
              <th class="checkbox-cell">
                <input type="checkbox" :checked="allSelected" aria-label="全选本页分享" @change="toggleAll" />
              </th>
              <th scope="col">分享 ID</th>
              <th scope="col">内容路径</th>
              <th scope="col">分享链接</th>
              <th scope="col">状态</th>
              <th scope="col">有效期</th>
              <th scope="col">浏览</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in items" :key="item.shareId">
              <td class="checkbox-cell">
                <input
                  type="checkbox"
                  :checked="selectedIDs.includes(item.shareId)"
                  :aria-label="`选择分享 ${item.shareId}`"
                  @change="toggleID(item.shareId)"
                />
              </td>
              <td class="filename">{{ item.shareId }}</td>
              <td class="share-path-cell">{{ item.path || "—" }}</td>
              <td>
                <a v-if="item.link" class="share-link" :href="item.link" target="_blank" rel="noopener noreferrer">
                  {{ item.link }}
                </a>
                <span v-else class="reason">—</span>
              </td>
              <td>
                <span class="status-badge" :class="item.expired ? 'status-failed' : 'status-success'">
                  {{ item.expired ? "已失效" : "有效" }}
                </span>
                <span class="type-badge share-visibility">{{ item.public ? "公开" : "私密" }}</span>
              </td>
              <td class="reason">{{ expiryLabel(item) }}</td>
              <td class="reason">{{ item.viewCount }}</td>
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
  </section>

  <div v-if="cleanupOpen" class="dialog-backdrop" @click.self="closeCleanup">
    <section class="account-dialog" role="dialog" aria-modal="true" aria-labelledby="cleanup-expired-title">
      <div class="section-heading">
        <div>
          <h2 id="cleanup-expired-title">清理已失效分享</h2>
          <p class="section-subtitle">已扫描全部分享记录。</p>
        </div>
        <button class="icon-button" type="button" aria-label="关闭清理已失效分享窗口" :disabled="busy" @click="closeCleanup">×</button>
      </div>

      <p class="cleanup-summary">共发现 <strong>{{ expiredIDs.length }}</strong> 条已失效分享。</p>
      <p class="delete-warning">确认后将批量取消这些分享，链接会立即失效且无法恢复。</p>

      <div class="dialog-actions">
        <button class="button secondary" type="button" :disabled="busy" @click="closeCleanup">取消</button>
        <button ref="cleanupConfirmButton" class="button danger" type="button" :disabled="busy" @click="cleanupExpired">
          {{ busy ? "正在清理…" : `确认清理 ${expiredIDs.length} 条` }}
        </button>
      </div>
    </section>
  </div>
</template>
