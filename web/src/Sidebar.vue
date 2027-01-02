<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue"
import { api } from "./api"
import { app } from "./store"
import type { Conversation } from "./types"
import BrandMark from "./BrandMark.vue"
import Icon from "./Icon.vue"
import AddWorkspaceDialog from "./AddWorkspaceDialog.vue"
import { copyText, cx, fmtClock } from "./utils"

const FEATURES = [
  { key: "models", label: "模型管理", icon: "cpu" },
  { key: "skills", label: "技能中心", icon: "sparkles" },
  { key: "mcp", label: "MCP", icon: "plug" },
  { key: "plugins", label: "插件市场", icon: "grid" },
  { key: "usage", label: "用量", icon: "chart" },
] as const

const menuId = ref<string | null>(null)
const addOpen = ref(false)
const archivedOpen = ref(false)
const collapsedGroups = ref<Record<string, boolean>>({})

const archivedConversations = computed(() => app.conversations.filter((c) => c.archived))

function onWinClick() {
  if (menuId.value) menuId.value = null
}
onMounted(() => window.addEventListener("click", onWinClick))
onBeforeUnmount(() => window.removeEventListener("click", onWinClick))

function startNewIn(cwd: string) {
  app.setNewCwd(cwd)
  app.newChat()
}

async function rename(c: Conversation) {
  const t = await app.prompt({
    title: "重命名对话",
    value: c.title || "",
    placeholder: "输入对话名称",
    confirmLabel: "重命名",
  })
  if (t !== null && t.trim()) void app.patchConversation(c.id, { title: t.trim() })
}
function archive(c: Conversation) {
  void app.patchConversation(c.id, { archived: !c.archived })
}
function pin(c: Conversation) {
  void app.patchConversation(c.id, { pinned: !c.pinned })
}
async function remove(c: Conversation) {
  const ok = await app.confirm({
    title: "删除对话",
    message: `删除「${c.title || "新对话"}」？`,
    note: "对话记录会被永久删除，运行中的进程会结束。",
    tone: "danger",
    confirmLabel: "删除",
  })
  if (ok) void app.deleteConversation(c.id)
}

function cycleTheme() {
  const next = app.ui.theme === "light" ? "dark" : app.ui.theme === "dark" ? "system" : "light"
  app.setTheme(next)
}

async function removeWorkspace(wsPath: string, wsName: string) {
  const ok = await app.confirm({
    title: "移除工作区",
    message: `从列表移除工作区「${wsName}」？`,
    note: "只会从列表中移除，不会删除磁盘文件。",
    tone: "danger",
    confirmLabel: "移除",
  })
  if (!ok) return
  try {
    await api(`/api/workspaces?path=${encodeURIComponent(wsPath)}`, { method: "DELETE" })
    await app.loadWorkspaces()
  } catch (e: any) {
    app.toast(e.message)
  }
}

function sessionsOf(wsPath: string) {
  return app.conversations.filter((c) => c.cwd === wsPath && !c.archived)
}

function copyId(id: string) {
  menuId.value = null
  void copyText(id).then((ok) => app.toast(ok ? "已复制会话 ID" : "复制失败", ok ? "ok" : "err"))
}

async function confirmLogout() {
  const ok = await app.confirm({
    title: "退出登录",
    message: "退出登录后需要重新输入管理员账号密码。确定退出吗？",
    icon: "logout",
    confirmLabel: "退出登录",
  })
  if (ok) void app.logout()
}
</script>

<template>
  <!-- 折叠态：窄栏 -->
  <aside v-if="app.ui.sidebarCollapsed" class="hidden h-full w-16 shrink-0 flex-col items-center border-r border-line bg-panel px-2 py-3 sm:flex">
    <button type="button" class="rounded-lg p-1.5" title="展开侧栏" @click="app.setUI({ sidebarCollapsed: false })">
      <BrandMark :size="26" class="text-brand" />
    </button>
    <button
      type="button"
      class="mt-4 flex h-9 w-9 items-center justify-center rounded-full border border-line-strong bg-canvas text-ink hover:bg-panel-strong"
      title="新对话"
      @click="app.newChat()"
    >
      <Icon name="plus" :size="17" />
    </button>
    <div class="mt-3 flex flex-col items-center gap-1">
      <button
        v-for="f in FEATURES"
        :key="f.key"
        type="button"
        :class="
          cx(
            'flex h-9 w-9 items-center justify-center rounded-lg hover:bg-panel-strong',
            app.ui.feature === f.key ? 'bg-panel-strong text-ink' : 'text-muted hover:text-ink',
          )
        "
        :title="f.label"
        @click="app.setUI({ feature: f.key, sidebarCollapsed: false })"
      >
        <Icon :name="f.icon" :size="17" />
      </button>
    </div>
    <div class="flex-1" />
    <button
      type="button"
      class="mb-1 flex h-9 w-9 items-center justify-center rounded-lg text-muted hover:bg-black/5 hover:text-ink"
      :title="`主题：${app.ui.theme}`"
      @click="cycleTheme"
    >
      <Icon :name="app.ui.theme === 'light' ? 'sun' : app.ui.theme === 'dark' ? 'moon' : 'monitor'" :size="16" />
    </button>
    <button
      type="button"
      class="flex h-9 w-9 items-center justify-center rounded-lg text-muted hover:bg-black/5 hover:text-ink"
      title="设置"
      @click="app.setUI({ settingsOpen: true })"
    >
      <Icon name="settings" :size="18" />
    </button>
  </aside>

  <template v-else>
    <div v-if="app.ui.sidebarOpen" class="modal-overlay fixed inset-0 z-30 bg-black/40 backdrop-blur-[2px] sm:hidden" @click="app.setUI({ sidebarOpen: false })" />
    <aside
      :class="
        cx(
          'fixed inset-y-0 left-0 z-40 flex h-full w-[280px] shrink-0 flex-col border-r border-line bg-panel transition-transform sm:static sm:z-auto sm:translate-x-0',
          app.ui.sidebarOpen ? 'translate-x-0' : '-translate-x-full sm:translate-x-0',
        )
      "
    >
      <!-- 品牌区 -->
      <div class="flex h-14 shrink-0 items-center gap-2 px-3">
        <div class="flex min-w-0 items-center gap-2">
          <BrandMark :size="25" class="shrink-0 text-brand" />
          <span class="truncate text-[15px] font-semibold tracking-tight text-ink">CCW</span>
        </div>
        <div class="ml-auto flex items-center gap-0.5">
          <button type="button" class="hidden rounded-md p-1.5 text-muted hover:bg-black/5 hover:text-ink sm:block" title="收起侧栏" @click="app.setUI({ sidebarCollapsed: true })">
            <Icon name="menu" :size="17" />
          </button>
          <button type="button" class="rounded-md p-1.5 text-muted hover:bg-black/5 hover:text-ink sm:hidden" title="关闭" @click="app.setUI({ sidebarOpen: false })">
            <Icon name="x" :size="17" />
          </button>
        </div>
      </div>

      <div class="px-3">
        <button
          type="button"
          class="flex w-full items-center justify-center gap-2 rounded-[10px] border border-line-strong bg-canvas py-2 text-[13px] font-medium text-ink transition hover:bg-panel-strong"
          @click="app.newChat()"
        >
          <Icon name="plus" :size="15" />
          新对话
        </button>
      </div>

      <div class="dsh-scroll min-h-0 flex-1 overflow-y-auto">
        <!-- 功能区 -->
        <div class="mt-3 px-3">
          <button
            v-for="f in FEATURES"
            :key="f.key"
            type="button"
            :class="cx('side-row', app.ui.feature === f.key ? 'bg-panel-strong font-medium text-ink' : 'text-ink-2 hover:text-ink')"
            @click="app.setUI({ feature: f.key, sidebarOpen: false })"
          >
            <Icon :name="f.icon" :size="15" :class="app.ui.feature === f.key ? 'text-brand' : 'text-muted'" />
            <span class="truncate text-[12.5px]">{{ f.label }}</span>
          </button>
        </div>

        <!-- 工作区 -->
        <div class="mt-4 px-3 pb-4">
          <div class="mb-1.5 flex items-center justify-between px-2">
            <span class="chat-caption font-medium tracking-wide text-faint">工作区</span>
            <button type="button" class="rounded-md p-1 text-muted hover:bg-black/5 hover:text-ink" title="添加工作区" @click="addOpen = true">
              <Icon name="plus" :size="14" />
            </button>
          </div>
          <div v-if="app.workspaces.length === 0" class="chat-caption px-2 py-2 text-muted">还没有工作区，点击 + 添加一个目录。</div>
          <div v-for="ws in app.workspaces" :key="ws.path" class="mb-1.5">
            <div class="group flex items-center gap-1">
              <button
                type="button"
                class="flex min-w-0 flex-1 items-center gap-1.5 rounded-lg px-2 py-1.5 text-left text-ink-2 transition hover:bg-black/5 hover:text-ink"
                :title="ws.path"
                @click="collapsedGroups = { ...collapsedGroups, [ws.path]: !collapsedGroups[ws.path] }"
              >
                <Icon :name="collapsedGroups[ws.path] ? 'folder' : 'folder-open'" :size="15" class="shrink-0 text-muted" />
                <span class="truncate text-[13px] font-medium">{{ ws.name }}</span>
                <span class="ml-auto shrink-0 text-[11px] tabular-nums text-faint">{{ sessionsOf(ws.path).length }}</span>
              </button>
              <button
                type="button"
                class="shrink-0 rounded-md p-1.5 text-muted opacity-0 transition hover:bg-black/5 hover:text-ink group-hover:opacity-100"
                title="在该工作区新建对话"
                @click="startNewIn(ws.path)"
              >
                <Icon name="plus" :size="14" />
              </button>
              <button
                type="button"
                class="shrink-0 rounded-md p-1.5 text-muted opacity-0 transition hover:bg-black/5 hover:text-danger group-hover:opacity-100"
                title="移除工作区"
                @click="removeWorkspace(ws.path, ws.name)"
              >
                <Icon name="x" :size="14" />
              </button>
            </div>
            <div v-if="!collapsedGroups[ws.path]" class="mt-0.5 space-y-0.5 pl-2">
              <div v-if="sessionsOf(ws.path).length === 0" class="chat-caption px-3 py-1 text-faint">暂无对话</div>
              <div
                v-for="c in sessionsOf(ws.path)"
                :key="c.id"
                :class="
                  cx(
                    'group relative flex items-center rounded-lg',
                    app.activeId === c.id && app.ui.feature === null ? 'bg-panel-strong' : 'hover:bg-black/[0.03]',
                  )
                "
              >
                <button
                  type="button"
                  class="flex min-w-0 flex-1 items-center gap-2 rounded-lg px-2 py-1.5 text-left"
                  :title="c.title || '新对话'"
                  @click="void app.openConversation(c.id)"
                >
                  <span
                    :class="
                      cx(
                        'inline-block h-1.5 w-1.5 shrink-0 rounded-full',
                        app.states[c.id] === 'busy' || app.states[c.id] === 'starting'
                          ? 'animate-pulse bg-brand'
                          : app.states[c.id] === 'idle'
                            ? 'bg-ok'
                            : 'bg-faint/50',
                      )
                    "
                    :title="
                      app.states[c.id] === 'busy' || app.states[c.id] === 'starting' ? '运行中' : app.states[c.id] === 'idle' ? '就绪' : '未运行'
                    "
                  />
                  <span :class="cx('min-w-0 flex-1 truncate text-[13px]', app.activeId === c.id && app.ui.feature === null ? 'text-ink' : 'text-ink-2')">
                    {{ c.title || "新对话" }}
                  </span>
                  <Icon v-if="c.pinned" name="pin" :size="11" class="shrink-0 text-faint" />
                  <span class="shrink-0 text-[11px] tabular-nums text-faint group-hover:hidden">{{ fmtClock(c.lastMessageAt) }}</span>
                </button>
                <button
                  type="button"
                  class="mr-1 hidden shrink-0 rounded-md p-1 text-muted hover:bg-black/5 hover:text-ink group-hover:block"
                  title="更多"
                  @click.stop="menuId = menuId === c.id ? null : c.id"
                >
                  <Icon name="more" :size="14" />
                </button>
                <div v-if="menuId === c.id" class="fade-in absolute top-full right-1 z-50 mt-1 w-[176px] rounded-card border border-line bg-canvas p-1.5 shadow-soft" @click.stop>
                  <button
                    type="button"
                    class="flex w-full items-center gap-2 rounded-[10px] px-2.5 py-1.5 text-left text-[12.5px] text-ink-2 transition-colors hover:bg-panel hover:text-ink"
                    @click="
                      () => {
                        menuId = null
                        void rename(c)
                      }
                    "
                  >
                    <Icon name="edit" :size="13" class="shrink-0" />重命名
                  </button>
                  <button
                    type="button"
                    class="flex w-full items-center gap-2 rounded-[10px] px-2.5 py-1.5 text-left text-[12.5px] text-ink-2 transition-colors hover:bg-panel hover:text-ink"
                    @click="
                      () => {
                        menuId = null
                        pin(c)
                      }
                    "
                  >
                    <Icon name="pin" :size="13" class="shrink-0" />{{ c.pinned ? "取消置顶" : "置顶" }}
                  </button>
                  <button
                    type="button"
                    class="flex w-full items-center gap-2 rounded-[10px] px-2.5 py-1.5 text-left text-[12.5px] text-ink-2 transition-colors hover:bg-panel hover:text-ink"
                    @click="
                      () => {
                        menuId = null
                        archive(c)
                      }
                    "
                  >
                    <Icon name="archive" :size="13" class="shrink-0" />{{ c.archived ? "取消归档" : "归档" }}
                  </button>
                  <button
                    type="button"
                    class="flex w-full items-center gap-2 rounded-[10px] px-2.5 py-1.5 text-left text-[12.5px] text-ink-2 transition-colors hover:bg-panel hover:text-ink"
                    @click="copyId(c.id)"
                  >
                    <Icon name="chat" :size="13" class="shrink-0" />复制会话 ID
                  </button>
                  <div class="my-1 border-t border-line" />
                  <button
                    type="button"
                    class="flex w-full items-center gap-2 rounded-[10px] px-2.5 py-1.5 text-left text-[12.5px] text-danger transition-colors hover:bg-danger/10"
                    @click="
                      () => {
                        menuId = null
                        void remove(c)
                      }
                    "
                  >
                    <Icon name="trash" :size="13" class="shrink-0" />删除
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- 已归档 -->
          <div class="mt-2 border-t border-line pb-2 pt-2">
            <button
              type="button"
              class="flex w-full items-center gap-1.5 rounded-lg px-2 py-1.5 text-left transition hover:bg-black/5"
              title="展开 / 收起已归档对话"
              @click="archivedOpen = !archivedOpen"
            >
              <Icon :name="archivedOpen ? 'chevron-down' : 'chevron-right'" :size="13" class="shrink-0 text-muted" />
              <span class="chat-caption font-medium tracking-wide text-faint">已归档</span>
              <span class="ml-auto text-[11px] tabular-nums text-faint">{{ archivedConversations.length }}</span>
            </button>
            <div v-if="archivedOpen" class="mt-1 space-y-0.5">
              <div v-if="archivedConversations.length === 0" class="chat-caption px-3 py-1 text-faint">暂无已归档对话</div>
              <div
                v-for="c in archivedConversations"
                :key="c.id"
                :class="
                  cx(
                    'group relative flex items-center rounded-lg',
                    app.activeId === c.id && app.ui.feature === null ? 'bg-panel-strong' : 'hover:bg-black/[0.03]',
                  )
                "
              >
                <button
                  type="button"
                  class="flex min-w-0 flex-1 items-center gap-2 rounded-lg px-2 py-1.5 text-left"
                  :title="c.title || '新对话'"
                  @click="void app.openConversation(c.id)"
                >
                  <span :class="cx('min-w-0 flex-1 truncate text-[13px]', app.activeId === c.id && app.ui.feature === null ? 'text-ink' : 'text-ink-2')">
                    {{ c.title || "新对话" }}
                  </span>
                </button>
                <button
                  type="button"
                  class="mr-1 shrink-0 rounded-md px-1.5 py-1 text-[11px] text-muted transition hover:bg-black/5 hover:text-ink"
                  title="取消归档"
                  @click.stop="archive(c)"
                >
                  取消归档
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 底部：设置 / 主题 / 退出 -->
      <div class="flex shrink-0 items-center gap-1 border-t border-line px-3 py-2">
        <button
          type="button"
          class="flex min-w-0 flex-1 items-center gap-2 rounded-lg px-2 py-1.5 text-muted transition hover:bg-black/5 hover:text-ink"
          title="设置"
          @click="app.setUI({ settingsOpen: true })"
        >
          <Icon name="settings" :size="17" />
          <span class="truncate text-[12.5px]">设置</span>
        </button>
        <button
          type="button"
          class="rounded-lg p-1.5 text-muted transition hover:bg-black/5 hover:text-ink"
          :title="`主题：${app.ui.theme === 'light' ? '浅色' : app.ui.theme === 'dark' ? '深色' : '跟随系统'}`"
          @click="cycleTheme"
        >
          <Icon :name="app.ui.theme === 'light' ? 'sun' : app.ui.theme === 'dark' ? 'moon' : 'monitor'" :size="16" />
        </button>
        <button
          type="button"
          class="rounded-lg p-1.5 text-muted transition hover:bg-black/5 hover:text-ink"
          title="退出登录"
          @click="confirmLogout"
        >
          <Icon name="logout" :size="16" />
        </button>
      </div>

      <AddWorkspaceDialog v-if="addOpen" @close="addOpen = false" />
    </aside>
  </template>
</template>
