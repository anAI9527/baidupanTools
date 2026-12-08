<script setup lang="ts">
import type { Item } from "../../bindings/github.com/anAI9527/baidupanTools/internal/deleter/models";
import { ItemStatus } from "../../bindings/github.com/anAI9527/baidupanTools/internal/deleter/models";

defineProps<{
  items: Item[];
}>();

const labels: Record<ItemStatus, string> = {
  [ItemStatus.$zero]: "未知",
  [ItemStatus.StatusReady]: "待删除",
  [ItemStatus.StatusDeleted]: "已删除",
  [ItemStatus.StatusFailed]: "删除失败",
};
</script>

<template>
  <div v-if="items.length === 0" class="empty-state">
    <p>没有匹配的文件。</p>
  </div>
  <div v-else class="table-wrap">
    <table>
      <thead>
        <tr>
          <th scope="col">文件名</th>
          <th scope="col">路径</th>
          <th scope="col">状态</th>
          <th scope="col">说明</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="item in items" :key="item.path">
          <td class="filename">{{ item.name }}</td>
          <td class="reason">{{ item.path }}</td>
          <td><span class="status-badge" :class="`delete-${item.status}`">{{ labels[item.status] }}</span></td>
          <td class="reason">{{ item.reason || "—" }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
