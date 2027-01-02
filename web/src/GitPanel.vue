<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue"
import { api } from "./api"
import { app } from "./store"
import DiffView from "./DiffView.vue"
import Icon from "./Icon.vue"
import GitFileRow from "./GitFileRow.vue"
import GitSection from "./GitSection.vue"
import SelectMenu from "./SelectMenu.vue"
import type { SelectOption } from "./ui"
import { parseUnifiedDiff } from "./diff"
import {
  LANE_COLORS,
  type Branch,
  type Commit,
  type GitStatus,
  type GitView,
  type Worktree,
} from "./git"
import { basename, cx, fmtFullTime } from "./utils"

const props = defineProps<{ cwd?: string }>()

interface PrsData {
  available: boolean
  reason?: string
  error?: string
  items: any[]
}

const status = ref<GitStatus | null>(null)
const branches = ref<Branch[]>([])
const commits = ref<Commit[]>([])
const worktrees = ref<Worktree[]>([])
const prs = ref<PrsData | null>(null)
const err = ref("")
const loading = ref(false)
const branchOpen = ref(false)
const msg = ref("")
const busy = ref(false)
const view = ref<GitView>(null)
const wtName = ref("")
const prBody = ref("")
const prEvent = ref("COMMENT")
const mergeMethod = ref("merge")
const actionMsg = ref("")
const branchRef = ref<HTMLDivElement | null>(null)
let cwdRef = props.cwd

const PR_EVENTS = [
  { v: "COMMENT", l: "评论" },
  { v: "APPROVE", l: "批准" },
  { v: "REQUEST_CHANGES", l: "要求修改" },
]

const MERGE_METHODS: SelectOption[] = [
  { value: "merge", label: "merge commit" },
  { value: "squash", label: "squash" },
  { value: "rebase", label: "rebase" },
]

function q(extra: Record<string, string>) {
  return new URLSearchParams({ cwd: props.cwd || "", ...extra }).toString()
}

async function loadStatus() {
  if (!props.cwd) return
  try {
    const st = await api<GitStatus>(`/api/git/status?${q({})}`)
    status.value = st
    err.value = ""
  } catch (e: any) {
    if (e?.status !== 401) err.value = e?.message || "读取 Git 状态失败"
  }
}

async function loadAll() {
  const cwd = props.cwd
  if (!cwd) return
  loading.value = true
  try {
    const [st, br, lg, wt, pr] = await Promise.all([
      api<GitStatus>(`/api/git/status?cwd=${encodeURIComponent(cwd)}`),
      api<{ branches: Branch[] }>(`/api/git/branches?cwd=${encodeURIComponent(cwd)}`).catch(() => ({ branches: [] })),
      api<{ commits: Commit[] }>(`/api/git/log?cwd=${encodeURIComponent(cwd)}&limit=40`).catch(() => ({ commits: [] })),
      api<{ worktrees: Worktree[] }>(`/api/git/worktrees?cwd=${encodeURIComponent(cwd)}`).catch(() => ({ worktrees: [] })),
      api<PrsData>(`/api/git/prs?cwd=${encodeURIComponent(cwd)}`).catch(
        () => ({ available: false, reason: "读取 PR 失败", items: [] }),
      ),
    ])
    if (cwdRef !== props.cwd) return
    status.value = st
    branches.value = br.branches || []
    commits.value = lg.commits || []
    worktrees.value = wt.worktrees || []
    prs.value = pr
    err.value = ""
  } catch (e: any) {
    if (e?.status !== 401) err.value = e?.message || "读取 Git 信息失败"
  } finally {
    loading.value = false
  }
}

watch(
  () => props.cwd,
  (cwd) => {
    cwdRef = cwd
    status.value = null
    branches.value = []
    commits.value = []
    worktrees.value = []
    prs.value = null
    view.value = null
    err.value = ""
    msg.value = ""
    if (cwd) void loadAll()
  },
  { immediate: true },
)

// 焦点回到窗口时静默刷新状态（agent 可能在外部改了文件）
function onFocus() {
  if (props.cwd && !view.value) void loadStatus()
}
onMounted(() => window.addEventListener("focus", onFocus))
onBeforeUnmount(() => window.removeEventListener("focus", onFocus))

watch(branchOpen, (open, _, onCleanup) => {
  if (!open) return
  const close = (e: MouseEvent) => {
    if (branchRef.value && !branchRef.value.contains(e.target as Node)) branchOpen.value = false
  }
  window.addEventListener("mousedown", close)
  onCleanup(() => window.removeEventListener("mousedown", close))
})

async function run(fn: () => Promise<void>) {
  if (busy.value) return
  busy.value = true
  actionMsg.value = ""
  try {
    await fn()
  } catch (e: any) {
    if (e?.status !== 401) actionMsg.value = e?.message || "操作失败"
  } finally {
    busy.value = false
  }
}

function stage(paths: string[]) {
  return run(async () => {
    await api(`/api/git/stage`, { method: "POST", body: { cwd: props.cwd, paths } })
    await loadAll()
  })
}

function unstage(paths: string[]) {
  return run(async () => {
    await api(`/api/git/unstage`, { method: "POST", body: { cwd: props.cwd, paths } })
    await loadAll()
  })
}

async function discard(paths: string[]) {
  const ok = await app.confirm({
    title: "放弃未暂存修改",
    message: "确定放弃对以下文件的未暂存修改？此操作不可撤销。",
    detail: paths.join("\n"),
    tone: "danger",
    confirmLabel: "放弃修改",
  })
  if (!ok) return
  void run(async () => {
    await api(`/api/git/discard`, { method: "POST", body: { cwd: props.cwd, paths } })
    await loadAll()
  })
}

function commit() {
  return run(async () => {
    if (!msg.value.trim()) {
      actionMsg.value = "请填写提交说明"
      return
    }
    const res = await api<{ sha: string }>(`/api/git/commit`, { method: "POST", body: { cwd: props.cwd, message: msg.value } })
    msg.value = ""
    actionMsg.value = `已提交 ${res.sha.slice(0, 7)}`
    await loadAll()
  })
}

function checkout(branch: string) {
  branchOpen.value = false
  void run(async () => {
    await api(`/api/git/checkout`, { method: "POST", body: { cwd: props.cwd, branch } })
    await loadAll()
  })
}

async function openDiff(path: string, staged: boolean) {
  view.value = { type: "diff", path, staged, diff: "", loading: true }
  try {
    const data = await api<{ path: string; diff: string }>(`/api/git/diff?${q({ path, staged: staged ? "1" : "0" })}`)
    const cur = view.value
    if (cur && cur.type === "diff") view.value = { ...cur, diff: data.diff, loading: false }
  } catch (e: any) {
    const text = e?.message || "读取 diff 失败"
    const cur = view.value
    if (cur && cur.type === "diff") view.value = { ...cur, diff: `读取失败：${text}`, loading: false }
  }
}

async function openCommit(hash: string) {
  view.value = { type: "commit", hash, loading: true }
  try {
    const detail = await api<{ hash: string; message: string; diff: string }>(`/api/git/commit?${q({ hash })}`)
    const cur = view.value
    if (cur && cur.type === "commit") view.value = { ...cur, detail, loading: false }
  } catch (e: any) {
    const cur = view.value
    if (cur && cur.type === "commit") {
      view.value = { ...cur, detail: { hash, message: "读取失败：" + (e?.message || ""), diff: "" }, loading: false }
    }
  }
}

async function openPR(number: number) {
  view.value = { type: "pr", number, loading: true }
  prBody.value = ""
  prEvent.value = "COMMENT"
  try {
    const detail = await api<any>(`/api/git/pr?${q({ number: String(number) })}`)
    const cur = view.value
    if (cur && cur.type === "pr") view.value = { ...cur, detail, loading: false }
  } catch (e: any) {
    const cur = view.value
    if (cur && cur.type === "pr") {
      view.value = { ...cur, detail: { error: e?.message || "读取 PR 失败" }, loading: false }
    }
  }
}

function submitReview() {
  return run(async () => {
    const cur = view.value
    if (!cur || cur.type !== "pr" || !cur.detail) return
    await api(`/api/git/pr/review`, {
      method: "POST",
      body: {
        cwd: props.cwd,
        number: cur.number,
        event: prEvent.value,
        body: prBody.value,
        headSha: cur.detail.headRefOid,
      },
    })
    actionMsg.value = `PR #${cur.number} 已提交评审（${prEvent.value}）`
    prBody.value = ""
  })
}

async function mergePR() {
  const current = view.value
  if (!current || current.type !== "pr" || !current.detail) return
  const ok = await app.confirm({
    title: "合并 PR",
    message: `确定用 ${mergeMethod.value} 方式合并 PR #${current.number}？`,
    icon: "git-pr",
    confirmLabel: "合并",
  })
  if (!ok) return
  void run(async () => {
    const cur = view.value
    if (!cur || cur.type !== "pr" || !cur.detail) return
    await api(`/api/git/pr/merge`, {
      method: "POST",
      body: { cwd: props.cwd, number: cur.number, method: mergeMethod.value, headSha: cur.detail.headRefOid },
    })
    actionMsg.value = `PR #${cur.number} 已合并`
    view.value = null
    await loadAll()
  })
}

function addWorktree() {
  return run(async () => {
    if (!wtName.value.trim()) return
    await api(`/api/git/worktrees`, { method: "POST", body: { cwd: props.cwd, name: wtName.value.trim() } })
    wtName.value = ""
    await loadAll()
  })
}

async function removeWorktree(path: string) {
  const ok = await app.confirm({
    title: "移除托管工作树",
    message: "确定移除托管工作树？",
    detail: path,
    tone: "danger",
    confirmLabel: "移除",
  })
  if (!ok) return
  void run(async () => {
    await api(`/api/git/worktrees?${q({ path })}`, { method: "DELETE" })
    await loadAll()
  })
}

const grouped = computed(() => {
  const files = status.value?.files || []
  return {
    conflict: files.filter((f) => f.groups.includes("conflict")),
    staged: files.filter((f) => f.groups.includes("staged")),
    changes: files.filter((f) => f.groups.includes("changes")),
  }
})

// 分支图里按提交顺序取色（只做展示用）
function laneOf(c: Commit, idx: number) {
  if (c.refs?.some((r) => r.includes("HEAD"))) return LANE_COLORS[0]
  return LANE_COLORS[1 + (idx % 4)]
}

const notRepo = computed(() => !!status.value && !status.value.isRepo)
const stagedCount = computed(() => grouped.value.staged.length)
const commitLabel = computed(() =>
  stagedCount.value > 0 ? `提交（${stagedCount.value} 个已暂存文件）` : "提交（请先暂存文件）",
)

const diffView = computed(() => (view.value && view.value.type === "diff" ? view.value : null))
const commitView = computed(() => (view.value && view.value.type === "commit" ? view.value : null))
const prView = computed(() => (view.value && view.value.type === "pr" ? view.value : null))
const prDetail = computed(() => prView.value?.detail)
const canMerge = computed(() => {
  const d = prDetail.value
  return !!d && !d.error && d.state === "OPEN"
})
const diffLines = computed(() => (diffView.value && !diffView.value.loading ? parseUnifiedDiff(diffView.value.diff) : []))
const commitLines = computed(() => (commitView.value?.detail?.diff ? parseUnifiedDiff(commitView.value.detail.diff) : []))
const prLines = computed(() => (prDetail.value?.diff ? parseUnifiedDiff(prDetail.value.diff) : []))
</script>

<template>
  <div v-if="!cwd" class="flex flex-1 items-center justify-center px-6 text-center text-[12.5px] text-muted">
    当前对话还没有工作目录
  </div>

  <!-- ---------- 详情视图：diff ---------- -->
  <div v-else-if="diffView" class="flex min-h-0 flex-1 flex-col">
    <div class="flex shrink-0 items-center gap-1.5 border-b border-line px-2.5 py-2">
      <button
        type="button"
        class="rounded-md p-1.5 text-muted transition-colors hover:bg-canvas hover:text-ink"
        aria-label="返回"
        @click="view = null"
      >
        <Icon name="arrow-left" :size="15" />
      </button>
      <div class="min-w-0 flex-1">
        <div class="truncate text-[13px] font-medium text-ink">{{ basename(diffView.path) }}</div>
        <div class="truncate text-[11px] text-faint">
          {{ diffView.staged ? "已暂存改动" : "未暂存改动" }} · {{ diffView.path }}
        </div>
      </div>
    </div>
    <div class="dsh-scroll min-h-0 flex-1 overflow-auto bg-canvas p-3">
      <div v-if="diffView.loading" class="py-6 text-center text-[12px] text-muted">正在读取 diff…</div>
      <div v-else-if="diffView.diff.trim() === ''" class="py-6 text-center text-[12px] text-muted">没有可显示的差异</div>
      <DiffView v-else :lines="diffLines" :max-height="99999" />
    </div>
  </div>

  <!-- ---------- 详情视图：commit ---------- -->
  <div v-else-if="commitView" class="flex min-h-0 flex-1 flex-col">
    <div class="flex shrink-0 items-center gap-1.5 border-b border-line px-2.5 py-2">
      <button
        type="button"
        class="rounded-md p-1.5 text-muted transition-colors hover:bg-canvas hover:text-ink"
        aria-label="返回"
        @click="view = null"
      >
        <Icon name="arrow-left" :size="15" />
      </button>
      <div class="min-w-0 flex-1">
        <div class="truncate font-mono text-[12.5px] font-medium text-ink">{{ commitView.hash.slice(0, 10) }}</div>
        <div class="text-[11px] text-faint">提交详情</div>
      </div>
    </div>
    <div class="dsh-scroll min-h-0 flex-1 overflow-auto bg-canvas p-3">
      <div v-if="commitView.loading" class="py-6 text-center text-[12px] text-muted">读取中…</div>
      <template v-else-if="commitView.detail">
        <pre class="mb-3 whitespace-pre-wrap rounded-card border border-line bg-panel px-3 py-2.5 text-[12.5px] leading-relaxed text-ink">{{ commitView.detail.message }}</pre>
        <DiffView v-if="commitView.detail.diff.trim()" :lines="commitLines" :max-height="99999" />
        <div v-else class="text-[12px] text-muted">没有差异内容</div>
      </template>
    </div>
  </div>

  <!-- ---------- 详情视图：PR ---------- -->
  <div v-else-if="prView" class="flex min-h-0 flex-1 flex-col">
    <div class="flex shrink-0 items-center gap-1.5 border-b border-line px-2.5 py-2">
      <button
        type="button"
        class="rounded-md p-1.5 text-muted transition-colors hover:bg-canvas hover:text-ink"
        aria-label="返回"
        @click="view = null; actionMsg = ''"
      >
        <Icon name="arrow-left" :size="15" />
      </button>
      <div class="min-w-0 flex-1">
        <div class="truncate text-[13px] font-medium text-ink">
          PR #{{ prView.number }} {{ prDetail?.title ? "· " + prDetail.title : "" }}
        </div>
        <div class="text-[11px] text-faint">PR 评审与合并（gh）</div>
      </div>
    </div>
    <div class="dsh-scroll min-h-0 flex-1 overflow-auto bg-canvas p-3">
      <div v-if="prView.loading" class="py-6 text-center text-[12px] text-muted">正在读取 PR…</div>
      <div v-else-if="prDetail?.error" class="rounded-card border border-danger/25 bg-danger/8 px-3 py-2 text-[12.5px] text-danger">
        {{ prDetail.error }}
      </div>
      <div v-else-if="prDetail" class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center gap-1.5 text-[11px]">
          <span
            :class="
              cx(
                'rounded-full px-2 py-0.5 font-medium',
                prDetail.state === 'OPEN' ? 'bg-ok/12 text-ok' : 'bg-panel-strong text-muted',
              )
            "
          >
            {{ prDetail.state }}
          </span>
          <span class="rounded-full bg-panel px-2 py-0.5 text-muted">{{ prDetail.headRefName }} → {{ prDetail.baseRefName }}</span>
          <span class="text-ok">+{{ prDetail.additions ?? 0 }}</span>
          <span class="text-danger">−{{ prDetail.deletions ?? 0 }}</span>
          <span v-if="prDetail.reviewDecision" class="rounded-full bg-panel px-2 py-0.5 text-muted">{{ prDetail.reviewDecision }}</span>
          <span v-if="prDetail.author?.login" class="text-faint">@{{ prDetail.author.login }}</span>
        </div>

        <div
          v-if="prDetail.body"
          class="whitespace-pre-wrap rounded-card border border-line bg-panel px-3 py-2.5 text-[12.5px] leading-relaxed text-ink-2"
        >
          {{ prDetail.body }}
        </div>

        <div v-if="Array.isArray(prDetail.files) && prDetail.files.length > 0" class="rounded-card border border-line bg-panel px-2.5 py-1.5">
          <div v-for="f in prDetail.files" :key="f.path" class="flex items-center gap-2 py-0.5 text-[11.5px]">
            <span class="min-w-0 flex-1 truncate text-ink-2">{{ f.path }}</span>
            <span class="shrink-0 text-ok">+{{ f.additions ?? 0 }}</span>
            <span class="shrink-0 text-danger">−{{ f.deletions ?? 0 }}</span>
          </div>
        </div>

        <div v-if="prDetail.diff">
          <div class="mb-1.5 text-[12px] font-semibold text-muted">Diff</div>
          <DiffView :lines="prLines" :max-height="420" />
        </div>

        <div v-if="actionMsg" class="rounded-card bg-panel px-3 py-2 text-[12px] text-ink-2">{{ actionMsg }}</div>

        <div class="rounded-card border border-line bg-panel p-3">
          <div class="mb-2 text-[12px] font-semibold text-muted">提交评审</div>
          <div class="mb-2 flex gap-1.5">
            <button
              v-for="o in PR_EVENTS"
              :key="o.v"
              type="button"
              :class="
                cx(
                  'rounded-full px-2.5 py-1 text-[11.5px] transition-colors',
                  prEvent === o.v ? 'bg-brand text-white' : 'bg-canvas text-muted hover:text-ink',
                )
              "
              @click="prEvent = o.v"
            >
              {{ o.l }}
            </button>
          </div>
          <textarea
            v-model="prBody"
            rows="3"
            placeholder="评审意见（可选）"
            class="mb-2 w-full resize-y rounded-card border border-line bg-canvas px-2.5 py-2 text-[12.5px] text-ink outline-none placeholder:text-faint focus:border-brand"
          />
          <button
            type="button"
            :disabled="busy"
            class="rounded-card bg-brand px-3 py-1.5 text-[12.5px] font-medium text-white transition-colors hover:bg-brand-hover disabled:opacity-50"
            @click="submitReview()"
          >
            提交评审
          </button>
        </div>

        <div v-if="canMerge" class="rounded-card border border-line bg-panel p-3">
          <div class="mb-2 text-[12px] font-semibold text-muted">合并 PR</div>
          <div class="flex items-center gap-1.5">
            <SelectMenu
              class="w-[140px] shrink-0"
              size="sm"
              :model-value="mergeMethod"
              :options="MERGE_METHODS"
              @update:model-value="(v) => (mergeMethod = v)"
            />
            <button
              type="button"
              :disabled="busy"
              class="rounded-card bg-brand px-3 py-1.5 text-[12.5px] font-medium text-white transition-colors hover:bg-brand-hover disabled:opacity-50"
              @click="mergePR()"
            >
              合并
            </button>
            <a :href="prDetail.url" target="_blank" rel="noreferrer" class="ml-auto text-[11.5px] text-brand hover:underline">
              在 GitHub 打开
            </a>
          </div>
          <p class="mt-2 text-[11px] leading-relaxed text-faint">
            合并与评审都会带上 head commit 校验（--match-head-commit），PR 被更新后会拒绝操作。
          </p>
        </div>
      </div>
    </div>
  </div>

  <!-- ---------- 主视图 ---------- -->
  <div v-else class="flex min-h-0 flex-1 flex-col">
    <!-- 仓库头：分支 + 同步状态 -->
    <div class="relative flex shrink-0 items-center gap-1.5 border-b border-line px-3 py-2">
      <div ref="branchRef" class="relative min-w-0">
        <button
          type="button"
          :disabled="notRepo"
          class="flex max-w-[230px] items-center gap-1.5 rounded-card border border-line bg-canvas px-2.5 py-1.5 text-[12.5px] text-ink transition-colors hover:border-line-strong disabled:opacity-50"
          @click="branchOpen = !branchOpen"
        >
          <Icon name="git-branch" :size="14" class="shrink-0 text-muted" />
          <span class="truncate font-medium">{{ status?.branch || (status?.detached ? "detached" : "—") }}</span>
          <Icon name="chevron-down" :size="12" class="shrink-0 text-faint" />
        </button>
        <div
          v-if="branchOpen"
          class="fade-in dsh-scroll absolute left-0 top-[calc(100%+6px)] z-30 max-h-[320px] w-[260px] overflow-auto rounded-card border border-line bg-canvas p-1.5 shadow-soft"
        >
          <div class="px-2.5 py-1 text-[11px] text-faint">本地分支</div>
          <div v-if="branches.length === 0" class="px-2.5 py-2 text-[12px] text-muted">没有分支</div>
          <button
            v-for="b in branches"
            :key="b.name"
            type="button"
            :class="
              cx(
                'flex w-full items-center gap-2 rounded-[10px] px-2.5 py-1.5 text-left text-[12.5px] transition-colors',
                b.current ? 'bg-brand-soft text-brand' : 'text-ink hover:bg-panel',
              )
            "
            @click="!b.current && checkout(b.name)"
          >
            <span class="min-w-0 flex-1 truncate">{{ b.name }}</span>
            <Icon v-if="b.current" name="check" :size="13" class="shrink-0" />
          </button>
        </div>
      </div>
      <span v-if="status && (status.ahead || status.behind)" class="flex shrink-0 items-center gap-1 text-[11px] text-muted">
        <span v-if="status.ahead" title="领先上游">↑{{ status.ahead }}</span>
        <span v-if="status.behind" title="落后上游">↓{{ status.behind }}</span>
      </span>
      <div class="flex-1" />
      <button
        type="button"
        class="rounded-md p-1.5 text-muted transition-colors hover:bg-canvas hover:text-ink"
        aria-label="刷新 Git 状态"
        title="刷新"
        @click="loadAll()"
      >
        <Icon name="refresh" :size="14" :class="loading ? 'spin' : ''" />
      </button>
    </div>

    <div class="dsh-scroll min-h-0 flex-1 overflow-auto">
      <div v-if="err" class="m-3 rounded-card border border-danger/25 bg-danger/8 px-3 py-2 text-[12.5px] text-danger">{{ err }}</div>
      <div v-if="!status && !err" class="px-4 py-6 text-center text-[12px] text-muted">读取 Git 状态…</div>
      <div v-if="notRepo" class="px-5 py-8 text-center text-[12.5px] leading-relaxed text-muted">
        当前工作目录不是 Git 仓库
        <br />
        <span class="text-[11.5px] text-faint">在项目目录执行 git init 后刷新即可使用</span>
      </div>

      <template v-if="status?.isRepo">
        <div v-if="actionMsg" class="mx-3 mt-3 rounded-card bg-panel-strong px-3 py-2 text-[12px] text-ink-2">{{ actionMsg }}</div>

        <!-- 冲突 -->
        <GitSection v-if="grouped.conflict.length > 0" title="冲突" :count="grouped.conflict.length">
          <GitFileRow v-for="file in grouped.conflict" :key="'c-' + file.path" :file="file" @open="openDiff(file.path, false)">
            <button
              type="button"
              class="rounded px-1.5 py-0.5 text-[11px] text-brand hover:bg-brand-soft"
              title="标记为已解决（git add）"
              @click="stage([file.path])"
            >
              标记已解决
            </button>
          </GitFileRow>
        </GitSection>

        <!-- 更改 -->
        <GitSection title="更改" :count="grouped.changes.length">
          <template #right>
            <button
              v-if="grouped.changes.length > 0"
              type="button"
              class="rounded-md px-2 py-1 text-[11.5px] text-muted transition-colors hover:bg-canvas hover:text-ink"
              title="全部暂存"
              @click="stage(grouped.changes.map((x) => x.path))"
            >
              全部暂存
            </button>
          </template>
          <div v-if="grouped.changes.length === 0" class="px-1.5 py-1 text-[12px] text-faint">没有未暂存的改动</div>
          <template v-else>
            <GitFileRow v-for="file in grouped.changes" :key="'w-' + file.path" :file="file" @open="openDiff(file.path, false)">
              <button
                type="button"
                class="rounded p-1 text-muted transition-colors hover:bg-danger/10 hover:text-danger"
                aria-label="放弃修改"
                title="放弃修改"
                @click="discard([file.path])"
              >
                <Icon name="trash" :size="13" />
              </button>
              <button
                type="button"
                class="rounded p-1 text-muted transition-colors hover:bg-brand-soft hover:text-brand"
                aria-label="暂存"
                title="暂存"
                @click="stage([file.path])"
              >
                <Icon name="plus" :size="13" />
              </button>
            </GitFileRow>
          </template>
        </GitSection>

        <!-- 暂存 -->
        <GitSection title="已暂存" :count="grouped.staged.length">
          <template #right>
            <button
              v-if="grouped.staged.length > 0"
              type="button"
              class="rounded-md px-2 py-1 text-[11.5px] text-muted transition-colors hover:bg-canvas hover:text-ink"
              title="全部取消暂存"
              @click="unstage(grouped.staged.map((x) => x.path))"
            >
              全部取消
            </button>
          </template>
          <div v-if="grouped.staged.length === 0" class="px-1.5 py-1 text-[12px] text-faint">还没有暂存的文件</div>
          <template v-else>
            <GitFileRow v-for="file in grouped.staged" :key="'s-' + file.path" :file="file" @open="openDiff(file.path, true)">
              <button
                type="button"
                class="rounded p-1 text-muted transition-colors hover:bg-canvas hover:text-ink"
                aria-label="取消暂存"
                title="取消暂存"
                @click="unstage([file.path])"
              >
                <Icon name="x" :size="13" />
              </button>
            </GitFileRow>
          </template>
        </GitSection>

        <!-- 提交 -->
        <GitSection title="提交" :count="stagedCount">
          <textarea
            v-model="msg"
            rows="3"
            placeholder="提交说明（首行概括改动）"
            class="mb-2 w-full resize-y rounded-card border border-line bg-canvas px-2.5 py-2 text-[12.5px] leading-relaxed text-ink outline-none placeholder:text-faint focus:border-brand"
          />
          <button
            type="button"
            :disabled="busy || stagedCount === 0 || !msg.trim()"
            class="flex h-8 w-full items-center justify-center gap-1.5 rounded-card bg-brand text-[12.5px] font-medium text-white transition-colors hover:bg-brand-hover disabled:opacity-40"
            @click="commit()"
          >
            <Icon name="check" :size="13" />
            {{ commitLabel }}
          </button>
        </GitSection>

        <!-- 提交图 -->
        <GitSection title="提交图" :count="commits.length">
          <div v-if="commits.length === 0" class="px-1.5 py-1 text-[12px] text-faint">还没有提交</div>
          <div v-else class="flex flex-col">
            <button
              v-for="(c, idx) in commits"
              :key="c.hash"
              type="button"
              class="side-row group flex items-start gap-2 rounded-md px-1.5 py-1.5 text-left"
              @click="openCommit(c.hash)"
            >
              <span class="relative flex h-full w-4 shrink-0 justify-center self-stretch">
                <span class="absolute inset-y-0 w-px bg-line" />
                <span
                  class="relative z-10 mt-1 h-2.5 w-2.5 rounded-full ring-2 ring-panel"
                  :style="{ backgroundColor: laneOf(c, idx) }"
                />
              </span>
              <span class="min-w-0 flex-1">
                <span class="flex flex-wrap items-center gap-1">
                  <span
                    v-for="r in c.refs || []"
                    :key="r"
                    :class="
                      cx(
                        'rounded px-1 py-px text-[10px] font-medium',
                        r.includes('HEAD') ? 'bg-brand-soft text-brand' : 'bg-panel-strong text-muted',
                      )
                    "
                  >
                    {{ r.replace(/^HEAD -> /, "") }}
                  </span>
                  <span class="min-w-0 flex-1 truncate text-[12.5px] text-ink group-hover:text-ink">{{ c.subject }}</span>
                </span>
                <span class="mt-0.5 flex items-center gap-2 text-[10.5px] text-faint">
                  <span class="font-mono">{{ c.hash.slice(0, 7) }}</span>
                  <span class="truncate">{{ c.author }}</span>
                  <span class="ml-auto shrink-0">{{ fmtFullTime(c.time * 1000) }}</span>
                </span>
              </span>
            </button>
          </div>
        </GitSection>

        <!-- 工作树 -->
        <GitSection title="工作树" :count="worktrees.length">
          <div class="flex flex-col gap-1">
            <div v-for="w in worktrees" :key="w.path" class="flex items-center gap-1.5 rounded-md px-1.5 py-1.5 text-[12px]">
              <span class="min-w-0 flex-1">
                <span class="flex items-center gap-1.5">
                  <span class="truncate font-medium text-ink">{{ basename(w.path) || w.path }}</span>
                  <span v-if="w.main" class="rounded bg-brand-soft px-1 text-[10px] text-brand">主</span>
                  <span v-if="w.managed" class="rounded bg-panel-strong px-1 text-[10px] text-muted">托管</span>
                </span>
                <span class="block truncate text-[10.5px] text-faint">{{ w.branch || "detached" }} · {{ w.path }}</span>
              </span>
              <button
                v-if="w.managed"
                type="button"
                class="rounded p-1 text-muted transition-colors hover:bg-danger/10 hover:text-danger"
                aria-label="移除工作树"
                title="移除托管工作树"
                @click="removeWorktree(w.path)"
              >
                <Icon name="trash" :size="13" />
              </button>
            </div>
          </div>
          <div class="mt-2 flex items-center gap-1.5">
            <input
              v-model="wtName"
              placeholder="新工作树名（字母/数字/-/_）"
              class="h-8 min-w-0 flex-1 rounded-card border border-line bg-canvas px-2.5 text-[12px] text-ink outline-none placeholder:text-faint focus:border-brand"
              @keydown.enter="addWorktree()"
            />
            <button
              type="button"
              :disabled="busy || !wtName.trim()"
              class="h-8 shrink-0 rounded-card border border-line bg-canvas px-2.5 text-[12px] text-ink transition-colors hover:border-line-strong disabled:opacity-40"
              @click="addWorktree()"
            >
              新建
            </button>
          </div>
          <p class="mt-1.5 text-[11px] leading-relaxed text-faint">
            工作树创建在 .claude/worktrees/&lt;名称&gt;，分支 ccw/&lt;名称&gt;
          </p>
        </GitSection>

        <!-- PR -->
        <GitSection title="PR / MR" :count="prs?.items?.length || 0">
          <div v-if="!prs" class="px-1.5 py-1 text-[12px] text-faint">读取中…</div>
          <div v-else-if="!prs.available" class="px-1.5 py-1 text-[12px] text-muted">
            {{ prs.reason || "gh CLI 不可用" }}
            <div class="mt-1 text-[11px] text-faint">安装 GitHub CLI（gh）并完成 gh auth login 后可在此评审与合并 PR</div>
          </div>
          <div v-else-if="prs.error" class="px-1.5 py-1 text-[12px] text-danger">{{ prs.error }}</div>
          <div v-else-if="prs.items.length === 0" class="px-1.5 py-1 text-[12px] text-faint">没有开放中的 PR</div>
          <div v-else class="flex flex-col gap-1">
            <button
              v-for="p in prs.items"
              :key="p.number"
              type="button"
              class="side-row flex items-start gap-2 rounded-md px-1.5 py-1.5 text-left"
              @click="openPR(p.number)"
            >
              <span class="mt-0.5 shrink-0 text-muted">
                <Icon name="git-pr" :size="14" />
              </span>
              <span class="min-w-0 flex-1">
                <span class="block truncate text-[12.5px] text-ink">#{{ p.number }} {{ p.title }}</span>
                <span class="mt-0.5 block truncate text-[10.5px] text-faint">
                  {{ p.headRefName }} → {{ p.baseRefName }}{{ p.author?.login ? ` · @${p.author.login}` : "" }}{{ p.isDraft ? " · 草稿" : "" }}
                </span>
              </span>
            </button>
          </div>
        </GitSection>
      </template>
    </div>
  </div>
</template>
