<script setup lang="ts">
import { computed } from "vue";
import type { ExecutionResult } from "../../bindings/github.com/anAI9527/baidupanTools/internal/app/models";
import { statusLabel } from "../status";

const props = defineProps<{
  result: ExecutionResult | null;
}>();

const items = computed(() => props.result?.items ?? []);
</script>

<template>
  <section v-if="result" class="panel" aria-labelledby="result-heading">
    <div class="section-heading">
      <div>
        <p class="eyebrow">执行结果</p>
        <h2 id="result-heading">改名完成</h2>
      </div>
    </div>

    <div class="count-strip" role="status">
      <span class="success-text">成功 <strong>{{ result.successCount }}</strong></span>
      <span class="warning-text">失败 <strong>{{ result.failedCount }}</strong></span>
      <span>跳过 <strong>{{ result.skippedCount }}</strong></span>
    </div>

    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th scope="col">原名称</th>
            <th scope="col">结果名称</th>
            <th scope="col">状态</th>
            <th scope="col">说明</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in items" :key="item.sourcePath">
            <td class="filename">{{ item.sourceName }}</td>
            <td class="filename">{{ item.targetName || "—" }}</td>
            <td>
              <span class="status-badge" :class="`status-${item.status}`">{{ statusLabel(item.status) }}</span>
            </td>
            <td class="reason">{{ item.reason || "—" }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>
