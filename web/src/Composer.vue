<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue"
import { uploadFile } from "./api"
import { app } from "./store"
import type { AttachmentMeta, QueuedMessage } from "./types"
import Icon from "./Icon.vue"
import { cx, fmtBytes } from "./utils"

const EMPTY_QUEUE: QueuedMessage[] = []

const EFFORTS: Array<{ value: string; label: string; desc: string }> = [
  { value: "", label: "默认", desc: "跟随 claude 默认策略" },
  { value: "low", label: "low", desc: "最轻量，响应更快" },
  { value: "medium", label: "medium", desc: "速度与质量的平衡" },
  { value: "high", label: "high", desc: "更充分的推理" },
  { value: "xhigh", label: "xhigh", desc: "更深入的推理" },
  { value: "max", label: "max", desc: "最大推理深度（较慢）" },
]

const PERM_MODES: Array<{ value: string; label: string; desc: string }> = [
  { value: "default", label: "默认权限", desc: "工具调用前询问" },
  { value: "acceptEdits", label: "自动接受编辑", desc: "文件编辑自动通过，命令仍询问" },
  { value: "auto", label: "自动模式", desc: "模型分类器自动批准 / 拒绝，无需逐条确认" },
  { value: "plan", label: "计划模式", desc: "只读分析与规划，不改文件" },
  { value: "bypassPermissions", label: "跳过权限", desc: "所有工具直接执行（危险）" },
]

const text = ref("")
const attachments = ref<AttachmentMeta[]>([])
const uploading = ref(0)
const permOpen = ref(false)
const modelOpen = ref(false)
const modelSub = ref<"root" | "providers" | "effort">("root")
const editing = ref<string | null>(null)
const editText = ref("")

const textareaRef = ref<HTMLTextAreaElement | null>(null)
const fileRef = ref<HTMLInputElement | null>(null)
const permRef = ref<HTMLDivElement | null>(null)
const modelRef = ref<HTMLDivElement | null>(null)

const queue = computed(() => (app.activeId ? app.queue[app.activeId] ?? EMPTY_QUEUE : EMPTY_QUEUE))
const conv = computed(() => app.conversations.find((c) => c.id === app.activeId))
const state = computed(() => (app.activeId ? app.states[app.activeId] || "offline" : "offline"))
const busy = computed(() => state.value === "busy" || state.value === "starting")

const effPerm = computed(() => conv.value?.permissionMode || app.settings.defaultPermissionMode || "default")
const rootUser = computed(() => !!app.me?.isRoot)
// root 下 claude CLI 禁止「跳过权限」，该选项置灰并说明原因
const permModes = computed(() =>
  PERM_MODES.map((m) => {
    const blocked = m.value === "bypassPermissions" && rootUser.value
    return { ...m, disabled: blocked, desc: blocked ? "当前以 root 运行，claude CLI 禁止此模式" : m.desc }
  }),
)
const effProvider = computed(() => (conv.value ? conv.value.providerId || app.settings.defaultProviderId || "" : app.settings.defaultProviderId || ""))
const effModel = computed(() => (conv.value ? conv.value.model || app.settings.defaultModel || "" : app.settings.defaultModel || ""))
const effEffort = computed(() => (conv.value ? conv.value.effort || "" : app.settings.defaultEffort || ""))

const provider = computed(() => app.providers.find((p) => p.id === effProvider.value))
const providerName = computed(() => provider.value?.name || (effProvider.value ? effProvider.value : "未选择提供商"))
const modelLabel = computed(() => effModel.value || "未选择模型")
const canInterject = computed(() => !!app.activeId && (busy.value || queue.value.length > 0))

// 清空草稿：切换对话时不保留上一条的输入内容（附件一起清）
watch(
  () => app.activeId,
  () => {
    text.value = ""
    attachments.value = []
    editing.value = null
    if (!busy.value) nextTick(() => textareaRef.value?.focus())
  },
)

function onDocDown(e: MouseEvent) {
  if (permRef.value && !permRef.value.contains(e.target as Node)) permOpen.value = false
  if (modelRef.value && !modelRef.value.contains(e.target as Node)) {
    modelOpen.value = false
    modelSub.value = "root"
  }
}
onMounted(() => {
  document.addEventListener("mousedown", onDocDown)
  void nextTick(() => {
    resize()
    if (!busy.value) textareaRef.value?.focus()
  })
})
onBeforeUnmount(() => document.removeEventListener("mousedown", onDocDown))

function resize() {
  const el = textareaRef.value
  if (!el) return
  el.style.height = "auto"
  el.style.height = Math.min(el.scrollHeight, 220) + "px"
}

async function pickFiles(files: FileList | null) {
  if (!files || !files.length) return
  for (const f of Array.from(files)) {
    uploading.value++
    try {
      const meta = await uploadFile(f, app.activeId || undefined)
      attachments.value = [...attachments.value, meta]
    } catch (e: any) {
      app.toast(e.message || `上传失败：${f.name}`)
    } finally {
      uploading.value--
    }
  }
  if (fileRef.value) fileRef.value.value = ""
}

function submit(interjectNow = false) {
  const body = text.value.trim()
  if (!body && attachments.value.length === 0) return
  if (interjectNow && app.activeId && (busy.value || queue.value.length > 0)) {
    void app.interject(body, attachments.value)
  } else {
    void app.sendMessage(body, attachments.value)
  }
  text.value = ""
  attachments.value = []
  requestAnimationFrame(resize)
}

function onKeyDown(e: KeyboardEvent) {
  if (e.key === "Enter" && !e.shiftKey && !e.isComposing) {
    e.preventDefault()
    if (e.ctrlKey || e.metaKey) {
      // Ctrl/⌘+Enter：立刻插话（优先于排队）
      if (busy.value || queue.value.length > 0) {
        submit(true)
      } else {
        submit()
      }
    } else {
      submit()
    }
  }
}

async function choosePerm(mode: string) {
  permOpen.value = false
  if (mode === "bypassPermissions" && rootUser.value) {
    app.toast("当前以 root 身份运行，claude CLI 禁止「跳过权限」模式")
    return
  }
  if (mode === "bypassPermissions" && effPerm.value !== "bypassPermissions") {
    const ok = await app.confirm({
      title: "启用「跳过权限」",
      message: "「跳过权限」会让 Claude 不经询问直接执行所有工具（包括任意命令与文件修改）。确定在当前对话启用吗？",
      tone: "danger",
      icon: "shield",
      confirmLabel: "启用跳过权限",
    })
    if (!ok) return
  }
  if (app.activeId) {
    await app.setPermissionMode(mode)
  } else {
    await fetch("/api/settings", { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ defaultPermissionMode: mode }) })
    void app.loadSettings()
  }
}

function chooseModel(providerId: string, model: string) {
  modelOpen.value = false
  modelSub.value = "root"
  void app.setModelSelection({ providerId, model })
}
function chooseEffort(effort: string) {
  modelOpen.value = false
  modelSub.value = "root"
  void app.setModelSelection({ effort })
}

function commitEdit(q: QueuedMessage) {
  if (app.activeId) app.updateQueued(app.activeId, q.id, editText.value)
  editing.value = null
}
</script>

<template>
  <div class="shrink-0 px-4 pb-4 pt-1">
    <div class="mx-auto w-full max-w-[820px]">
      <!-- 待发送队列 -->
      <div v-if="queue.length > 0" class="mb-2 space-y-1.5 rounded-[14px] border border-line bg-panel/70 p-2">
        <div class="chat-caption flex items-center gap-2 px-1 text-muted">
          <span>待发送（{{ queue.length }}）</span>
          <span class="text-faint">· 本轮结束后自动依次发出</span>
        </div>
        <div v-for="q in queue" :key="q.id" class="flex items-start gap-2 rounded-[10px] bg-canvas px-2.5 py-1.5">
          <input
            v-if="editing === q.id"
            v-model="editText"
            autofocus
            class="chat-secondary min-w-0 flex-1 bg-transparent text-ink outline-none"
            @keydown="
              (e) => {
                if (e.key === 'Enter' && !e.isComposing) {
                  if (!e.shiftKey) {
                    e.preventDefault()
                    commitEdit(q)
                  }
                } else if (e.key === 'Escape') {
                  editing = null
                }
              }
            "
            @blur="commitEdit(q)"
          />
          <button
            v-else
            type="button"
            class="chat-secondary min-w-0 flex-1 truncate text-left text-ink-2 hover:text-ink"
            title="点击编辑"
            @click="
              () => {
                if (busy) return
                editing = q.id
                editText = q.text
              }
            "
          >
            {{ q.text || "（仅附件）" }}
            <span v-if="q.attachments.length > 0" class="ml-1 text-faint">[{{ q.attachments.length }} 个附件]</span>
          </button>
          <button
            type="button"
            class="shrink-0 rounded-md p-1 text-faint hover:bg-black/5 hover:text-danger"
            title="移除"
            @click="app.activeId && app.removeQueued(app.activeId, q.id)"
          >
            <Icon name="x" :size="13" />
          </button>
        </div>
      </div>

      <!-- 输入卡片 -->
      <div class="rounded-[20px] border border-line-strong bg-canvas p-2.5 shadow-soft transition focus-within:border-brand/50">
        <div v-if="attachments.length > 0" class="mb-2 flex flex-wrap gap-1.5 px-1">
          <span v-for="a in attachments" :key="a.id" class="flex max-w-[220px] items-center gap-1.5 rounded-lg border border-line bg-panel px-2 py-1 text-[12px] text-ink-2">
            <span class="truncate">{{ a.name }}</span>
            <span class="shrink-0 text-faint">{{ fmtBytes(a.size) }}</span>
            <button type="button" class="shrink-0 text-faint hover:text-danger" @click="attachments = attachments.filter((x) => x.id !== a.id)">
              <Icon name="x" :size="12" />
            </button>
          </span>
        </div>
        <textarea
          ref="textareaRef"
          v-model="text"
          rows="1"
          :placeholder="busy ? '本轮进行中，输入后按 Enter 排队，Ctrl/⌘+Enter 立刻插话…' : '给 Claude 发消息…'"
          class="chat-text block max-h-[220px] w-full resize-none bg-transparent px-2 py-1.5 text-ink outline-none placeholder:text-faint"
          @input="resize"
          @keydown="onKeyDown"
        />
        <div class="mt-1 flex items-center gap-1.5">
          <input ref="fileRef" type="file" multiple class="hidden" @change="pickFiles(($event.target as HTMLInputElement).files)" />
          <button
            type="button"
            :disabled="uploading > 0"
            class="flex h-8 w-8 items-center justify-center rounded-full text-muted transition hover:bg-panel hover:text-ink"
            title="添加文件或图片"
            @click="fileRef?.click()"
          >
            <span v-if="uploading > 0" class="chat-caption text-brand">{{ uploading }}</span>
            <Icon v-else name="paperclip" :size="16" />
          </button>

          <!-- 权限模式 -->
          <div ref="permRef" class="relative">
            <button
              type="button"
              :class="
                cx(
                  'flex h-8 items-center gap-1.5 rounded-full border px-2.5 text-[12px] transition',
                  effPerm === 'bypassPermissions' ? 'border-danger/40 text-danger' : 'border-line text-ink-2 hover:bg-panel',
                )
              "
              title="权限模式"
              @click="permOpen = !permOpen"
            >
              <Icon name="shield" :size="14" />
              <span class="hidden sm:inline">{{ PERM_MODES.find((m) => m.value === effPerm)?.label || "默认权限" }}</span>
              <Icon name="chevron-down" :size="12" />
            </button>
            <div v-if="permOpen" class="fade-in absolute bottom-full left-0 z-30 mb-2 w-[264px] rounded-card border border-line bg-canvas p-1.5 shadow-soft">
              <div class="px-2.5 pt-1 pb-1.5 text-[11px] font-medium tracking-wide text-faint">权限模式</div>
              <button
                v-for="m in permModes"
                :key="m.value"
                type="button"
                :disabled="m.disabled"
                :class="
                  cx(
                    'flex w-full items-start gap-2 rounded-[10px] px-2.5 py-1.5 text-left transition-colors',
                    m.disabled ? 'cursor-not-allowed opacity-45' : 'hover:bg-panel',
                    effPerm === m.value && 'bg-panel',
                  )
                "
                @click="!m.disabled && void choosePerm(m.value)"
              >
                <span class="min-w-0 flex-1">
                  <span :class="cx('block text-[13px] font-medium leading-5', m.value === 'bypassPermissions' ? 'text-danger' : 'text-ink')">{{ m.label }}</span>
                  <span class="mt-0.5 block text-[11.5px] leading-relaxed text-muted">{{ m.desc }}</span>
                </span>
                <Icon v-if="effPerm === m.value" name="check" :size="14" class="mt-0.5 shrink-0 text-brand" />
              </button>
            </div>
          </div>

          <div class="flex-1" />

          <!-- 模型与推理等级 -->
          <div ref="modelRef" class="relative">
            <button
              type="button"
              class="flex h-8 max-w-[260px] items-center gap-1.5 rounded-full border border-line px-2.5 text-[12px] text-ink-2 transition hover:bg-panel"
              title="模型与推理等级"
              @click="
                () => {
                  modelOpen = !modelOpen
                  modelSub = 'root'
                }
              "
            >
              <span class="truncate">{{ modelLabel }}</span>
              <span v-if="effEffort" class="shrink-0 rounded bg-panel-strong px-1 text-[10.5px] text-muted">{{ effEffort }}</span>
              <Icon name="chevron-down" :size="12" />
            </button>
            <div v-if="modelOpen" class="fade-in absolute bottom-full right-0 z-30 mb-2 w-[320px] rounded-card border border-line bg-canvas p-1.5 shadow-soft">
              <template v-if="modelSub === 'root'">
                <div class="px-2.5 pt-1 pb-1.5 text-[11px] font-medium tracking-wide text-faint">模型与推理</div>
                <button
                  type="button"
                  class="flex w-full items-center gap-2.5 rounded-[10px] px-2.5 py-2 text-left transition-colors hover:bg-panel"
                  @click="modelSub = 'providers'"
                >
                  <span class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-panel-strong text-ink-2">
                    <Icon name="cpu" :size="14" />
                  </span>
                  <span class="flex min-w-0 flex-1 flex-col">
                    <span class="text-[11px] leading-4 text-muted">模型</span>
                    <span class="truncate text-[13px] font-medium leading-5 text-ink">{{ modelLabel }}</span>
                    <span class="truncate text-[11.5px] leading-4 text-faint">{{ providerName }}</span>
                  </span>
                  <Icon name="chevron-right" :size="14" class="shrink-0 text-faint" />
                </button>
                <button
                  type="button"
                  class="mt-0.5 flex w-full items-center gap-2.5 rounded-[10px] px-2.5 py-2 text-left transition-colors hover:bg-panel"
                  @click="modelSub = 'effort'"
                >
                  <span class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-panel-strong text-ink-2">
                    <Icon name="sparkles" :size="14" />
                  </span>
                  <span class="flex min-w-0 flex-1 flex-col">
                    <span class="text-[11px] leading-4 text-muted">推理等级</span>
                    <span class="truncate text-[13px] font-medium leading-5 text-ink">{{
                      EFFORTS.find((e) => e.value === effEffort)?.label || "默认"
                    }}</span>
                  </span>
                  <Icon name="chevron-right" :size="14" class="shrink-0 text-faint" />
                </button>
                <div class="mt-1 border-t border-line px-2.5 pt-1.5 pb-1">
                  <button
                    type="button"
                    class="text-[12px] font-medium text-brand transition-colors hover:text-brand-hover hover:underline"
                    @click="
                      () => {
                        modelOpen = false
                        app.setUI({ feature: 'models' })
                      }
                    "
                  >
                    管理提供商与模型
                  </button>
                </div>
              </template>
              <template v-else-if="modelSub === 'providers'">
                <div class="flex items-center gap-1.5 border-b border-line px-1.5 pb-1.5 pt-0.5">
                  <button
                    type="button"
                    class="rounded-md p-1 text-muted transition-colors hover:bg-panel hover:text-ink"
                    aria-label="返回"
                    @click="modelSub = 'root'"
                  >
                    <Icon name="arrow-left" :size="14" />
                  </button>
                  <span class="text-[12px] font-semibold text-ink">选择提供商与模型</span>
                </div>
                <div class="dsh-scroll max-h-[320px] overflow-y-auto pt-1">
                  <div v-if="app.providers.length === 0" class="px-2.5 py-3 text-[12.5px] leading-relaxed text-muted">
                    还没有配置提供商，请先在「模型管理」添加。
                  </div>
                  <div v-for="p in app.providers" :key="p.id" class="mb-0.5">
                    <div class="px-2.5 pt-1.5 pb-1 text-[11px] font-medium tracking-wide text-faint">{{ p.name }}</div>
                    <div v-if="p.models.length === 0" class="px-2.5 py-1 text-[12px] text-muted">（未配置模型）</div>
                    <button
                      v-for="m in p.models"
                      :key="m"
                      type="button"
                      :class="
                        cx(
                          'flex w-full items-center justify-between gap-2 rounded-[10px] px-2.5 py-1.5 text-left transition-colors hover:bg-panel',
                          effProvider === p.id && effModel === m && 'bg-panel',
                        )
                      "
                      @click="chooseModel(p.id, m)"
                    >
                      <span class="truncate text-[13px] text-ink">{{ m }}</span>
                      <Icon v-if="effProvider === p.id && effModel === m" name="check" :size="14" class="shrink-0 text-brand" />
                    </button>
                  </div>
                </div>
              </template>
              <template v-else-if="modelSub === 'effort'">
                <div class="flex items-center gap-1.5 border-b border-line px-1.5 pb-1.5 pt-0.5">
                  <button
                    type="button"
                    class="rounded-md p-1 text-muted transition-colors hover:bg-panel hover:text-ink"
                    aria-label="返回"
                    @click="modelSub = 'root'"
                  >
                    <Icon name="arrow-left" :size="14" />
                  </button>
                  <span class="text-[12px] font-semibold text-ink">推理等级</span>
                </div>
                <div class="pt-1">
                  <button
                    v-for="e in EFFORTS"
                    :key="e.value"
                    type="button"
                    :class="
                      cx(
                        'flex w-full items-start gap-2 rounded-[10px] px-2.5 py-1.5 text-left transition-colors',
                        effEffort === e.value ? 'bg-panel' : 'hover:bg-panel',
                      )
                    "
                    @click="chooseEffort(e.value)"
                  >
                    <span class="min-w-0 flex-1">
                      <span :class="cx('block text-[13px] leading-5', effEffort === e.value ? 'font-medium text-ink' : 'text-ink')">
                        {{ e.label }}
                      </span>
                      <span class="mt-0.5 block text-[11.5px] leading-relaxed text-muted">{{ e.desc }}</span>
                    </span>
                    <Icon v-if="effEffort === e.value" name="check" :size="14" class="mt-0.5 shrink-0 text-brand" />
                  </button>
                </div>
                <div class="mt-1 border-t border-line px-2.5 pt-1.5 pb-1 text-[11.5px] leading-relaxed text-faint">
                  改档位需要重开会话进程（同一对话 id，上下文保留）
                </div>
              </template>
            </div>
          </div>

          <button
            v-if="busy"
            type="button"
            class="flex h-8 w-8 items-center justify-center rounded-full border border-line-strong text-ink-2 transition hover:bg-panel-strong hover:text-ink"
            title="停止本轮（Esc）"
            @click="void app.interrupt()"
          >
            <Icon name="stop" :size="13" />
          </button>
          <button
            type="button"
            :disabled="(!text.trim() && attachments.length === 0) || uploading > 0"
            class="flex h-8 w-8 items-center justify-center rounded-full bg-brand text-white transition hover:bg-brand-hover disabled:opacity-35"
            :title="canInterject ? '发送并排队（Ctrl/⌘+Enter 立刻插话）' : '发送（Enter）'"
            @click="submit(false)"
          >
            <Icon :name="canInterject ? 'arrow-down' : 'send'" :size="15" />
          </button>
        </div>
      </div>
      <div class="chat-caption mt-1.5 px-2 text-faint">
        {{ canInterject ? "Enter 排队直到本轮结束 · Ctrl/⌘+Enter 立刻插话" : "Enter 发送 · Shift+Enter 换行" }}
      </div>
    </div>
  </div>
</template>
