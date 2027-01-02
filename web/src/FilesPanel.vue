<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { api } from "./api"
import CodeBlock from "./CodeBlock.vue"
import Icon from "./Icon.vue"
import FileGlyph from "./FileGlyph.vue"
import TreeRows, { type TreeEntry } from "./TreeRows.vue"
import { copyText, cx, fmtBytes } from "./utils"

const props = defineProps<{ cwd?: string }>()

const children = ref<Record<string, TreeEntry[]>>({})
const expanded = ref<Record<string, boolean>>({})
const hidden = ref(false)
const loading = ref<Record<string, boolean>>({})
const selected = ref<string | null>(null)
const preview = ref<{
  path: string
  content: string
  size: number
  truncated: boolean
  binary: boolean
  kind: string
} | null>(null)
const previewErr = ref("")
const previewBusy = ref(false)
const filter = ref("")
let reqSeq = 0

async function loadDir(dir: string, hid = hidden.value) {
  if (!props.cwd) return
  loading.value = { ...loading.value, [dir]: true }
  try {
    const q = `cwd=${encodeURIComponent(props.cwd)}&path=${encodeURIComponent(dir)}${hid ? "&hidden=1" : ""}`
    const data = await api<{ entries: TreeEntry[] }>(`/api/fs/tree?${q}`)
    children.value = { ...children.value, [dir]: data.entries || [] }
  } catch {
    children.value = { ...children.value, [dir]: [] }
  } finally {
    loading.value = { ...loading.value, [dir]: false }
  }
}

// 工作区切换：重置并加载根目录
watch(
  () => [props.cwd, hidden.value],
  () => {
    children.value = {}
    expanded.value = {}
    selected.value = null
    preview.value = null
    previewErr.value = ""
    if (props.cwd) void loadDir("")
  },
  { immediate: true },
)

function toggle(path: string) {
  const next = { ...expanded.value, [path]: !expanded.value[path] }
  expanded.value = next
  if (next[path] && !children.value[path]) void loadDir(path)
}

function refresh() {
  if (!props.cwd) return
  children.value = {}
  expanded.value = {}
  selected.value = null
  preview.value = null
  void loadDir("")
}

async function openFile(path: string) {
  if (!props.cwd) return
  selected.value = path
  previewErr.value = ""
  previewBusy.value = true
  const seq = ++reqSeq
  try {
    const data = await api<{ path: string; content: string; size: number; truncated: boolean; binary: boolean; kind: string }>(
      `/api/fs/read?cwd=${encodeURIComponent(props.cwd)}&path=${encodeURIComponent(path)}`,
    )
    if (seq !== reqSeq) return
    preview.value = data
  } catch (e: any) {
    if (seq !== reqSeq) return
    if (e?.status !== 401) {
      preview.value = null
      previewErr.value = e?.message || "读取失败"
    }
  } finally {
    if (seq === reqSeq) previewBusy.value = false
  }
}

function rawURL(path: string) {
  return `/api/fs/raw?cwd=${encodeURIComponent(props.cwd || "")}&path=${encodeURIComponent(path)}`
}

const rootEntries = computed(() => children.value[""] || [])

// 文件名过滤：仅在已加载层级里匹配，不触发递归扫描
const filtered = computed<TreeEntry[] | null>(() => {
  if (!filter.value.trim()) return null
  const kw = filter.value.trim().toLowerCase()
  const out: TreeEntry[] = []
  const walk = (dir: string) => {
    for (const e of children.value[dir] || []) {
      if (e.name.toLowerCase().includes(kw)) out.push(e)
      if (e.isDir && children.value[e.path]) walk(e.path)
    }
  }
  walk("")
  return out.slice(0, 200)
})

const selectedName = computed(() => (selected.value ? selected.value.split("/").pop() || selected.value : ""))
const selectedIsImg = computed(() => isImage(selectedName.value) || preview.value?.kind === "image")

function isImage(name: string): boolean {
  return /\.(png|jpe?g|gif|webp|bmp|ico|svg)$/i.test(name)
}

function langOf(name: string): string {
  const ext = name.toLowerCase().split(".").pop() || ""
  const map: Record<string, string> = {
    ts: "ts", tsx: "tsx", js: "js", jsx: "jsx", mjs: "js", cjs: "js",
    go: "go", py: "py", rb: "rb", rs: "rs", java: "java", kt: "kt", c: "c", h: "c", cc: "cpp", cpp: "cpp", cs: "cs",
    json: "json", jsonc: "json", yaml: "yaml", yml: "yaml", toml: "toml", xml: "xml", html: "html", css: "css", scss: "scss",
    md: "md", sh: "sh", bash: "sh", ps1: "ps1", sql: "sql", diff: "diff", patch: "diff",
  }
  return map[ext] || "text"
}

function closePreview() {
  selected.value = null
  preview.value = null
  previewErr.value = ""
}
</script>

<template>
  <div v-if="!cwd" class="flex flex-1 items-center justify-center px-6 text-center text-[12.5px] text-muted">当前对话还没有工作目录</div>

  <!-- 预览视图 -->
  <div v-else-if="selected" class="flex min-h-0 flex-1 flex-col">
    <div class="flex shrink-0 items-center gap-1.5 border-b border-line px-2.5 py-2">
      <button
        type="button"
        class="rounded-md p-1.5 text-muted transition-colors hover:bg-canvas hover:text-ink"
        aria-label="返回文件列表"
        title="返回文件列表"
        @click="closePreview"
      >
        <Icon name="arrow-left" :size="15" />
      </button>
      <div class="min-w-0 flex-1">
        <div class="truncate text-[13px] font-medium text-ink">{{ selectedName }}</div>
        <div class="truncate text-[11px] text-faint">{{ selected }}</div>
      </div>
      <button
        v-if="preview && !preview.binary"
        type="button"
        class="rounded-md p-1.5 text-muted transition-colors hover:bg-canvas hover:text-ink"
        aria-label="复制内容"
        title="复制内容"
        @click="copyText(preview.content)"
      >
        <Icon name="copy" :size="14" />
      </button>
    </div>
    <div class="dsh-scroll min-h-0 flex-1 overflow-auto bg-canvas p-3">
      <div v-if="previewBusy" class="py-6 text-center text-[12px] text-muted">正在读取…</div>
      <div v-if="!previewBusy && previewErr" class="rounded-card border border-danger/25 bg-danger/8 px-3 py-2 text-[12.5px] text-danger">
        {{ previewErr }}
      </div>
      <template v-if="!previewBusy && !previewErr && preview">
        <div class="mb-2 flex items-center gap-2 text-[11px] text-faint">
          <span>{{ fmtBytes(preview.size) }}</span>
          <span>只读预览</span>
          <span v-if="preview.truncated" class="text-warn">内容过大，已截断</span>
        </div>
        <img v-if="selectedIsImg" :src="rawURL(selected)" :alt="selectedName" class="max-w-full rounded-card border border-line bg-panel" />
        <object v-else-if="preview.kind === 'pdf'" :data="rawURL(selected)" type="application/pdf" class="h-[70vh] w-full rounded-card border border-line">
          <a class="text-brand underline" :href="rawURL(selected)" target="_blank" rel="noreferrer">在新窗口打开 PDF</a>
        </object>
        <div v-else-if="preview.binary" class="rounded-card border border-line bg-panel px-4 py-6 text-center text-[12.5px] text-muted">
          二进制文件，不支持预览
        </div>
        <CodeBlock v-else :code="preview.content" :lang="langOf(selectedName)" :max-height="99999" />
      </template>
    </div>
  </div>

  <!-- 文件树 -->
  <div v-else class="flex min-h-0 flex-1 flex-col">
    <div class="flex shrink-0 items-center gap-1.5 px-2.5 py-2">
      <input
        v-model="filter"
        placeholder="过滤已展开的文件…"
        class="h-8 min-w-0 flex-1 rounded-md border border-line bg-canvas px-2.5 text-[12.5px] text-ink outline-none placeholder:text-faint focus:border-brand"
      />
      <button
        type="button"
        :class="
          cx(
            'h-8 shrink-0 rounded-md border px-2 text-[11.5px] transition-colors',
            hidden ? 'border-brand/40 bg-brand-soft text-brand' : 'border-line bg-canvas text-muted hover:text-ink',
          )
        "
        title="显示隐藏文件（以 . 开头）"
        @click="hidden = !hidden"
      >
        隐藏文件
      </button>
      <button
        type="button"
        class="h-8 shrink-0 rounded-md border border-line bg-canvas px-2 text-muted transition-colors hover:text-ink"
        aria-label="刷新"
        title="刷新"
        @click="refresh"
      >
        <Icon name="refresh" :size="14" />
      </button>
    </div>

    <div class="dsh-scroll min-h-0 flex-1 overflow-auto px-1.5 pb-4">
      <template v-if="filtered">
        <div class="px-2 py-1 text-[11px] text-faint">匹配 {{ filtered.length }} 项（仅已展开目录）</div>
        <button
          v-for="e in filtered"
          :key="e.path"
          type="button"
          class="side-row flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-[12.5px]"
          @click="e.isDir ? (!filter.trim() && toggle(e.path)) : openFile(e.path)"
        >
          <FileGlyph :name="e.name" :is-dir="e.isDir" />
          <span class="min-w-0 flex-1 truncate text-ink">{{ e.name }}</span>
          <span class="max-w-[46%] truncate text-[11px] text-faint">{{ e.path }}</span>
        </button>
      </template>
      <template v-else>
        <div class="flex items-center gap-2 px-2 pb-1 pt-1.5 text-[11px] text-faint">
          <span class="truncate">{{ cwd }}</span>
        </div>
        <TreeRows dir="" :depth="0" :children-map="children" :expanded="expanded" :loading="loading" @toggle="toggle" @open="openFile" />
        <div v-if="loading[''] && rootEntries.length === 0" class="px-3 py-4 text-[12px] text-muted">正在读取目录…</div>
        <div v-if="!loading[''] && rootEntries.length === 0" class="px-3 py-4 text-[12px] text-muted">目录为空</div>
      </template>
    </div>
  </div>
</template>
