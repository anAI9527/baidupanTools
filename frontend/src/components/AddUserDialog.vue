<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from "vue";

const props = defineProps<{
  open: boolean;
  busy: boolean;
  message: string;
  messageKind: "info" | "error";
}>();

const emit = defineEmits<{
  add: [cookie: string];
  close: [];
}>();

const dialog = ref<HTMLElement | null>(null);
const textarea = ref<HTMLTextAreaElement | null>(null);
const cookie = ref("");

function close() {
  if (!props.busy) emit("close");
}

function submit() {
  if (!cookie.value.trim()) return;
  emit("add", cookie.value);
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
    document.addEventListener("keydown", handleKeydown);
    document.body.style.overflow = "hidden";
    await nextTick();
    textarea.value?.focus();
  },
);

watch(
  () => props.busy,
  (busy) => {
    if (!busy && props.open && !props.message) textarea.value?.focus();
  },
);

onBeforeUnmount(cleanup);
</script>

<template>
  <div v-if="open" class="dialog-backdrop" @click.self="close">
    <section ref="dialog" class="account-dialog" role="dialog" aria-modal="true" aria-labelledby="add-user-title">
      <div class="section-heading">
        <div>
          <h2 id="add-user-title">添加百度网盘用户</h2>
          <p class="section-subtitle">使用 Cookie 登录，并同步保存到 BaiduPCS-Go 配置。</p>
        </div>
        <button class="icon-button" type="button" aria-label="关闭添加用户窗口" :disabled="busy" @click="close">×</button>
      </div>

      <p v-if="message" class="notice" :class="messageKind" role="status">{{ message }}</p>

      <form class="form-stack" @submit.prevent="submit">
        <label class="field">
          <span>百度网盘 Cookie</span>
          <textarea
            ref="textarea"
            v-model="cookie"
            rows="6"
            spellcheck="false"
            autocomplete="off"
            placeholder="粘贴包含 BDUSS、STOKEN 的完整 Cookie"
            required
          ></textarea>
        </label>
        <div class="dialog-actions">
          <button class="button secondary" type="button" :disabled="busy" @click="close">取消</button>
          <button class="button primary" type="submit" :disabled="busy">
            {{ busy ? "正在添加…" : "添加并切换用户" }}
          </button>
        </div>
      </form>
    </section>
  </div>
</template>
