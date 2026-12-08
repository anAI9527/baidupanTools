<script setup lang="ts">
import { computed } from "vue";
import type { Preview } from "../../bindings/github.com/anAI9527/baidupanTools/internal/renamer/models";
import { ConflictPolicy } from "../../bindings/github.com/anAI9527/baidupanTools/internal/renamer/models";
import { statusLabel } from "../status";

const props = defineProps<{
  preview: Preview | null;
  policy: ConflictPolicy;
  busy: boolean;
}>();

const emit = defineEmits<{
  "update:policy": [policy: ConflictPolicy];
  execute: [];
}>();

const items = computed(() => props.preview?.items ?? []);
const canExecute = computed(() => (props.preview?.readyCount ?? 0) > 0 && !props.busy);
const selectedPolicy = computed({
  get: () => props.policy,
  set: (value: ConflictPolicy) => emit("update:policy", value),
});
</script>

<template>
  <section class="panel workspace-panel" aria-labelledby="preview-heading">
    <div class="section-heading">
      <div>
        <p class="eyebrow">改名计划</p>
        <h2 id="preview-heading">预览</h2>
      </div>
      <span v-if="preview" class="muted-count">{{ preview.readyCount }} 项待执行</span>
    </div>

    <div v-if="preview" class="count-strip" role="status">
      <span>待执行 <strong>{{ preview.readyCount }}</strong></span>
      <span>未变化 <strong>{{ preview.unchangedCount }}</strong></span>
      <span class="warning-text">冲突 <strong>{{ preview.conflictCount }}</strong></span>
      <span class="warning-text">非法 <strong>{{ preview.invalidCount }}</strong></span>
    </div>

    <div v-if="!preview" class="empty-state">
      <p>读取目录后输入替换规则，生成预览再执行。</p>
    </div>

    <div v-else-if="items.length === 0" class="empty-state">
      <p>当前目录没有可处理的普通文件。</p>
    </div>

    <div v-else class="table-wrap">
      <table>
        <thead>
          <tr>
            <th scope="col">原名称</th>
            <th scope="col">新名称</th>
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

    <div v-if="preview" class="execute-bar">
      <label class="field compact">
        <span>冲突处理</span>
        <select v-model="selectedPolicy">
          <option :value="ConflictPolicy.ConflictPolicyRejectAll">整批拒绝</option>
          <option :value="ConflictPolicy.ConflictPolicySkip">跳过冲突项</option>
          <option :value="ConflictPolicy.ConflictPolicyAutoSuffix">自动追加序号</option>
        </select>
      </label>
      <button class="button primary" type="button" :disabled="!canExecute" @click="emit('execute')">
        {{ busy ? "执行中…" : "执行改名" }}
      </button>
    </div>
  </section>
</template>
