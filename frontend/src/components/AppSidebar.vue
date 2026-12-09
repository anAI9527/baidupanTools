<script setup lang="ts">
import { computed } from "vue";
import type { AccountInfo } from "../../bindings/github.com/anAI9527/baidupanTools/internal/app/models";
import { formatBytes } from "../format";

const props = defineProps<{
  accounts: AccountInfo[];
  activeUid: number;
  quota: number;
  used: number;
  busy: boolean;
  activeView: string;
}>();

const emit = defineEmits<{
  logout: [];
  switch: [uid: number];
  add: [];
  remove: [];
  navigate: [view: string];
}>();

const navigation = [
  { id: "files", label: "文件管理", note: "浏览与搜索", available: true },
  { id: "rename", label: "批量改名", note: "文件名替换", available: true },
  { id: "delete", label: "批量删除", note: "按规则清理文件", available: true },
  { id: "transfer", label: "转存", note: "分享链接保存", available: true },
  { id: "shares", label: "分享管理", note: "查看与取消", available: true },
  { id: "offline", label: "离线下载", note: "规划中", available: false },
  { id: "recycle", label: "回收站", note: "还原与清理", available: true },
];

const usage = computed(() => {
  if (props.quota <= 0) return "容量待读取";
  return `${formatBytes(props.used)} / ${formatBytes(props.quota)}`;
});

const activeAccount = computed(() => props.accounts.find((account) => account.active));
const accountInitial = computed(() => activeAccount.value?.name.slice(0, 1) || "百");

function switchAccount(event: Event) {
  const uid = Number((event.target as HTMLSelectElement).value);
  if (uid && uid !== props.activeUid) emit("switch", uid);
}
</script>

<template>
  <aside class="app-sidebar">
    <div class="brand-lockup">
      <svg class="brand-symbol" viewBox="0 0 42 42" aria-hidden="true">
        <path d="M7 13.5h11l3 3h14v15.5H7z" />
        <path d="M12 9h10l3 3h8" />
      </svg>
      <div>
        <strong>BaiduPan Tools</strong>
        <span>网盘工作台</span>
      </div>
    </div>

    <nav class="sidebar-nav" aria-label="功能导航">
      <p class="nav-group-label">工作区</p>
      <template v-for="item in navigation" :key="item.id">
        <button
          v-if="item.available"
          class="nav-item"
          :class="{ active: activeView === item.id }"
          type="button"
          :aria-current="activeView === item.id ? 'page' : undefined"
          @click="emit('navigate', item.id)"
        >
          <svg v-if="item.id === 'files'" viewBox="0 0 24 24" aria-hidden="true">
            <path d="M3 7h7l2 2h9v10H3z" />
          </svg>
          <svg v-else-if="item.id === 'rename'" viewBox="0 0 24 24" aria-hidden="true">
            <path d="M7 3h7l4 4v14H7z" />
            <path d="M14 3v5h5M10 12h5M10 16h5" />
          </svg>
          <svg v-else-if="item.id === 'transfer'" viewBox="0 0 24 24" aria-hidden="true">
            <path d="M4 8h13m-3-3 3 3-3 3M20 16H7m3 3-3-3 3-3" />
          </svg>
          <svg v-else-if="item.id === 'shares'" viewBox="0 0 24 24" aria-hidden="true">
            <path d="M10 13a5 5 0 0 0 7.07 0l2-2a5 5 0 0 0-7.07-7.07l-1.5 1.5" />
            <path d="M14 11a5 5 0 0 0-7.07 0l-2 2a5 5 0 0 0 7.07 7.07l1.5-1.5" />
          </svg>
          <svg v-else-if="item.id === 'recycle'" viewBox="0 0 24 24" aria-hidden="true">
            <path d="M5 7h14M9 7V5h6v2M7 7l1 13h8l1-13" />
            <path d="M10 11v5M14 11v5" />
          </svg>
          <svg v-else viewBox="0 0 24 24" aria-hidden="true">
            <path d="M5 7h14M9 7V5h6v2M7 7l1 13h8l1-13M10 11v5M14 11v5" />
          </svg>
          <span class="nav-copy"><strong>{{ item.label }}</strong><small>{{ item.note }}</small></span>
        </button>
        <div v-else class="nav-item planned" aria-disabled="true">
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path v-if="item.id === 'transfer'" d="M4 8h13m-3-3 3 3-3 3M20 16H7m3 3-3-3 3-3" />
            <path v-else-if="item.id === 'offline'" d="M7 18h10a4 4 0 0 0 .5-8A6 6 0 0 0 6 11a3.5 3.5 0 0 0 1 7Z" />
            <path v-else d="M5 7h14M9 7V5h6v2M7 7l1 13h8l1-13M10 11v5M14 11v5" />
          </svg>
          <span class="nav-copy"><strong>{{ item.label }}</strong><small>{{ item.note }}</small></span>
        </div>
      </template>
    </nav>

    <div class="sidebar-footer">
      <div class="account-block">
        <span class="avatar" aria-hidden="true">{{ accountInitial }}</span>
        <div class="account-copy">
          <label for="account-select">当前账号</label>
          <select id="account-select" class="account-select" :value="activeUid" :disabled="busy" @change="switchAccount">
            <option v-for="account in accounts" :key="account.uid" :value="account.uid">
              {{ account.name || `用户${account.uid}` }}
            </option>
          </select>
          <small>{{ usage }}</small>
        </div>
      </div>
      <div class="account-actions">
        <button class="add-user-button" type="button" :disabled="busy" @click="emit('add')">添加用户</button>
        <button class="delete-account-button" type="button" :disabled="busy" @click="emit('remove')">删除账号</button>
        <button class="logout-button" type="button" :disabled="busy" @click="emit('logout')">退出登录</button>
      </div>
    </div>
  </aside>
</template>
