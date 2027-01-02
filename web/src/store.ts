import { reactive } from "vue"
import { api } from "./api"
import type {
  AttachmentMeta,
  Conversation,
  Entry,
  Me,
  Permission,
  Provider,
  QueuedMessage,
  SessionState,
  StreamState,
  Workspace,
} from "./types"
import { newId } from "./utils"

type Feature = "models" | "skills" | "mcp" | "plugins" | "usage" | null
type Theme = "light" | "dark" | "system"

export interface Toast {
  id: number
  text: string
  kind: "ok" | "err"
}

interface DialogTextOptions {
  title: string
  message?: string
  note?: string
  confirmLabel?: string
  cancelLabel?: string
  icon?: string
}

export interface ConfirmOptions extends DialogTextOptions {
  detail?: string
  tone?: "default" | "danger"
}

export interface PromptOptions extends DialogTextOptions {
  value?: string
  placeholder?: string
}

export interface DialogRequest extends DialogTextOptions {
  id: number
  kind: "confirm" | "prompt"
  detail?: string
  tone?: "default" | "danger"
  value?: string
  placeholder?: string
}

type DialogResult = boolean | string | null

export interface AppState {
  me: Me | null
  booted: boolean
  conversations: Conversation[]
  states: Record<string, SessionState>
  activeId: string | null
  entries: Record<string, Entry[]>
  loaded: Record<string, boolean>
  pending: Record<string, Permission[]>
  streaming: Record<string, StreamState>
  queue: Record<string, QueuedMessage[]>
  workspaces: Workspace[]
  settings: Record<string, string>
  providers: Provider[]
  toasts: Toast[]
  dialog: DialogRequest | null
  newCwd: string
  ui: {
    rightOpen: boolean
    rightTab: "files" | "git" | "timeline"
    feature: Feature
    settingsOpen: boolean
    sidebarOpen: boolean
    sidebarCollapsed: boolean
    theme: Theme
  }

  toast: (text: string, kind?: "ok" | "err") => void
  dismissToast: (id: number) => void
  confirm: (opts: ConfirmOptions) => Promise<boolean>
  prompt: (opts: PromptOptions) => Promise<string | null>
  resolveDialog: (result: DialogResult) => void
  dismissDialog: () => void
  setUI: (patch: Partial<AppState["ui"]>) => void
  setTheme: (theme: Theme) => void
  applyTheme: (theme?: Theme) => void

  boot: () => Promise<void>
  login: (username: string, password: string) => Promise<void>
  setup: (username: string, password: string) => Promise<void>
  logout: () => Promise<void>
  handleUnauthorized: () => void

  loadConversations: () => Promise<void>
  loadWorkspaces: () => Promise<void>
  loadSettings: () => Promise<void>
  loadProviders: () => Promise<void>

  openConversation: (id: string) => Promise<void>
  newChat: () => void
  setNewCwd: (cwd: string) => void
  sendMessage: (text: string, attachments?: AttachmentMeta[]) => Promise<void>
  interject: (text: string, attachments?: AttachmentMeta[]) => Promise<void>
  enqueue: (convId: string, text: string, attachments: AttachmentMeta[]) => void
  removeQueued: (convId: string, id: string) => void
  updateQueued: (convId: string, id: string, text: string) => void
  flushQueue: (convId: string) => Promise<void>
  interrupt: () => Promise<void>
  replyPermission: (requestId: string, behavior: "allow" | "deny", message?: string, updatedPermissions?: any) => Promise<void>
  setPermissionMode: (mode: string) => Promise<void>
  patchConversation: (id: string, patch: Record<string, any>) => Promise<void>
  deleteConversation: (id: string) => Promise<void>
  setModelSelection: (patch: { providerId?: string; model?: string; effort?: string; contextWindow?: number; maxOutput?: number }) => Promise<void>
  handleWS: (ev: any) => void
}

const LS_ACTIVE = "ccw-active-session"
const LS_THEME = "ccw-theme-pref"
const LS_NEW_CWD = "ccw-new-cwd"
const LS_QUEUE = "ccw-queue"

function loadQueue(): Record<string, QueuedMessage[]> {
  try {
    return JSON.parse(localStorage.getItem(LS_QUEUE) || "{}")
  } catch {
    return {}
  }
}

let toastSeq = 1

// 全局确认 / 输入对话框：同一时刻只保留一个，旧请求按取消处理。
let dialogSeq = 0
let dialogResolve: ((result: DialogResult) => void) | null = null
let dialogKind: DialogRequest["kind"] | null = null

function cancelResult(kind: DialogRequest["kind"] | null): DialogResult {
  return kind === "prompt" ? null : false
}

function openDialog<T extends DialogResult>(req: Omit<DialogRequest, "id">): Promise<T> {
  if (dialogResolve) {
    const previous = dialogResolve
    dialogResolve = null
    previous(cancelResult(dialogKind))
  }
  dialogKind = req.kind
  app.dialog = { ...req, id: ++dialogSeq }
  return new Promise((resolve) => {
    dialogResolve = resolve as (result: DialogResult) => void
  })
}

// 拉取对话、工作区等初始数据，并恢复上次打开的对话。
async function loadWorkspaceData() {
  await Promise.all([app.loadConversations(), app.loadWorkspaces(), app.loadSettings(), app.loadProviders()])
  if (!app.newCwd && app.workspaces.length) app.newCwd = app.workspaces[0].path
  const last = localStorage.getItem(LS_ACTIVE)
  if (last && app.conversations.some((c) => c.id === last)) {
    void app.openConversation(last)
  }
}

// 登录 / 初始化成功后拉取初始数据并恢复上次打开的对话。
async function enterAfterAuth() {
  app.me = await api<Me>("/api/auth/me")
  await loadWorkspaceData()
}

// 清理本地登录态与对话缓存。
function clearSession() {
  localStorage.removeItem(LS_ACTIVE)
  app.me = { authenticated: false }
  app.conversations = []
  app.activeId = null
  app.entries = {}
  app.loaded = {}
  app.states = {}
  app.pending = {}
  app.streaming = {}
}

export const app: AppState = reactive({
  me: null,
  booted: false,
  conversations: [],
  states: {},
  activeId: null,
  entries: {},
  loaded: {},
  pending: {},
  streaming: {},
  queue: loadQueue(),
  workspaces: [],
  settings: {},
  providers: [],
  toasts: [],
  dialog: null,
  newCwd: localStorage.getItem(LS_NEW_CWD) || "",
  ui: {
    rightOpen: localStorage.getItem("ccw-right-open") === "1",
    rightTab: "files",
    feature: null,
    settingsOpen: false,
    sidebarOpen: false,
    sidebarCollapsed: localStorage.getItem("ccw-sidebar-collapsed") === "1",
    theme: (localStorage.getItem(LS_THEME) as Theme) || "system",
  },

  toast(text, kind = "err") {
    const id = toastSeq++
    app.toasts = [...app.toasts, { id, text, kind }]
    setTimeout(() => app.dismissToast(id), kind === "err" ? 5000 : 2600)
  },
  dismissToast(id) {
    app.toasts = app.toasts.filter((t) => t.id !== id)
  },
  confirm(opts) {
    return openDialog<boolean>({ tone: "default", ...opts, kind: "confirm" })
  },
  prompt(opts) {
    return openDialog<string | null>({ tone: "default", ...opts, kind: "prompt" })
  },
  resolveDialog(result) {
    const resolve = dialogResolve
    dialogResolve = null
    dialogKind = null
    app.dialog = null
    resolve?.(result)
  },
  dismissDialog() {
    app.resolveDialog(cancelResult(dialogKind))
  },
  setUI(patch) {
    if (patch.rightOpen !== undefined) localStorage.setItem("ccw-right-open", patch.rightOpen ? "1" : "0")
    if (patch.sidebarCollapsed !== undefined) localStorage.setItem("ccw-sidebar-collapsed", patch.sidebarCollapsed ? "1" : "0")
    app.ui = { ...app.ui, ...patch }
  },
  setTheme(theme) {
    localStorage.setItem(LS_THEME, theme)
    app.ui = { ...app.ui, theme }
    app.applyTheme(theme)
  },
  applyTheme(theme) {
    const pref = theme || app.ui.theme || "system"
    const dark = pref === "dark" || (pref === "system" && window.matchMedia("(prefers-color-scheme: dark)").matches)
    const root = document.documentElement
    root.dataset.theme = dark ? "dark" : "light"
    root.dataset.themePreference = pref
    root.style.setProperty("--chat-font-size", (localStorage.getItem("ccw-font-size") || "15") + "px")
  },

  async boot() {
    try {
      const me = await api<Me>("/api/auth/me")
      app.me = me
      if (me.authenticated) {
        await loadWorkspaceData()
      }
    } catch {
      app.me = { authenticated: false }
    } finally {
      app.booted = true
      app.applyTheme()
    }
  },

  async login(username, password) {
    await api("/api/auth/login", { method: "POST", body: { username, password } })
    await enterAfterAuth()
  },

  async setup(username, password) {
    // 首次使用：创建管理员账号，成功后服务端直接下发会话 Cookie
    await api("/api/auth/setup", { method: "POST", body: { username, password } })
    await enterAfterAuth()
  },

  async logout() {
    app.dismissDialog()
    await api("/api/auth/logout", { method: "POST" }).catch(() => {})
    clearSession()
    app.ui = { ...app.ui, feature: null, settingsOpen: false }
  },

  handleUnauthorized() {
    app.dismissDialog()
    clearSession()
  },

  async loadConversations() {
    try {
      const data = await api<{ conversations: Conversation[]; states: Record<string, SessionState> }>("/api/conversations?archived=1")
      const merged = data.conversations.map((c) => {
        const prev = app.conversations.find((p) => p.id === c.id)
        return prev && prev.model && !c.model ? { ...c, model: prev.model } : c
      })
      app.conversations = merged
      app.states = { ...app.states, ...data.states }
    } catch (e: any) {
      if (e?.status !== 401) console.warn(e)
    }
  },

  async loadWorkspaces() {
    try {
      const data = await api<{ workspaces: Workspace[] }>("/api/workspaces")
      app.workspaces = data.workspaces || []
    } catch {}
  },

  async loadSettings() {
    try {
      const data = await api<{ settings: Record<string, string> }>("/api/settings")
      app.settings = data.settings || {}
    } catch {}
  },

  async loadProviders() {
    try {
      const data = await api<{ providers: Provider[] }>("/api/providers")
      app.providers = data.providers || []
    } catch {}
  },

  async openConversation(id) {
    localStorage.setItem(LS_ACTIVE, id)
    app.activeId = id
    app.ui = { ...app.ui, feature: null, sidebarOpen: false }
    if (!app.streaming[id]) {
      app.streaming = { ...app.streaming, [id]: { text: "", thinking: "", active: false } }
    }
    try {
      const data = await api<{ conversation: Conversation; messages: Entry[]; state: SessionState; pending: Permission[] }>(`/api/conversations/${id}`)
      app.conversations = app.conversations.some((c) => c.id === data.conversation.id)
        ? app.conversations.map((c) => (c.id === data.conversation.id ? data.conversation : c))
        : [data.conversation, ...app.conversations]
      app.entries = { ...app.entries, [id]: data.messages || [] }
      app.loaded = { ...app.loaded, [id]: true }
      app.states = { ...app.states, [id]: data.state }
      app.pending = { ...app.pending, [id]: data.pending || [] }
    } catch (e: any) {
      if (e?.status === 404) {
        localStorage.removeItem(LS_ACTIVE)
        app.activeId = null
      } else if (e?.status !== 401) {
        app.toast(e.message)
      }
    }
  },

  newChat() {
    localStorage.removeItem(LS_ACTIVE)
    app.activeId = null
    app.ui = { ...app.ui, feature: null, sidebarOpen: false }
  },

  setNewCwd(cwd) {
    localStorage.setItem(LS_NEW_CWD, cwd)
    app.newCwd = cwd
  },

  async sendMessage(text, attachments = []) {
    if (!text.trim() && attachments.length === 0) return
    let convId = app.activeId
    try {
      if (!convId) {
        const cwd = app.newCwd || app.workspaces[0]?.path
        if (!cwd) {
          app.toast("请先添加工作区")
          return
        }
        const created = await api<{ conversation: Conversation }>("/api/conversations", { method: "POST", body: { cwd } })
        convId = created.conversation.id
        app.conversations = [created.conversation, ...app.conversations]
        app.activeId = convId
        app.entries = { ...app.entries, [convId]: [] }
        app.loaded = { ...app.loaded, [convId]: true }
        localStorage.setItem(LS_ACTIVE, convId)
      }
      const cur = app.states[convId] || "offline"
      if (cur === "busy" || cur === "starting") {
        app.enqueue(convId, text, attachments)
        return
      }
      await api(`/api/conversations/${convId}/messages`, { method: "POST", body: { text, attachments: attachments.map((a) => a.id) } })
    } catch (e: any) {
      if (e?.status !== 401) app.toast(e.message || "发送失败")
    }
  },

  async interject(text, attachments = []) {
    const convId = app.activeId
    if (!convId) return app.sendMessage(text, attachments)
    if (!text.trim() && attachments.length === 0) return
    try {
      // 立刻插话：带 priority=now 写进 claude 输入流，并入当前回合
      await api(`/api/conversations/${convId}/messages`, { method: "POST", body: { text, attachments: attachments.map((a) => a.id), priority: "now" } })
    } catch (e: any) {
      if (e?.status !== 401) app.toast(e.message || "插话失败")
    }
  },

  enqueue(convId, text, attachments) {
    const q = app.queue[convId] || []
    if (q.length >= 8) {
      app.toast("待发送队列已满（最多 8 条）")
      return
    }
    const next = { ...app.queue, [convId]: [...q, { id: newId(), text, attachments }] }
    localStorage.setItem(LS_QUEUE, JSON.stringify(next))
    app.queue = next
  },

  removeQueued(convId, id) {
    const next = { ...app.queue, [convId]: (app.queue[convId] || []).filter((q) => q.id !== id) }
    localStorage.setItem(LS_QUEUE, JSON.stringify(next))
    app.queue = next
  },

  updateQueued(convId, id, text) {
    const next = { ...app.queue, [convId]: (app.queue[convId] || []).map((q) => (q.id === id ? { ...q, text } : q)) }
    localStorage.setItem(LS_QUEUE, JSON.stringify(next))
    app.queue = next
  },

  async flushQueue(convId) {
    if (app.states[convId] === "busy" || app.states[convId] === "starting") return
    const first = (app.queue[convId] || [])[0]
    if (!first) return
    app.removeQueued(convId, first.id)
    try {
      await api(`/api/conversations/${convId}/messages`, { method: "POST", body: { text: first.text, attachments: first.attachments.map((a) => a.id) } })
    } catch (e: any) {
      if (e?.status !== 401) app.toast(e.message || "队列发送失败")
    }
  },

  async interrupt() {
    const convId = app.activeId
    if (!convId) return
    try {
      await api(`/api/conversations/${convId}/interrupt`, { method: "POST" })
    } catch (e: any) {
      if (e?.status !== 401) app.toast(e.message)
    }
  },

  async replyPermission(requestId, behavior, message, updatedPermissions) {
    const convId = app.activeId
    if (!convId) return
    try {
      const body: any = { requestId, behavior }
      if (message) body.message = message
      if (updatedPermissions) body.updatedPermissions = updatedPermissions
      await api(`/api/conversations/${convId}/permission`, { method: "POST", body })
    } catch (e: any) {
      if (e?.status !== 401) app.toast(e.message)
    }
  },

  async setPermissionMode(mode) {
    const convId = app.activeId
    if (!convId) return
    try {
      await api(`/api/conversations/${convId}/permission-mode`, { method: "POST", body: { mode } })
    } catch (e: any) {
      if (e?.status !== 401) app.toast(e.message)
    }
  },

  async patchConversation(id, patch) {
    try {
      const data = await api<{ conversation: Conversation }>(`/api/conversations/${id}`, { method: "PATCH", body: patch })
      app.conversations = app.conversations.map((c) => (c.id === id ? data.conversation : c))
    } catch (e: any) {
      if (e?.status !== 401) app.toast(e.message)
    }
  },

  async deleteConversation(id) {
    try {
      await api(`/api/conversations/${id}`, { method: "DELETE" })
      if (app.activeId === id) {
        localStorage.removeItem(LS_ACTIVE)
      }
      app.activeId = app.activeId === id ? null : app.activeId
      app.conversations = app.conversations.filter((c) => c.id !== id)
    } catch (e: any) {
      if (e?.status !== 401) app.toast(e.message)
    }
  },

  async setModelSelection(patch) {
    const convId = app.activeId
    try {
      if (!convId) {
        // 新对话：写到全局默认（用于下一张新对话页）
        const body: Record<string, string> = {}
        if (patch.providerId !== undefined) body.defaultProviderId = patch.providerId
        if (patch.model !== undefined) body.defaultModel = patch.model
        if (patch.effort !== undefined) body.defaultEffort = patch.effort
        await api("/api/settings", { method: "PUT", body })
        app.settings = { ...app.settings, ...body }
        return
      }
      const data = await api<{ conversation: Conversation }>(`/api/conversations/${convId}/model`, { method: "POST", body: patch })
      app.conversations = app.conversations.map((c) => (c.id === convId ? data.conversation : c))
    } catch (e: any) {
      if (e?.status !== 401) app.toast(e.message)
    }
  },

  handleWS(ev) {
    if (!ev || !ev.type) return
    switch (ev.type) {
      case "entry": {
        const convId: string = ev.conversationId
        const entry: Entry = ev.entry
        if (!app.loaded[convId]) {
          // 未打开的对话只更新列表时间
          app.conversations = app.conversations.map((c) => (c.id === convId ? { ...c, lastMessageAt: entry.ts, updatedAt: entry.ts } : c))
          return
        }
        const list = app.entries[convId] || []
        if (list.some((e) => e.seq === entry.seq)) return
        const sorted = [...list, entry].sort((a, b) => a.seq - b.seq)
        app.entries = { ...app.entries, [convId]: sorted }
        if (entry.kind === "result" || (entry.role === "assistant" && entry.kind === "message")) {
          const cur = app.streaming[convId] || { text: "", thinking: "", active: false }
          app.streaming = { ...app.streaming, [convId]: { ...cur, text: "", thinking: "", active: false } }
        }
        app.conversations = app.conversations.map((c) => (c.id === convId ? { ...c, lastMessageAt: entry.ts, updatedAt: entry.ts } : c))
        return
      }
      case "stream": {
        const convId: string = ev.conversationId
        const inner = ev.event || {}
        const cur = app.streaming[convId] || { text: "", thinking: "", active: false }
        if (inner.type === "message_start") {
          app.streaming = { ...app.streaming, [convId]: { text: "", thinking: "", active: true, messageId: inner.message?.id } }
        } else if (inner.type === "content_block_delta") {
          const d = inner.delta || {}
          if (d.type === "text_delta" || d.type === "thinking_delta") {
            const next: StreamState = {
              ...cur,
              active: true,
              text: d.type === "text_delta" ? cur.text + (d.text || "") : cur.text,
              thinking: d.type === "thinking_delta" ? cur.thinking + (d.thinking || "") : cur.thinking,
            }
            app.streaming = { ...app.streaming, [convId]: next }
          }
        } else if (inner.type === "message_stop") {
          app.streaming = { ...app.streaming, [convId]: { ...cur, active: false } }
        }
        return
      }
      case "session": {
        const convId: string = ev.conversationId
        app.states = { ...app.states, [convId]: ev.state }
        if (ev.state === "idle") {
          setTimeout(() => void app.flushQueue(convId), 60)
        } else if (ev.state === "exited" && ev.error) {
          app.toast("claude 进程退出：" + ev.error)
        } else if (ev.state === "error") {
          app.toast("claude 进程异常：" + (ev.error || "握手失败"))
        }
        return
      }
      case "permission_request": {
        const convId: string = ev.conversationId
        const perm: Permission = ev.permission
        const list = app.pending[convId] || []
        if (list.some((p) => p.requestId === perm.requestId)) return
        app.pending = { ...app.pending, [convId]: [...list, perm] }
        return
      }
      case "permission_resolved": {
        const convId: string = ev.conversationId
        app.pending = { ...app.pending, [convId]: (app.pending[convId] || []).filter((p) => p.requestId !== ev.requestId) }
        return
      }
      case "status": {
        const convId: string = ev.conversationId
        app.conversations = app.conversations.map((c) =>
          c.id === convId ? { ...c, ...(ev.permissionMode ? { permissionMode: ev.permissionMode } : {}) } : c,
        )
        return
      }
      case "conversation_updated": {
        if (ev.conversation) {
          app.conversations = app.conversations.map((c) => (c.id === ev.conversation.id ? ev.conversation : c))
        }
        return
      }
      case "conversations_changed": {
        void app.loadConversations()
        return
      }
      case "settings_changed": {
        void app.loadSettings()
        return
      }
      case "process_error": {
        app.toast(ev.message || "进程错误")
        return
      }
    }
  },
})
