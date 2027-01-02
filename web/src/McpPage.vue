<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { api } from "./api"
import { app } from "./store"
import PageShell from "./PageShell.vue"
import AppModal from "./AppModal.vue"
import FormField from "./FormField.vue"
import Icon from "./Icon.vue"
import { BTN_GHOST, BTN_PRIMARY, CARD, INPUT, TEXTAREA } from "./ui"
import { cx } from "./utils"

interface McpData {
  user: Record<string, any>
  project: Record<string, any>
  disabled: string[]
  userPath: string
  projectPath: string
}

function cfgSummary(cfg: any): string {
  if (!cfg) return ""
  if (cfg.url) return `url: ${cfg.url}`
  const cmd = cfg.command || ""
  const args = Array.isArray(cfg.args) ? cfg.args.join(" ") : ""
  return [cmd, args].filter(Boolean).join(" ")
}

const data = ref<McpData | null>(null)
const form = ref<{ scope: "user" | "project"; name: string; json: string } | null>(null)
const saving = ref(false)
const err = ref("")

const cwd = computed(() => {
  const conv = app.conversations.find((c) => c.id === app.activeId)
  return conv?.cwd || app.newCwd || app.workspaces[0]?.path || ""
})

async function load() {
  try {
    const d = await api<McpData>(`/api/mcp?cwd=${encodeURIComponent(cwd.value)}`)
    data.value = d
    err.value = ""
  } catch (e: any) {
    if (e?.status !== 401) err.value = e?.message || "加载 MCP 配置失败"
  }
}

watch(cwd, () => void load(), { immediate: true })

function isDisabled(name: string) {
  return !!data.value?.disabled?.includes(name)
}

async function toggle(name: string) {
  try {
    const res = await api<{ disabled: string[] }>("/api/mcp/toggle", { method: "POST", body: { name, disabled: !isDisabled(name) } })
    if (data.value) data.value = { ...data.value, disabled: res.disabled || [] }
  } catch (e: any) {
    if (e?.status !== 401) app.toast(e?.message || "操作失败")
  }
}

async function remove(scope: "user" | "project", name: string) {
  const ok = await app.confirm({
    title: "删除 MCP 服务器",
    message: `确定删除 ${scope === "user" ? "用户级" : "项目级"} MCP 服务器「${name}」？`,
    tone: "danger",
    confirmLabel: "删除",
  })
  if (!ok) return
  try {
    await api(`/api/mcp?${new URLSearchParams({ scope, cwd: scope === "project" ? cwd.value : "", name }).toString()}`, { method: "DELETE" })
    app.toast("已删除", "ok")
    await load()
  } catch (e: any) {
    if (e?.status !== 401) app.toast(e?.message || "删除失败")
  }
}

function openAdd(scope: "user" | "project") {
  form.value = {
    scope,
    name: "",
    json: JSON.stringify({ command: "npx", args: ["-y", "@modelcontextprotocol/server-filesystem", "/path/to/dir"] }, null, 2),
  }
}

async function save() {
  if (!form.value || saving.value) return
  const f = form.value
  const name = f.name.trim()
  if (!name || /[\s"']/.test(name)) {
    app.toast("名称不能为空且不能含空白或引号")
    return
  }
  let parsed: any
  try {
    parsed = JSON.parse(f.json)
    if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) throw new Error("not object")
  } catch {
    app.toast("配置必须是合法的 JSON 对象")
    return
  }
  saving.value = true
  try {
    await api("/api/mcp", { method: "POST", body: { scope: f.scope, cwd: f.scope === "project" ? cwd.value : "", name, config: parsed } })
    app.toast("MCP 服务器已保存", "ok")
    form.value = null
    await load()
  } catch (e: any) {
    if (e?.status !== 401) app.toast(e?.message || "保存失败")
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <PageShell
    icon="plug"
    title="MCP 管理"
    subtitle="每个会话启动 claude 时按「用户级 + 项目级」合并生成本次专用 --mcp-config，不会改动你原有的配置文件"
  >
    <template #actions>
      <button type="button" :class="BTN_GHOST" @click="openAdd('project')"><Icon name="plus" :size="15" />项目级</button>
      <button type="button" :class="BTN_PRIMARY" @click="openAdd('user')"><Icon name="plus" :size="15" />用户级</button>
    </template>

    <div v-if="err" class="mb-3 rounded-card border border-danger/25 bg-danger/8 px-3 py-2 text-[12.5px] text-danger">{{ err }}</div>

    <!-- 用户级 -->
    <section class="mb-6">
      <div class="mb-2 flex flex-wrap items-baseline gap-2">
        <h2 class="text-[13.5px] font-semibold text-ink">用户级</h2>
        <code class="truncate font-mono text-[11px] text-faint">{{ data?.userPath || "~/.claude.json" }}</code>
      </div>
      <div v-if="Object.keys(data?.user || {}).length === 0" class="px-1 py-2 text-[12px] text-faint">暂无配置</div>
      <div v-else class="flex flex-col gap-2">
        <div v-for="(cfg, name) in data?.user || {}" :key="name" :class="cx(CARD, 'flex items-start gap-2.5 p-3')">
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2">
              <span class="truncate font-mono text-[12.5px] font-medium text-ink">{{ name }}</span>
              <span v-if="isDisabled(String(name))" class="rounded-full bg-panel px-2 py-0.5 text-[10.5px] text-muted">已停用</span>
            </div>
            <div class="mt-1 break-all font-mono text-[11px] leading-relaxed text-faint">{{ cfgSummary(cfg) }}</div>
          </div>
          <button
            type="button"
            role="switch"
            :aria-checked="!isDisabled(String(name))"
            :class="cx('relative mt-0.5 h-5 w-9 shrink-0 rounded-full transition-colors', !isDisabled(String(name)) ? 'bg-brand' : 'bg-line-strong')"
            :title="isDisabled(String(name)) ? '点击启用' : '点击停用'"
            @click="void toggle(String(name))"
          >
            <span :class="cx('absolute top-0.5 h-4 w-4 rounded-full bg-white shadow transition-all', !isDisabled(String(name)) ? 'left-[18px]' : 'left-0.5')" />
          </button>
          <button
            type="button"
            class="rounded-md p-1.5 text-muted transition-colors hover:bg-danger/10 hover:text-danger"
            aria-label="删除 MCP 服务器"
            title="删除"
            @click="void remove('user', String(name))"
          >
            <Icon name="trash" :size="14" />
          </button>
        </div>
      </div>
    </section>

    <!-- 项目级 -->
    <section class="mb-4">
      <div class="mb-2 flex flex-wrap items-baseline gap-2">
        <h2 class="text-[13.5px] font-semibold text-ink">项目级</h2>
        <code class="truncate font-mono text-[11px] text-faint">{{ data?.projectPath || "未选择工作目录" }}</code>
      </div>
      <div v-if="Object.keys(data?.project || {}).length === 0" class="px-1 py-2 text-[12px] text-faint">暂无配置</div>
      <div v-else class="flex flex-col gap-2">
        <div v-for="(cfg, name) in data?.project || {}" :key="name" :class="cx(CARD, 'flex items-start gap-2.5 p-3')">
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2">
              <span class="truncate font-mono text-[12.5px] font-medium text-ink">{{ name }}</span>
              <span v-if="isDisabled(String(name))" class="rounded-full bg-panel px-2 py-0.5 text-[10.5px] text-muted">已停用</span>
            </div>
            <div class="mt-1 break-all font-mono text-[11px] leading-relaxed text-faint">{{ cfgSummary(cfg) }}</div>
          </div>
          <button
            type="button"
            role="switch"
            :aria-checked="!isDisabled(String(name))"
            :class="cx('relative mt-0.5 h-5 w-9 shrink-0 rounded-full transition-colors', !isDisabled(String(name)) ? 'bg-brand' : 'bg-line-strong')"
            :title="isDisabled(String(name)) ? '点击启用' : '点击停用'"
            @click="void toggle(String(name))"
          >
            <span :class="cx('absolute top-0.5 h-4 w-4 rounded-full bg-white shadow transition-all', !isDisabled(String(name)) ? 'left-[18px]' : 'left-0.5')" />
          </button>
          <button
            type="button"
            class="rounded-md p-1.5 text-muted transition-colors hover:bg-danger/10 hover:text-danger"
            aria-label="删除 MCP 服务器"
            title="删除"
            @click="void remove('project', String(name))"
          >
            <Icon name="trash" :size="14" />
          </button>
        </div>
      </div>
    </section>

    <AppModal
      v-if="form"
      :title="`添加 ${form.scope === 'user' ? '用户级' : '项目级'} MCP 服务器`"
      wide
      @close="form = null"
    >
      <FormField label="服务器名称" hint="在 mcpServers 里的键名，仅字母数字与常见符号，不含空白和引号。">
        <input v-model="form.name" :class="cx(INPUT, 'font-mono text-[12.5px]')" placeholder="filesystem" />
      </FormField>
      <FormField label="配置 JSON" hint='stdio 形态：{"command":"npx","args":["-y","包名"],"env":{...}}；远程形态：{"type":"http","url":"https://..."}'>
        <textarea v-model="form.json" :class="cx(TEXTAREA, 'font-mono text-[12px]')" rows="9" spellcheck="false" />
      </FormField>
      <template #footer>
        <button type="button" :class="BTN_GHOST" @click="form = null">取消</button>
        <button type="button" :class="BTN_PRIMARY" :disabled="saving" @click="void save()">
          <Icon v-if="saving" name="loader" :size="14" class="spin" />保存
        </button>
      </template>
    </AppModal>
  </PageShell>
</template>
