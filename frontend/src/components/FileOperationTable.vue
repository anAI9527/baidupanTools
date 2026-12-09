<script setup lang="ts">
import type { FileOperationResult } from "../../bindings/github.com/anAI9527/baidupanTools/internal/app/models";

defineProps<{
  result: FileOperationResult | null;
}>();
</script>

<template>
  <section v-if="result" class="panel" aria-labelledby="file-operation-result-title">
    <div class="section-heading">
      <div>
        <h2 id="file-operation-result-title">操作结果</h2>
        <p class="section-subtitle">成功 {{ result.successCount }}，失败 {{ result.failedCount }}</p>
      </div>
    </div>
    <div class="table-wrap">
      <table>
        <thead>
          <tr><th scope="col">名称</th><th scope="col">路径</th><th scope="col">状态</th><th scope="col">说明</th></tr>
        </thead>
        <tbody>
          <tr v-for="item in result.items ?? []" :key="item.path">
            <td class="filename">{{ item.name }}</td>
            <td class="reason">{{ item.path }}</td>
            <td><span class="status-badge" :class="`file-op-${item.status}`">{{ item.status === "success" ? "成功" : "失败" }}</span></td>
            <td class="reason">{{ item.reason || "—" }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>
