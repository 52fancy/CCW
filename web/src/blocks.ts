import type { Entry } from "./types"

export interface ToolResultData {
  content: string
  isError: boolean
}

/** 把消息列表预处理成渲染模型：给每条 assistant 的 tool_use 找到匹配的 tool_result。 */
export function buildToolResults(entries: Entry[]): Map<string, ToolResultData> {
  const map = new Map<string, ToolResultData>()
  for (const e of entries) {
    if (e.kind === "tool_result" && e.payload?.results) {
      for (const r of e.payload.results) {
        if (r.toolUseId) map.set(r.toolUseId, { content: String(r.content ?? ""), isError: !!r.isError })
      }
    }
  }
  return map
}

/** 工具卡片左侧图标名。 */
export function toolIconName(name: string): string {
  if (name === "Bash") return "terminal"
  if (name === "Read" || name === "Write" || name === "Edit" || name === "MultiEdit") return "file"
  if (name === "Grep" || name === "Glob") return "search"
  if (name === "Task" || name === "Agent") return "sparkles"
  if (name === "WebFetch" || name === "WebSearch") return "globe"
  if (name === "TodoWrite" || name === "TaskCreate" || name === "TaskUpdate" || name === "TaskList") return "check"
  return "wrench"
}
