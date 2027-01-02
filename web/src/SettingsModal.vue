<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { api } from "./api"
import { app } from "./store"
import AppModal from "./AppModal.vue"
import Icon from "./Icon.vue"
import SelectMenu from "./SelectMenu.vue"
import { BTN_GHOST, BTN_PRIMARY, INPUT, type SelectOption } from "./ui"
import { cx } from "./utils"

const EFFORTS: SelectOption[] = [
  { value: "", label: "跟随 claude 默认" },
  { value: "low", label: "low" },
  { value: "medium", label: "medium" },
  { value: "high", label: "high" },
  { value: "xhigh", label: "xhigh" },
  { value: "max", label: "max" },
]

const MODES = [
  { value: "", label: "跟随 claude 默认（default）" },
  { value: "default", label: "default — 每次工具调用都询问" },
  { value: "acceptEdits", label: "acceptEdits — 自动接受文件编辑" },
  { value: "auto", label: "auto — 模型分类器自动批准 / 拒绝" },
  { value: "plan", label: "plan — 只读规划，不执行修改" },
  { value: "bypassPermissions", label: "bypassPermissions — 跳过全部审批" },
]

const THEMES = [
  { value: "light", label: "浅色", icon: "sun" },
  { value: "dark", label: "深色", icon: "moon" },
  { value: "system", label: "跟随系统", icon: "monitor" },
] as const

const rootUser = computed(() => !!app.me?.isRoot)

const PROVIDER_OPTIONS = computed<SelectOption[]>(() => [
  { value: "", label: "使用本机 claude 默认（不注入环境变量）" },
  ...app.providers.map((p) => ({ value: p.id, label: `${p.name}（${p.id}）` })),
])
const MODE_OPTIONS = computed<SelectOption[]>(() =>
  MODES.map((m) => {
    const blocked = m.value === "bypassPermissions" && rootUser.value
    return {
      value: m.value,
      label: m.label,
      disabled: blocked,
      description: blocked ? "当前以 root 运行，claude CLI 禁止该模式" : undefined,
    }
  }),
)

function parseFontSize(): number {
  const size = parseInt(localStorage.getItem("ccw-font-size") || "15", 10)
  return size >= 12 && size <= 20 ? size : 15
}

const draft = ref<Record<string, string>>({})
const savingDefaults = ref(false)
const savingRuntime = ref(false)
const fontSize = ref(parseFontSize())
const info = ref<any>(null)
const password = ref({ current: "", next: "", confirm: "" })
const passwordBusy = ref(false)
const passwordError = ref("")

watch(
  () => app.ui.settingsOpen,
  (open) => {
    if (!open) return
    syncDraft()
    void app.loadSettings()
    void app.loadProviders()
    api<any>("/api/info")
      .then((data) => (info.value = data))
      .catch(() => {})
  },
  { immediate: true },
)

watch(
  () => app.settings,
  () => {
    if (app.ui.settingsOpen) syncDraft()
  },
)

function syncDraft() {
  draft.value = {
    defaultProviderId: app.settings.defaultProviderId || "",
    defaultModel: app.settings.defaultModel || "",
    defaultEffort: app.settings.defaultEffort || "",
    defaultPermissionMode: app.settings.defaultPermissionMode || "",
    maxSessions: app.settings.maxSessions || "",
    idleMinutes: app.settings.idleMinutes || "",
  }
}

function setFont(size: number) {
  const next = Math.max(12, Math.min(20, size))
  fontSize.value = next
  localStorage.setItem("ccw-font-size", String(next))
  document.documentElement.style.setProperty("--chat-font-size", next + "px")
}

async function saveKeys(keys: string[], setBusy: (busy: boolean) => void, okMessage: string) {
  setBusy(true)
  try {
    const payload: Record<string, string> = {}
    for (const key of keys) payload[key] = draft.value[key] ?? ""
    await api("/api/settings", { method: "PUT", body: payload })
    await app.loadSettings()
    app.toast(okMessage, "ok")
  } catch (e: any) {
    if (e?.status !== 401) app.toast(e?.message || "保存失败")
  } finally {
    setBusy(false)
  }
}

async function changePassword() {
  if (passwordBusy.value) return
  passwordError.value = ""
  if (!password.value.current || !password.value.next) {
    passwordError.value = "请填写当前密码与新密码"
    return
  }
  if (password.value.next.length < 8) {
    passwordError.value = "新密码至少 8 位"
    return
  }
  if (password.value.next !== password.value.confirm) {
    passwordError.value = "两次输入的新密码不一致"
    return
  }
  passwordBusy.value = true
  try {
    await api("/api/auth/password", {
      method: "POST",
      body: { current: password.value.current, next: password.value.next },
    })
    app.toast("密码已修改，请重新登录", "ok")
    password.value = { current: "", next: "", confirm: "" }
    app.setUI({ settingsOpen: false })
    await app.logout()
  } catch (e: any) {
    passwordError.value = e?.message || "修改失败"
  } finally {
    passwordBusy.value = false
  }
}

const provModels = computed(() => app.providers.find((p) => p.id === draft.value.defaultProviderId)?.models || [])
const MODEL_OPTIONS = computed<SelectOption[]>(() => provModels.value.map((m) => ({ value: m, label: m })))
</script>

<template>
  <AppModal v-if="app.ui.settingsOpen" title="设置" @close="app.setUI({ settingsOpen: false })">
    <!-- 账户 -->
    <section class="border-b border-line pb-4">
      <h3 class="text-[12px] font-semibold uppercase tracking-wide text-muted">账户</h3>
      <div class="mt-3">
        <div class="mb-3 flex items-center justify-between gap-2 rounded-card bg-panel px-3 py-2.5">
          <div class="min-w-0">
            <div class="truncate text-[13px] font-medium text-ink">{{ app.me?.username || "admin" }}</div>
            <div class="text-[11.5px] text-muted">管理员</div>
          </div>
          <button type="button" :class="cx(BTN_GHOST, 'h-8 px-3 text-[12.5px]')" @click="void app.logout()">
            <Icon name="logout" :size="14" />
            退出登录
          </button>
        </div>

        <form class="flex flex-col gap-2" @submit.prevent="changePassword">
          <input v-model="password.current" type="password" autocomplete="current-password" :class="INPUT" placeholder="当前密码" />
          <div class="grid grid-cols-2 gap-2">
            <input v-model="password.next" type="password" autocomplete="new-password" :class="INPUT" placeholder="新密码（至少 8 位）" />
            <input v-model="password.confirm" type="password" autocomplete="new-password" :class="INPUT" placeholder="重复新密码" />
          </div>
          <div v-if="passwordError" class="text-[12px] text-danger">{{ passwordError }}</div>
          <button type="submit" :class="BTN_GHOST" :disabled="passwordBusy">
            <Icon v-if="passwordBusy" name="loader" :size="13" class="spin" />
            修改密码（修改后需重新登录）
          </button>
        </form>
      </div>
    </section>

    <!-- 外观 -->
    <section class="border-b border-line py-4">
      <h3 class="text-[12px] font-semibold uppercase tracking-wide text-muted">外观</h3>
      <div class="mt-3">
        <div class="mb-4 flex items-center gap-2">
          <button
            v-for="theme in THEMES"
            :key="theme.value"
            type="button"
            :class="
              cx(
                'flex flex-1 items-center justify-center gap-1.5 rounded-card border px-2 py-2 text-[12.5px] transition-colors',
                app.ui.theme === theme.value ? 'border-brand bg-brand-soft text-brand' : 'border-line bg-canvas text-muted hover:text-ink',
              )
            "
            @click="app.setTheme(theme.value)"
          >
            <Icon :name="theme.icon" :size="15" />
            {{ theme.label }}
          </button>
        </div>

        <div class="flex items-center justify-between gap-2">
          <span class="text-[12.5px] text-ink-2">聊天字号</span>
          <span class="text-[12px] tabular-nums text-muted">{{ fontSize }}px</span>
        </div>
        <input
          type="range"
          min="12"
          max="20"
          step="1"
          :value="fontSize"
          class="mt-2 w-full accent-[var(--c-brand)]"
          @input="setFont(parseInt(($event.target as HTMLInputElement).value, 10))"
        />
        <div class="mt-2 rounded-card bg-panel px-3 py-2">
          <div class="chat-root text-ink">正文示例：CCW 工作台</div>
          <div class="chat-secondary text-muted">次级文字与工具摘要</div>
          <div class="chat-caption text-faint">说明文字 / 时间戳</div>
          <div class="chat-code mt-1">const answer = 42</div>
        </div>
      </div>
    </section>

    <!-- 默认模型 -->
    <section class="border-b border-line py-4">
      <h3 class="text-[12px] font-semibold uppercase tracking-wide text-muted">新对话默认模型</h3>
      <p class="mt-1 text-[11.5px] leading-relaxed text-faint">仅影响之后新建的对话；已存在的对话在输入框的模型菜单中单独调整。</p>
      <div class="mt-3">
        <div class="mb-3">
          <label class="mb-1.5 block text-[12px] text-ink-2">默认提供商</label>
          <SelectMenu
            :model-value="draft.defaultProviderId || ''"
            :options="PROVIDER_OPTIONS"
            placeholder="使用本机 claude 默认（不注入环境变量）"
            @update:model-value="(v) => (draft = { ...draft, defaultProviderId: v, defaultModel: '' })"
          />
        </div>
        <div class="mb-3">
          <label class="mb-1.5 block text-[12px] text-ink-2">默认模型</label>
          <SelectMenu
            :model-value="draft.defaultModel || ''"
            :options="MODEL_OPTIONS"
            editable
            placeholder="留空跟随 claude 默认"
            @update:model-value="(v) => (draft = { ...draft, defaultModel: v })"
          />
        </div>
        <div class="mb-3 grid grid-cols-2 gap-2">
          <div>
            <label class="mb-1.5 block text-[12px] text-ink-2">默认推理档位</label>
            <SelectMenu
              :model-value="draft.defaultEffort || ''"
              :options="EFFORTS"
              @update:model-value="(v) => (draft = { ...draft, defaultEffort: v })"
            />
          </div>
          <div>
            <label class="mb-1.5 block text-[12px] text-ink-2">默认权限模式</label>
            <SelectMenu
              :model-value="draft.defaultPermissionMode || ''"
              :options="MODE_OPTIONS"
              @update:model-value="(v) => (draft = { ...draft, defaultPermissionMode: v })"
            />
          </div>
        </div>
        <button
          type="button"
          :class="BTN_PRIMARY"
          :disabled="savingDefaults"
          @click="void saveKeys(['defaultProviderId', 'defaultModel', 'defaultEffort', 'defaultPermissionMode'], (busy) => (savingDefaults = busy), '默认模型设置已保存')"
        >
          <Icon v-if="savingDefaults" name="loader" :size="13" class="spin" />
          <Icon v-else name="check" :size="14" />
          保存默认模型
        </button>
      </div>
    </section>

    <!-- 运行时 -->
    <section class="border-b border-line py-4">
      <h3 class="text-[12px] font-semibold uppercase tracking-wide text-muted">运行时</h3>
      <div class="mt-3">
        <div class="mb-3 grid grid-cols-2 gap-2">
          <div>
            <label class="mb-1.5 block text-[12px] text-ink-2">最多并发会话</label>
            <input
              :class="INPUT"
              inputmode="numeric"
              :value="draft.maxSessions || ''"
              placeholder="例如 4（留空不限）"
              @input="draft = { ...draft, maxSessions: ($event.target as HTMLInputElement).value.replace(/[^0-9]/g, '') }"
            />
          </div>
          <div>
            <label class="mb-1.5 block text-[12px] text-ink-2">空闲回收（分钟）</label>
            <input
              :class="INPUT"
              inputmode="numeric"
              :value="draft.idleMinutes || ''"
              placeholder="例如 30（留空不回收）"
              @input="draft = { ...draft, idleMinutes: ($event.target as HTMLInputElement).value.replace(/[^0-9]/g, '') }"
            />
          </div>
        </div>
        <button
          type="button"
          :class="BTN_PRIMARY"
          :disabled="savingRuntime"
          @click="void saveKeys(['maxSessions', 'idleMinutes'], (busy) => (savingRuntime = busy), '运行时设置已保存')"
        >
          <Icon v-if="savingRuntime" name="loader" :size="13" class="spin" />
          <Icon v-else name="check" :size="14" />
          保存运行时设置
        </button>
      </div>
    </section>

    <!-- 关于 -->
    <section class="pt-4">
      <h3 class="text-[12px] font-semibold uppercase tracking-wide text-muted">关于</h3>
      <div class="mt-3">
        <dl class="grid grid-cols-[88px_minmax(0,1fr)] gap-x-2 gap-y-1.5 text-[12px]">
          <dt class="text-muted">应用</dt>
          <dd class="truncate font-mono text-ink-2">CCW</dd>
          <dt class="text-muted">版本</dt>
          <dd class="truncate font-mono text-ink-2">{{ info?.version || app.me?.version || "—" }}</dd>
          <dt class="text-muted">运行身份</dt>
          <dd :class="(info?.isRoot ?? app.me?.isRoot) ? 'text-warn' : 'text-ink-2'">
            {{ (info?.isRoot ?? app.me?.isRoot) ? "root（claude CLI 禁止「跳过权限」）" : "普通用户" }}
          </dd>
          <dt class="text-muted">claude 命令</dt>
          <dd class="truncate font-mono text-ink-2">{{ info?.claudeBin || app.me?.claudeBin || "claude" }}</dd>
          <dt class="text-muted">claude 可用</dt>
          <dd :class="info?.claudeAvailable ? 'text-ok' : 'text-warn'">
            {{ info ? (info.claudeAvailable ? "已在 PATH 中找到" : "未在 PATH 中找到（请安装 claude CLI 或用 -bin 指定）") : "—" }}
          </dd>
          <dt class="text-muted">数据目录</dt>
          <dd class="break-all font-mono text-[11.5px] text-ink-2">{{ info?.dataDir || app.me?.dataDir || "—" }}</dd>
          <dt class="text-muted">claude 配置</dt>
          <dd class="break-all font-mono text-[11.5px] text-ink-2">{{ info?.claudeHome || "<数据目录>/claude" }}</dd>
        </dl>
      </div>
    </section>
  </AppModal>
</template>
