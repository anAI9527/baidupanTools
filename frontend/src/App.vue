<script setup lang="ts">
import { onMounted, ref } from "vue";
import * as AccountService from "../bindings/github.com/anAI9527/baidupanTools/internal/app/accountservice";
import type { AccountInfo } from "../bindings/github.com/anAI9527/baidupanTools/internal/app/models";
import AddUserDialog from "./components/AddUserDialog.vue";
import AppSidebar from "./components/AppSidebar.vue";
import DeleteAccountDialog from "./components/DeleteAccountDialog.vue";
import DeleteWorkspace from "./components/DeleteWorkspace.vue";
import FileManagementWorkspace from "./components/FileManagementWorkspace.vue";
import LoginView from "./components/LoginView.vue";
import RecycleWorkspace from "./components/RecycleWorkspace.vue";
import RenameWorkspace from "./components/RenameWorkspace.vue";
import ShareManagementWorkspace from "./components/ShareManagementWorkspace.vue";
import TransferWorkspace from "./components/TransferWorkspace.vue";

const loggedIn = ref(false);
const initializing = ref(true);
const busy = ref(false);
const quota = ref(0);
const used = ref(0);
const accounts = ref<AccountInfo[]>([]);
const activeUid = ref(0);
const workspaceKey = ref(0);
const activeView = ref("files");
const message = ref("");
const messageKind = ref<"info" | "error">("info");
const workspaceMessage = ref("");
const workspaceMessageKind = ref<"info" | "error">("info");
const addUserOpen = ref(false);
const addUserMessage = ref("");
const addUserMessageKind = ref<"info" | "error">("info");
const deleteAccountOpen = ref(false);
const deleteAccountMessage = ref("");
const deleteAccountMessageKind = ref<"info" | "error">("info");

function showError(error: unknown) {
  messageKind.value = "error";
  message.value = error instanceof Error ? error.message : String(error);
}

async function refreshAccounts() {
  accounts.value = (await AccountService.ListAccounts()) ?? [];
  activeUid.value = accounts.value.find((account) => account.active)?.uid ?? 0;
}

function applyStatus(status: Awaited<ReturnType<typeof AccountService.RestoreSession>>) {
  loggedIn.value = status.loggedIn;
  quota.value = status.quota;
  used.value = status.used;
  if (status.persistenceWarning) {
    workspaceMessageKind.value = "error";
    workspaceMessage.value = status.persistenceWarning;
  }
}

function openAddUser() {
  addUserMessage.value = "";
  addUserOpen.value = true;
}

function openDeleteAccount() {
  deleteAccountMessage.value = "";
  deleteAccountOpen.value = true;
}

async function login(cookie: string) {
  busy.value = true;
  message.value = "";
  try {
    const status = await AccountService.Login(cookie);
    applyStatus(status);
    await refreshAccounts();
    workspaceKey.value++;
    if (status.persistenceWarning) {
      workspaceMessageKind.value = "error";
      workspaceMessage.value = status.persistenceWarning;
    }
  } catch (error) {
    loggedIn.value = false;
    showError(error);
  } finally {
    busy.value = false;
  }
}

async function addUser(cookie: string) {
  busy.value = true;
  addUserMessage.value = "";
  try {
    const status = await AccountService.Login(cookie);
    applyStatus(status);
    await refreshAccounts();
    workspaceKey.value++;
    addUserOpen.value = false;
  } catch (error) {
    addUserMessageKind.value = "error";
    addUserMessage.value = error instanceof Error ? error.message : String(error);
  } finally {
    busy.value = false;
  }
}

async function switchAccount(uid: number) {
  busy.value = true;
  workspaceMessage.value = "";
  try {
    const status = await AccountService.SwitchAccount(uid);
    applyStatus(status);
    await refreshAccounts();
    workspaceKey.value++;
    workspaceMessage.value = status.persistenceWarning || "已切换账号";
    workspaceMessageKind.value = status.persistenceWarning ? "error" : "info";
  } catch (error) {
    workspaceMessageKind.value = "error";
    workspaceMessage.value = error instanceof Error ? error.message : String(error);
  } finally {
    busy.value = false;
  }
}

async function deleteAccount(uid: number) {
  busy.value = true;
  deleteAccountMessage.value = "";
  try {
    const status = await AccountService.DeleteAccount(uid);
    await refreshAccounts();
    workspaceKey.value++;
    deleteAccountOpen.value = false;
    if (!status.loggedIn) {
      loggedIn.value = false;
      quota.value = 0;
      used.value = 0;
      accounts.value = [];
      activeUid.value = 0;
      workspaceMessage.value = "";
      return;
    }
    if (status.quota > 0) {
      quota.value = status.quota;
      used.value = status.used;
    }
    workspaceMessage.value = status.persistenceWarning || "已删除账号";
    workspaceMessageKind.value = status.persistenceWarning ? "error" : "info";
  } catch (error) {
    deleteAccountMessageKind.value = "error";
    deleteAccountMessage.value = error instanceof Error ? error.message : String(error);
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
    accounts.value = [];
    activeUid.value = 0;
    addUserOpen.value = false;
    deleteAccountOpen.value = false;
    message.value = "";
    workspaceMessage.value = "";
  } catch (error) {
    showError(error);
  } finally {
    busy.value = false;
  }
}

onMounted(async () => {
  try {
    const status = await AccountService.RestoreSession();
    applyStatus(status);
    if (status.loggedIn) await refreshAccounts();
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
    <AppSidebar
      :accounts="accounts"
      :active-uid="activeUid"
      :quota="quota"
      :used="used"
      :busy="busy"
      :active-view="activeView"
      @switch="switchAccount"
      @add="openAddUser"
      @remove="openDeleteAccount"
      @logout="logout"
      @navigate="activeView = $event"
    />
    <main id="main-content" class="main-workspace">
      <p v-if="workspaceMessage" class="notice" :class="workspaceMessageKind" role="status">{{ workspaceMessage }}</p>
      <FileManagementWorkspace v-if="activeView === 'files'" :key="`files-${activeUid}-${workspaceKey}`" />
      <RenameWorkspace v-else-if="activeView === 'rename'" :key="`rename-${activeUid}-${workspaceKey}`" />
      <DeleteWorkspace v-else-if="activeView === 'delete'" :key="`delete-${activeUid}-${workspaceKey}`" />
      <TransferWorkspace v-else-if="activeView === 'transfer'" :key="`transfer-${activeUid}-${workspaceKey}`" />
      <ShareManagementWorkspace v-else-if="activeView === 'shares'" :key="`shares-${activeUid}-${workspaceKey}`" />
      <RecycleWorkspace v-else :key="`recycle-${activeUid}-${workspaceKey}`" />
    </main>
  </div>

  <AddUserDialog
    :open="addUserOpen"
    :busy="busy"
    :message="addUserMessage"
    :message-kind="addUserMessageKind"
    @add="addUser"
    @close="addUserOpen = false"
  />

  <DeleteAccountDialog
    :open="deleteAccountOpen"
    :accounts="accounts"
    :busy="busy"
    :message="deleteAccountMessage"
    :message-kind="deleteAccountMessageKind"
    @delete="deleteAccount"
    @close="deleteAccountOpen = false"
  />
</template>
