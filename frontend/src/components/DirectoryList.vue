<script setup lang="ts">
import { computed, ref } from "vue";
import type { CloudEntry } from "../../bindings/github.com/anAI9527/baidupanTools/internal/app/models";

const props = withDefaults(defineProps<{
  directory: string;
  entries: CloudEntry[];
  hasMore: boolean;
  loadingMore: boolean;
  selectable?: boolean;
  selectedPaths?: string[];
}>(), {
  selectable: false,
  selectedPaths: () => [],
});

const emit = defineEmits<{
  open: [entry: CloudEntry];
  loadMore: [];
  navigate: [path: string];
  toggle: [path: string];
  toggleAll: [];
}>();

const folderCount = computed(() => props.entries.filter((entry) => entry.isDir).length);
const fileCount = computed(() => props.entries.length - folderCount.value);
const allSelected = computed(() => props.entries.length > 0 && props.entries.every((entry) => props.selectedPaths.includes(entry.path)));
const expanded = ref(true);
const breadcrumbs = computed(() => {
  const cleaned = props.directory.replace(/^\/+|\/+$/g, "");
  if (!cleaned) return [];
  const parts = cleaned.split("/").filter(Boolean);
  return parts.map((label, index) => ({
    label,
    path: `/${parts.slice(0, index + 1).join("/")}`,
  }));
});
</script>

<template>
  <section class="panel directory-panel" aria-labelledby="directory-list-heading">
    <div class="section-heading">
      <div>
        <h2 id="directory-list-heading">目录内容</h2>
        <nav class="breadcrumbs" aria-label="当前目录路径">
          <button class="breadcrumb-link" type="button" @click="emit('navigate', '/')">根目录</button>
          <template v-for="(crumb, index) in breadcrumbs" :key="crumb.path">
            <span class="breadcrumb-separator" aria-hidden="true">/</span>
            <button
              v-if="index < breadcrumbs.length - 1"
              class="breadcrumb-link"
              type="button"
              @click="emit('navigate', crumb.path)"
            >
              {{ crumb.label }}
            </button>
            <span v-else class="breadcrumb-current" aria-current="page">{{ crumb.label }}</span>
          </template>
        </nav>
      </div>
      <div class="directory-heading-actions">
        <span class="muted-count">{{ folderCount }} 个文件夹 · {{ fileCount }} 个文件</span>
        <button
          class="collapse-button"
          type="button"
          :aria-expanded="expanded"
          aria-controls="directory-list-content"
          @click="expanded = !expanded"
        >
          {{ expanded ? "收起" : "展开" }}
          <svg class="collapse-chevron" :class="{ collapsed: !expanded }" viewBox="0 0 20 20" aria-hidden="true">
            <path d="m6 8 4 4 4-4" />
          </svg>
        </button>
      </div>
    </div>

    <div id="directory-list-content" v-show="expanded">
      <div v-if="entries.length === 0" class="empty-state">
        <p>当前目录没有文件或文件夹。</p>
      </div>

      <div v-else class="table-wrap">
        <table>
          <thead>
            <tr>
              <th v-if="selectable" class="checkbox-cell">
                <input type="checkbox" :checked="allSelected" aria-label="全选当前目录项目" @change="emit('toggleAll')" />
              </th>
              <th scope="col">名称</th>
              <th scope="col">类型</th>
              <th scope="col">路径</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="entry in entries" :key="entry.path">
              <td v-if="selectable" class="checkbox-cell">
                <input
                  type="checkbox"
                  :checked="selectedPaths.includes(entry.path)"
                  :aria-label="`选择 ${entry.name}`"
                  @change="emit('toggle', entry.path)"
                />
              </td>
              <td>
                <span class="entry-name">
                  <svg class="entry-icon" :class="{ folder: entry.isDir }" viewBox="0 0 24 24" aria-hidden="true">
                    <path v-if="entry.isDir" d="M3 7h7l2 2h9v10H3z" />
                    <path v-else d="M6 3h8l4 4v14H6zM14 3v5h5" />
                  </svg>
                  <button v-if="entry.isDir" class="entry-link" type="button" @click="emit('open', entry)">
                    {{ entry.name }}
                  </button>
                  <span v-else class="filename">{{ entry.name }}</span>
                </span>
              </td>
              <td><span class="type-badge" :class="{ folder: entry.isDir }">{{ entry.isDir ? "文件夹" : "文件" }}</span></td>
              <td class="reason">
                {{ entry.path }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="hasMore" class="load-more-row">
        <button class="button secondary" type="button" :disabled="loadingMore" @click="emit('loadMore')">
          {{ loadingMore ? "正在加载…" : "加载更多" }}
        </button>
      </div>
    </div>
  </section>
</template>
