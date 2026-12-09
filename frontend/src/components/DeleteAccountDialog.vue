<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from "vue";
import type { AccountInfo } from "../../bindings/github.com/anAI9527/baidupanTools/internal/app/models";

const props = defineProps<{
  open: boolean;
  accounts: AccountInfo[];
  busy: boolean;
  message: string;
  messageKind: "info" | "error";
}>();

const emit = defineEmits<{
  delete: [uid: number];
  close: [];
}>();

const selectedUid = ref(0);
const confirmed = ref(false);
const select = ref<HTMLSelectElement | null>(null);

function close() {
  if (!props.busy) emit("close");
}

function submit() {
  if (confirmed.value && selectedUid.value) emit("delete", selectedUid.value);
}

function handleKeydown(event: KeyboardEvent) {
  if (event.key === "Escape") close();
}

function cleanup() {
  document.removeEventListener("keydown", handleKeydown);
  document.body.style.overflow = "";
}

watch(
  () => props.open,
  async (open) => {
    cleanup();
    if (!open) return;
    selectedUid.value = props.accounts.find((account) => account.active)?.uid ?? props.accounts[0]?.uid ?? 0;
    confirmed.value = false;
    document.addEventListener("keydown", handleKeydown);
    document.body.style.overflow = "hidden";
    await nextTick();
    select.value?.focus();
  },
);

onBeforeUnmount(cleanup);
</script>

<template>
  <div v-if="open" class="dialog-backdrop" @click.self="close">
    <section class="account-dialog" role="dialog" aria-modal="true" aria-labelledby="delete-account-title">
      <div class="section-heading">
        <div>
          <h2 id="delete-account-title">删除账号</h2>
          <p class="section-subtitle">从本机应用和 BaiduPCS-Go 配置中移除账号。</p>
        </div>
        <button class="icon-button" type="button" aria-label="关闭删除账号窗口" :disabled="busy" @click="close">×</button>
      </div>

      <p v-if="message" class="notice" :class="messageKind" role="status">{{ message }}</p>

      <form class="form-stack" @submit.prevent="submit">
        <label class="field">
          <span>选择账号</span>
          <select ref="select" v-model.number="selectedUid" :disabled="busy">
            <option v-for="account in accounts" :key="account.uid" :value="account.uid">
              {{ account.name || `用户${account.uid}` }}{{ account.active ? "（当前账号）" : "" }}
            </option>
          </select>
        </label>
        <p class="delete-warning">删除活动账号后会自动切换到剩余账号；删除最后一个账号会退出登录。该操作不会注销百度账号本身。</p>
        <label class="check-inline">
          <input v-model="confirmed" type="checkbox" :disabled="busy" />
          <span>确认从本机配置中删除该账号</span>
        </label>
        <div class="dialog-actions">
          <button class="button secondary" type="button" :disabled="busy" @click="close">取消</button>
          <button class="button danger" type="submit" :disabled="busy || !confirmed || !selectedUid">
            {{ busy ? "正在删除…" : "删除账号" }}
          </button>
        </div>
      </form>
    </section>
  </div>
</template>
