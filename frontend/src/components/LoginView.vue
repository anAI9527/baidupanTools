<script setup lang="ts">
import { ref } from "vue";

defineProps<{
  busy: boolean;
  message: string;
  messageKind: "info" | "error";
}>();

const emit = defineEmits<{
  login: [cookie: string, remember: boolean];
}>();

const cookie = ref("");
const remember = ref(false);

function submit() {
  if (!cookie.value.trim()) return;
  emit("login", cookie.value, remember.value);
  cookie.value = "";
}
</script>

<template>
  <main class="login-page">
    <section class="login-brand-panel" aria-labelledby="login-title">
      <div class="login-brand">
        <svg viewBox="0 0 48 48" aria-hidden="true">
          <path d="M8 16h13l4 4h15v18H8z" />
          <path d="M14 10h12l4 4h9" />
        </svg>
        <span>BaiduPan Tools</span>
      </div>

      <div class="login-message">
        <h1 id="login-title">把网盘文件整理成你想要的样子。</h1>
        <p>连接百度网盘，预览每一处名称变化，确认后再批量执行。</p>
        <ul class="feature-list">
          <li>
            <svg viewBox="0 0 24 24" aria-hidden="true"><path d="m5 12 4 4L19 6" /></svg>
            <span>普通替换与正则替换</span>
          </li>
          <li>
            <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 5h16v14H4zM8 9h8M8 13h5" /></svg>
            <span>执行前检查冲突与非法名称</span>
          </li>
          <li>
            <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3 5 6v5c0 4.5 2.8 8.3 7 10 4.2-1.7 7-5.5 7-10V6z" /></svg>
            <span>Cookie 由本机会话安全管理</span>
          </li>
        </ul>
      </div>

      <p class="login-legal">BaiduPan Tools · GPL-3.0</p>
    </section>

    <section class="login-form-panel" aria-labelledby="login-form-title">
      <div class="login-card">
        <div class="login-card-heading">
          <span class="login-step">账号连接</span>
          <h2 id="login-form-title">登录百度网盘</h2>
          <p>从浏览器复制百度网盘 Cookie。令牌只在当前应用内使用。</p>
        </div>

        <p v-if="message" class="notice" :class="messageKind" role="status" aria-live="polite">{{ message }}</p>

        <form class="form-stack" @submit.prevent="submit">
          <label class="field">
            <span>百度网盘 Cookie</span>
            <textarea
              v-model="cookie"
              rows="6"
              spellcheck="false"
              autocomplete="off"
              placeholder="粘贴包含 BDUSS、STOKEN 的完整 Cookie"
              required
            ></textarea>
          </label>
          <label class="checkbox-row">
            <input v-model="remember" type="checkbox" />
            <span>使用系统凭据管理器保存</span>
          </label>
          <button class="button primary login-submit" type="submit" :disabled="busy">
            {{ busy ? "正在验证…" : "连接百度网盘" }}
          </button>
        </form>

        <p class="security-copy">不要将 Cookie 发送给他人或提交到公开仓库。</p>
      </div>
    </section>
  </main>
</template>
