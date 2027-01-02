export function cx(...parts: Array<string | false | null | undefined>): string {
  return parts.filter(Boolean).join(" ")
}

export function basename(p: string): string {
  if (!p) return ""
  const parts = p.replace(/\\/g, "/").split("/").filter(Boolean)
  return parts[parts.length - 1] || p
}

export function fmtClock(ts: number): string {
  if (!ts) return ""
  const d = new Date(ts)
  const now = new Date()
  const sameDay = d.toDateString() === now.toDateString()
  const hh = String(d.getHours()).padStart(2, "0")
  const mm = String(d.getMinutes()).padStart(2, "0")
  if (sameDay) return `${hh}:${mm}`
  const y = d.getFullYear() === now.getFullYear() ? "" : `${d.getFullYear()}/`
  return `${y}${d.getMonth() + 1}/${d.getDate()} ${hh}:${mm}`
}

export function fmtFullTime(ts: number): string {
  if (!ts) return "—"
  const d = new Date(ts)
  const p = (n: number) => String(n).padStart(2, "0")
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}

export function fmtDuration(ms: number): string {
  if (!ms || ms < 0) return "0s"
  if (ms < 1000) return `${ms}ms`
  const s = ms / 1000
  if (s < 60) return `${s < 10 ? s.toFixed(1) : Math.round(s)}s`
  const m = Math.floor(s / 60)
  const rest = Math.round(s % 60)
  return `${m}m${rest}s`
}

export function fmtTokens(n: number): string {
  if (!n) return "0"
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`
  if (n >= 1000) return `${(n / 1000).toFixed(1)}k`
  return String(n)
}

export function fmtBytes(n: number): string {
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  return `${(n / 1024 / 1024).toFixed(1)} MB`
}

export function newId(): string {
  return Math.random().toString(36).slice(2, 10) + Date.now().toString(36)
}

export function copyText(text: string): Promise<boolean> {
  const fallback = () => {
    try {
      const ta = document.createElement("textarea")
      ta.value = text
      ta.style.position = "fixed"
      ta.style.left = "-9999px"
      document.body.appendChild(ta)
      ta.select()
      const ok = document.execCommand("copy")
      document.body.removeChild(ta)
      return ok
    } catch {
      return false
    }
  }
  if (navigator.clipboard && navigator.clipboard.writeText) {
    return navigator.clipboard.writeText(text).then(
      () => true,
      () => fallback(),
    )
  }
  return Promise.resolve(fallback())
}

export function toolSummary(name: string, input: any): string {
  if (!input || typeof input !== "object") return ""
  if (name === "Bash") return String(input.command || "")
  if (["Read", "Write", "Edit", "MultiEdit", "NotebookEdit"].includes(name)) return String(input.file_path || input.notebook_path || "")
  if (name === "Grep") return String(input.pattern || "")
  if (name === "Glob") return String(input.pattern || "")
  if (name === "Task" || name === "Agent") return String(input.description || input.prompt || "").slice(0, 80)
  if (name === "WebFetch") return String(input.url || "")
  if (name === "WebSearch") return String(input.query || "")
  const first = Object.values(input).find((v) => typeof v === "string")
  return typeof first === "string" ? first.slice(0, 80) : ""
}
