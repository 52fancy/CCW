export type DiffLine = { type: "ctx" | "add" | "del" | "hunk" | "meta"; text: string }

/** 解析 unified diff（git diff 输出）为带类型的前端行。 */
export function parseUnifiedDiff(diff: string): DiffLine[] {
  const out: DiffLine[] = []
  for (const raw of diff.replace(/\r\n/g, "\n").split("\n")) {
    if (raw.startsWith("diff --git") || raw.startsWith("index ") || raw.startsWith("--- ") || raw.startsWith("+++ ") || raw.startsWith("new file") || raw.startsWith("deleted file") || raw.startsWith("similarity") || raw.startsWith("rename ")) {
      out.push({ type: "meta", text: raw })
    } else if (raw.startsWith("@@")) {
      out.push({ type: "hunk", text: raw })
    } else if (raw.startsWith("+")) {
      out.push({ type: "add", text: raw.slice(1) })
    } else if (raw.startsWith("-")) {
      out.push({ type: "del", text: raw.slice(1) })
    } else if (raw.startsWith("\\ No newline")) {
      continue
    } else {
      out.push({ type: "ctx", text: raw.startsWith(" ") ? raw.slice(1) : raw })
    }
  }
  // 去掉末尾多余的空白行
  while (out.length && out[out.length - 1].type === "ctx" && out[out.length - 1].text === "") out.pop()
  return out
}

/** 行级 LCS diff（用于 Edit 工具的 old_string → new_string）。 */
export function lineDiff(oldStr: string, newStr: string): DiffLine[] {
  const a = oldStr.replace(/\r\n/g, "\n").split("\n")
  const b = newStr.replace(/\r\n/g, "\n").split("\n")
  const n = a.length
  const m = b.length
  if (n * m > 4_000_000) {
    return [
      ...a.map((t) => ({ type: "del" as const, text: t })),
      ...b.map((t) => ({ type: "add" as const, text: t })),
    ]
  }
  const dp: number[][] = Array.from({ length: n + 1 }, () => new Array(m + 1).fill(0))
  for (let i = n - 1; i >= 0; i--) {
    for (let j = m - 1; j >= 0; j--) {
      dp[i][j] = a[i] === b[j] ? dp[i + 1][j + 1] + 1 : Math.max(dp[i + 1][j], dp[i][j + 1])
    }
  }
  const out: DiffLine[] = []
  let i = 0
  let j = 0
  while (i < n && j < m) {
    if (a[i] === b[j]) {
      out.push({ type: "ctx", text: a[i] })
      i++
      j++
    } else if (dp[i + 1][j] >= dp[i][j + 1]) {
      out.push({ type: "del", text: a[i] })
      i++
    } else {
      out.push({ type: "add", text: b[j] })
      j++
    }
  }
  while (i < n) out.push({ type: "del", text: a[i++] })
  while (j < m) out.push({ type: "add", text: b[j++] })
  return out
}
