<script setup lang="ts">
import { onMounted, ref } from "vue";
import * as AccountService from "../bindings/github.com/anAI9527/baidupanTools/internal/app/accountservice";
import AppSidebar from "./components/AppSidebar.vue";
import LoginView from "./components/LoginView.vue";
import RenameWorkspace from "./components/RenameWorkspace.vue";

const loggedIn = ref(false);
const initializing = ref(true);
const busy = ref(false);
const quota = ref(0);
const used = ref(0);
const message = ref("");
const messageKind = ref<"info" | "error">("info");

function showError(error: unknown) {
  messageKind.value = "error";
  message.value = error instanceof Error ? error.message : String(error);
}

async function login(cookie: string, remember: boolean) {
  busy.value = true;
  message.value = "";
  try {
    const status = await AccountService.Login(cookie, remember);
    loggedIn.value = status.loggedIn;
    quota.value = status.quota;
    used.value = status.used;
    if (status.persistenceWarning) {
      messageKind.value = "error";
      message.value = status.persistenceWarning;
    }
  } catch (error) {
    loggedIn.value = false;
    showError(error);
  } finally {
    busy.value = false;
  }
}

async function logout() {
  busy.value = true;
  try {
    await AccountService.Logout();
    loggedIn.value = false;
    quota.value = 0;
    used.value = 0;
    message.value = "";
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

onMounted(async () => {
  try {
    const status = await AccountService.RestoreSession();
    loggedIn.value = status.loggedIn;
    quota.value = status.quota;
    used.value = status.used;
  } catch (error) {
    showError(error);
  } finally {
    initializing.value = false;
  }
});
</script>

<template>
  <a class="skip-link" href="#main-content">跳到主要内容</a>

  <div v-if="initializing" class="boot-screen" role="status" aria-live="polite">
    <span class="boot-mark" aria-hidden="true"></span>
    <p>正在恢复百度网盘会话…</p>
  </div>

  <LoginView
    v-else-if="!loggedIn"
    :busy="busy"
    :message="message"
    :message-kind="messageKind"
    @login="login"
  />

  <div v-else class="app-layout">
    <AppSidebar :quota="quota" :used="used" :busy="busy" @logout="logout" />
    <main id="main-content" class="main-workspace">
      <RenameWorkspace />
    </main>
  </div>
</template>
