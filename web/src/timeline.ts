export interface TPoint {
  start: number
  end: number
  label: string
  id?: string
  status?: string
}

export interface Turn {
  index: number
  startedAt: number
  endedAt: number
  user: string
  lanes: {
    model: TPoint[]
    tools: TPoint[]
    subagents: TPoint[]
    events: TPoint[]
  }
}

export const LANES = [
  { key: "model", label: "模型请求", color: "var(--c-lane-0)" },
  { key: "tools", label: "工具调用", color: "var(--c-lane-1)" },
  { key: "subagents", label: "子代理", color: "var(--c-lane-3)" },
  { key: "events", label: "事件", color: "var(--c-lane-4)" },
] as const

export function fmtSec(ts: number): string {
  if (!ts) return "—"
  const d = new Date(ts)
  const p = (n: number) => String(n).padStart(2, "0")
  return `${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`
}
