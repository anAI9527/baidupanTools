<script setup lang="ts">
import { ref } from "vue";
import * as TransferService from "../../bindings/github.com/anAI9527/baidupanTools/internal/app/transferservice";
import type { TransferResult } from "../../bindings/github.com/anAI9527/baidupanTools/internal/app/models";

const link = ref("");
const password = ref("");
const targetDirectory = ref("/");
const collect = ref(true);
const busy = ref(false);
const message = ref("");
const messageKind = ref<"info" | "error">("info");
const result = ref<TransferResult | null>(null);
const copied = ref(false);

function showError(error: unknown) {
  messageKind.value = "error";
  message.value = error instanceof Error ? error.message : String(error);
  result.value = null;
}

async function transfer() {
  if (!link.value.trim() || !targetDirectory.value.trim()) return;
  busy.value = true;
  copied.value = false;
  try {
    result.value = await TransferService.TransferShare(
      link.value,
      password.value,
      targetDirectory.value,
      collect.value,
    );
    messageKind.value = "info";
    message.value = "转存完成";
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

async function copyPath() {
  if (!result.value) return;
  await navigator.clipboard.writeText(result.value.path);
  copied.value = true;
}
</script>

<template>
  <section class="workspace-view" aria-labelledby="transfer-title">
    <header class="workspace-heading">
      <div>
        <p class="workspace-path">工作区 / 转存</p>
        <h1 id="transfer-title">转存分享内容</h1>
        <p>把百度网盘分享链接中的文件保存到你指定的目录。</p>
      </div>
    </header>

    <p v-if="message" class="notice" :class="messageKind" role="status" aria-live="polite">{{ message }}</p>

    <div class="transfer-layout">
      <form class="panel transfer-form" @submit.prevent="transfer">
        <div class="section-heading">
          <div>
            <h2>分享链接</h2>
            <p class="section-subtitle">可直接粘贴整段分享文本，应用会自动识别链接和提取码。</p>
          </div>
        </div>

        <label class="field">
          <span>分享链接或分享文本</span>
          <textarea
            v-model="link"
            class="share-link-input"
            :disabled="busy"
            placeholder="https://pan.baidu.com/s/... 提取码: a1b2"
            required
          ></textarea>
        </label>

        <div class="transfer-fields">
          <label class="field">
            <span>提取码（可选）</span>
            <input v-model="password" type="text" maxlength="4" :disabled="busy" placeholder="a1b2" />
          </label>
          <label class="field">
            <span>转存到目录</span>
            <input v-model="targetDirectory" type="text" :disabled="busy" placeholder="/我的资源/收藏" required />
          </label>
        </div>

        <label class="check-inline transfer-collect">
          <input v-model="collect" type="checkbox" :disabled="busy" />
          <span>多文件分享整合到一个文件夹中转存</span>
        </label>

        <p class="helper">目标目录不存在时会自动创建。转存完成后，内容会出现在该目录中。</p>
        <button class="button primary transfer-submit" type="submit" :disabled="busy || !link.trim() || !targetDirectory.trim()">
          {{ busy ? "正在转存…" : "开始转存" }}
        </button>
      </form>

      <aside class="panel transfer-guide" aria-labelledby="transfer-guide-title">
        <h2 id="transfer-guide-title">转存说明</h2>
        <ol>
          <li>分享内容会保存到指定目录，不再受当前浏览目录限制。</li>
          <li>勾选整合后，多文件分享会放入以分享名称命名的文件夹。</li>
          <li>需要读取分享页，请确保登录 Cookie 包含有效的 <code>STOKEN</code>。</li>
        </ol>
      </aside>
    </div>

    <section v-if="result" class="panel transfer-result" aria-labelledby="transfer-result-title">
      <div class="section-heading">
        <div>
          <h2 id="transfer-result-title">已保存</h2>
          <p class="section-subtitle">{{ result.name || "分享内容" }}</p>
        </div>
        <button class="button secondary" type="button" @click="copyPath">{{ copied ? "路径已复制" : "复制路径" }}</button>
      </div>
      <p class="result-path">{{ result.path }}</p>
      <div class="result-flags">
        <span v-if="result.targetCreated" class="status-badge status-success">目标目录已创建</span>
        <span v-if="result.collectionCreated" class="status-badge status-success">整合文件夹已创建</span>
        <span v-if="!result.targetCreated && !result.collectionCreated" class="status-badge">已使用现有目录</span>
      </div>
    </section>
  </section>
</template>
