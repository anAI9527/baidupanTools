import { ItemStatus } from "../bindings/github.com/anAI9527/baidupanTools/internal/renamer/models";

const labels: Record<ItemStatus, string> = {
  [ItemStatus.$zero]: "未知",
  [ItemStatus.StatusReady]: "待执行",
  [ItemStatus.StatusUnchanged]: "未变化",
  [ItemStatus.StatusConflict]: "冲突",
  [ItemStatus.StatusInvalid]: "名称非法",
  [ItemStatus.StatusSkipped]: "已跳过",
  [ItemStatus.StatusSuccess]: "成功",
  [ItemStatus.StatusFailed]: "失败",
};

export function statusLabel(status: ItemStatus): string {
  return labels[status] ?? status;
}
