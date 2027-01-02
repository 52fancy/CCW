import { h, type VNode } from "vue"
import CodeBlock from "./CodeBlock.vue"

/** 行内元素：`code`、**bold**、[text](url)。 */
function renderInline(text: string): (string | VNode)[] {
  const out: (string | VNode)[] = []
  const re = /(`[^`\n]+`|\*\*[^*\n]+\*\*|\[[^\]\n]+\]\([^)\n]+\))/g
  let last = 0
  let m: RegExpExecArray | null
  while ((m = re.exec(text))) {
    if (m.index > last) out.push(text.slice(last, m.index))
    const tok = m[0]
    if (tok.startsWith("`")) {
      out.push(h("code", { class: "inline" }, tok.slice(1, -1)))
    } else if (tok.startsWith("**")) {
      out.push(h("strong", tok.slice(2, -2)))
    } else {
      const mm = /^\[([^\]]+)\]\(([^)]+)\)$/.exec(tok)
      if (mm) {
        const href = mm[2]
        const safe = /^(https?:|mailto:|#|\/)/i.test(href) ? href : "#"
        out.push(h("a", { href: safe, target: "_blank", rel: "noreferrer noopener" }, mm[1]))
      } else out.push(tok)
    }
    last = m.index + tok.length
  }
  if (last < text.length) out.push(text.slice(last))
  return out
}

/** 轻量 Markdown 渲染：标题、代码块、列表、引用、分割线、表格、段落。 */
export default {
  name: "Markdown",
  props: {
    text: { type: String, default: "" },
  },
  render() {
    const lines = String((this as any).text || "").replace(/\r\n/g, "\n").split("\n")
    const blocks: VNode[] = []
    let i = 0
    let key = 0
    const nextKey = () => `md-${key++}`

    while (i < lines.length) {
      const line = lines[i]
      // 代码围栏
      if (/^\s*```/.test(line)) {
        const lang = line.trim().replace(/^```/, "").trim()
        const buf: string[] = []
        i++
        while (i < lines.length && !/^\s*```/.test(lines[i])) {
          buf.push(lines[i])
          i++
        }
        i++ // 跳过结束围栏
        blocks.push(h(CodeBlock, { key: nextKey(), code: buf.join("\n"), lang: lang || "text", class: "my-2.5" }))
        continue
      }
      // 空行
      if (!line.trim()) {
        i++
        continue
      }
      // 标题
      const hd = /^(#{1,6})\s+(.*)$/.exec(line)
      if (hd) {
        blocks.push(h(`h${Math.min(hd[1].length, 6)}`, { key: nextKey() }, renderInline(hd[2])))
        i++
        continue
      }
      // 分割线
      if (/^\s*(---+|\*\*\*+|___+)\s*$/.test(line)) {
        blocks.push(h("hr", { key: nextKey() }))
        i++
        continue
      }
      // 引用
      if (/^\s*>\s?/.test(line)) {
        const buf: string[] = []
        while (i < lines.length && /^\s*>\s?/.test(lines[i])) {
          buf.push(lines[i].replace(/^\s*>\s?/, ""))
          i++
        }
        blocks.push(h("blockquote", { key: nextKey() }, renderInline(buf.join(" "))))
        continue
      }
      // 表格
      if (line.includes("|") && i + 1 < lines.length && /^\s*\|?\s*:?-{2,}:?\s*(\|\s*:?-{2,}:?\s*)*\|?\s*$/.test(lines[i + 1])) {
        const splitRow = (l: string) =>
          l
            .trim()
            .replace(/^\|/, "")
            .replace(/\|$/, "")
            .split("|")
            .map((c) => c.trim())
        const head = splitRow(line)
        i += 2
        const rows: string[][] = []
        while (i < lines.length && lines[i].includes("|") && lines[i].trim()) {
          rows.push(splitRow(lines[i]))
          i++
        }
        blocks.push(
          h("table", { key: nextKey() }, [
            h("thead", [h("tr", head.map((c, ci) => h("th", { key: ci }, renderInline(c))))]),
            h("tbody", rows.map((r, ri) => h("tr", { key: ri }, r.map((c, ci) => h("td", { key: ci }, renderInline(c)))))),
          ]),
        )
        continue
      }
      // 列表
      const ul = /^(\s*)[-*+]\s+(.*)$/.exec(line)
      const ol = /^(\s*)\d+[.)]\s+(.*)$/.exec(line)
      if (ul || ol) {
        const ordered = !!ol
        const items: string[] = []
        while (i < lines.length) {
          const m = (ordered ? /^(\s*)\d+[.)]\s+(.*)$/ : /^(\s*)[-*+]\s+(.*)$/).exec(lines[i])
          if (!m) break
          items.push(m[2])
          i++
          // 续行（缩进且不是新列表项）
          while (i < lines.length && lines[i].trim() && !/^\s*([-*+]|\d+[.)])\s+/.test(lines[i]) && /^\s{2,}/.test(lines[i])) {
            items[items.length - 1] += " " + lines[i].trim()
            i++
          }
        }
        blocks.push(h(ordered ? "ol" : "ul", { key: nextKey() }, items.map((it) => h("li", renderInline(it)))))
        continue
      }
      // 段落（连续非空行合并）
      const buf: string[] = [line]
      i++
      while (
        i < lines.length &&
        lines[i].trim() &&
        !/^\s*(```|#{1,6}\s|>\s?|[-*+]\s+|\d+[.)]\s+)/.test(lines[i]) &&
        !(lines[i].includes("|") && i + 1 < lines.length && /^\s*\|?\s*:?-{2,}/.test(lines[i + 1]))
      ) {
        buf.push(lines[i])
        i++
      }
      blocks.push(h("p", { key: nextKey() }, renderInline(buf.join("\n"))))
    }
    return h("div", { class: "md" }, blocks)
  },
}
