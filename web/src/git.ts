export interface FileStatus {
  path: string
  orig?: string
  x: string
  y: string
  groups: string[]
}

export interface GitStatus {
  isRepo: boolean
  root: string
  branch: string
  detached: boolean
  upstream: string
  ahead: number
  behind: number
  files: FileStatus[]
}

export interface Branch {
  name: string
  current: boolean
  upstream?: string
  sha: string
}

export interface Commit {
  hash: string
  parents: string[]
  author: string
  time: number
  subject: string
  refs: string[]
}

export interface Worktree {
  path: string
  branch: string
  head: string
  main: boolean
  managed: boolean
}

export type GitView =
  | null
  | { type: "diff"; path: string; staged: boolean; diff: string; loading?: boolean }
  | { type: "commit"; hash: string; detail?: { hash: string; message: string; diff: string }; loading?: boolean }
  | { type: "pr"; number: number; detail?: any; loading?: boolean }

export const LANE_COLORS = ["var(--c-lane-0)", "var(--c-lane-1)", "var(--c-lane-2)", "var(--c-lane-3)", "var(--c-lane-4)"]

export function statusLetter(f: FileStatus): string {
  const x = f.x || " "
  const y = f.y || " "
  if (f.groups.includes("conflict")) return "!"
  if (x !== " " && x !== "?") return x
  if (y !== " " && y !== "?") return y
  return x === "?" || y === "?" ? "?" : "M"
}

export const X_LABEL: Record<string, string> = {
  M: "已修改",
  A: "新增",
  D: "已删除",
  R: "重命名",
  C: "复制",
  U: "冲突",
  "?": "未跟踪",
  "!": "冲突",
  T: "类型变更",
}
