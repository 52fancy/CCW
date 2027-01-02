<script setup lang="ts">
import { onMounted, ref } from "vue"
import { api } from "./api"
import { app } from "./store"
import type { Preset, Provider } from "./types"
import PageShell from "./PageShell.vue"
import AppModal from "./AppModal.vue"
import FormField from "./FormField.vue"
import Icon from "./Icon.vue"
import SelectMenu from "./SelectMenu.vue"
import { BTN_GHOST, BTN_PRIMARY, CARD, INPUT, TEXTAREA, type SelectOption } from "./ui"
import { cx } from "./utils"

interface ProvForm {
  id: string
  name: string
  baseUrl: string
  apiKey: string
  authStyle: "x-api-key" | "bearer"
  modelsText: string
  isNew: boolean
  presetId?: string
  keyTouched: boolean
}

const AUTH_OPTIONS: SelectOption[] = [
  { value: "x-api-key", label: "x-api-key（Anthropic 官方）" },
  { value: "bearer", label: "Authorization: Bearer（中转 / 聚合）" },
]

function setAuthStyle(v: string) {
  if (!form.value) return
  form.value = { ...form.value, authStyle: v === "bearer" ? "bearer" : "x-api-key" }
}

const presets = ref<Preset[]>([])
const form = ref<ProvForm | null>(null)
const pickOpen = ref(false)
const saving = ref(false)
const fetching = ref(false)
const showKey = ref(false)

function maskKey(k: string): string {
  if (!k) return "未设置"
  if (k.length <= 8) return "••••"
  return `${k.slice(0, 4)}••••${k.slice(-4)}`
}

onMounted(() => {
  void app.loadProviders()
  api<{ presets: Preset[] }>("/api/providers/presets")
    .then((d) => (presets.value = d.presets || []))
    .catch(() => {})
})

function openCreate(preset?: Preset) {
  pickOpen.value = false
  showKey.value = false
  form.value = {
    id: preset?.id || "",
    name: preset?.name || "",
    baseUrl: preset?.baseUrl || "",
    apiKey: "",
    authStyle: preset?.authStyle === "bearer" ? "bearer" : "x-api-key",
    modelsText: "",
    isNew: true,
    presetId: preset?.id,
    keyTouched: false,
  }
}

function openEdit(p: Provider) {
  showKey.value = false
  form.value = {
    id: p.id,
    name: p.name,
    baseUrl: p.baseUrl,
    apiKey: "",
    authStyle: p.authStyle === "bearer" ? "bearer" : "x-api-key",
    modelsText: (p.models || []).join("\n"),
    isNew: false,
    keyTouched: false,
  }
}

async function save(thenFetch = false) {
  if (!form.value || saving.value) return
  const f = form.value
  const id = f.id.trim().toLowerCase()
  if (!/^[a-z0-9_-]{1,48}$/.test(id)) {
    app.toast("提供商 ID 只能包含小写字母、数字、- 和 _")
    return
  }
  if (!f.baseUrl.trim()) {
    app.toast("API 地址不能为空")
    return
  }
  saving.value = true
  try {
    const models = f.modelsText
      .split(/[\n,]/)
      .map((m) => m.trim())
      .filter(Boolean)
    const body: any = {
      name: f.name.trim() || id,
      baseUrl: f.baseUrl.trim(),
      authStyle: f.authStyle,
      models,
    }
    if (f.apiKey.trim() || f.isNew || f.keyTouched) body.apiKey = f.apiKey.trim()
    const res = await api<{ provider: Provider }>(`/api/providers/${id}`, { method: "PUT", body })
    await app.loadProviders()
    app.toast("提供商已保存", "ok")
    if (thenFetch) {
      if (form.value) form.value = { ...form.value, isNew: false, id: res.provider.id, apiKey: "", keyTouched: false }
      void fetchModels(res.provider.id, f)
    } else {
      form.value = null
    }
  } catch (e: any) {
    if (e?.status !== 401) app.toast(e?.message || "保存失败")
  } finally {
    saving.value = false
  }
}

async function fetchModels(id: string, src: ProvForm) {
  if (!id) {
    app.toast("请先保存提供商，再拉取模型列表")
    return
  }
  fetching.value = true
  try {
    const res = await api<{ models: string[] }>(`/api/providers/${id}/models/fetch`, {
      method: "POST",
      body: {
        baseUrl: src.baseUrl.trim(),
        apiKey: src.keyTouched ? src.apiKey.trim() : "",
        authStyle: src.authStyle,
      },
    })
    const models = res.models || []
    if (form.value) form.value = { ...form.value, modelsText: models.join("\n") }
    app.toast(`拉取到 ${models.length} 个模型，点击保存生效`, "ok")
  } catch (e: any) {
    if (e?.status !== 401) app.toast(e?.message || "拉取模型失败")
  } finally {
    fetching.value = false
  }
}

async function remove(p: Provider) {
  const ok = await app.confirm({
    title: "删除提供商",
    message: `确定删除提供商「${p.name}」？`,
    tone: "danger",
    confirmLabel: "删除",
  })
  if (!ok) return
  try {
    await api(`/api/providers/${p.id}`, { method: "DELETE" })
    await app.loadProviders()
    await app.loadSettings()
    app.toast("已删除", "ok")
  } catch (e: any) {
    if (e?.status !== 401) app.toast(e?.message || "删除失败")
  }
}
</script>

<template>
  <PageShell icon="cpu" title="模型管理" :subtitle="`${presets.length} 家 Anthropic 兼容预置提供商 · 已配置 ${app.providers.length} 个`">
    <template #actions>
      <button type="button" :class="BTN_PRIMARY" @click="pickOpen = true">
        <Icon name="plus" :size="15" />添加提供商
      </button>
    </template>

    <div v-if="app.providers.length === 0" :class="cx(CARD, 'flex flex-col items-center gap-3 px-6 py-12 text-center')">
      <span class="flex h-11 w-11 items-center justify-center rounded-card bg-panel text-muted"><Icon name="cpu" :size="20" /></span>
      <div class="text-[14px] font-medium text-ink">还没有配置模型提供商</div>
      <p class="max-w-[420px] text-[12.5px] leading-relaxed text-muted">
        从内置的 {{ presets.length || 23 }} 家 Anthropic 兼容提供商中选择，填入 API Key 并自动拉取模型列表。不配置时使用本机 claude CLI 自身的登录态。
      </p>
      <button type="button" :class="BTN_PRIMARY" @click="pickOpen = true">
        <Icon name="plus" :size="15" />选择预置提供商
      </button>
    </div>

    <div v-else class="grid grid-cols-1 gap-3 lg:grid-cols-2">
      <div v-for="p in app.providers" :key="p.id" :class="cx(CARD, 'flex flex-col p-4')">
        <div class="flex items-start gap-2">
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2">
              <span class="truncate text-[14px] font-semibold text-ink">{{ p.name }}</span>
              <span class="shrink-0 rounded-full bg-panel px-2 py-0.5 text-[10.5px] text-muted">{{ p.id }}</span>
              <span class="shrink-0 rounded-full bg-panel px-2 py-0.5 text-[10.5px] text-muted">{{ p.authStyle }}</span>
            </div>
            <div class="mt-1 truncate font-mono text-[11.5px] text-faint">{{ p.baseUrl }}</div>
          </div>
          <button
            type="button"
            class="rounded-md p-1.5 text-muted transition-colors hover:bg-danger/10 hover:text-danger"
            aria-label="删除提供商"
            title="删除"
            @click="remove(p)"
          >
            <Icon name="trash" :size="14" />
          </button>
        </div>
        <div class="mt-3 flex items-center gap-3 text-[11.5px] text-muted">
          <span>Key：<span class="font-mono text-ink-2">{{ maskKey(p.apiKey) }}</span></span>
          <span>模型 {{ (p.models || []).length }} 个</span>
        </div>
        <div class="mt-2.5 flex min-h-[26px] flex-wrap gap-1.5">
          <span v-for="m in (p.models || []).slice(0, 6)" :key="m" class="max-w-[180px] truncate rounded-md bg-panel px-2 py-0.5 font-mono text-[10.5px] text-ink-2">{{ m }}</span>
          <span v-if="(p.models || []).length > 6" class="px-1 text-[10.5px] text-faint">+{{ (p.models || []).length - 6 }}</span>
          <span v-if="(p.models || []).length === 0" class="text-[11px] text-faint">尚未拉取模型列表</span>
        </div>
        <div class="mt-3.5 flex items-center gap-2">
          <button type="button" :class="cx(BTN_GHOST, 'h-8 px-3 text-[12.5px]')" @click="openEdit(p)">编辑</button>
        </div>
      </div>
    </div>

    <!-- 选择预置提供商 -->
    <AppModal v-if="pickOpen" title="选择预置提供商" wide @close="pickOpen = false">
      <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
        <button
          v-for="p in presets"
          :key="p.id"
          type="button"
          class="flex items-start gap-2 rounded-card border border-line bg-canvas px-3 py-2.5 text-left transition-colors hover:border-brand/50 hover:bg-brand-soft/40"
          @click="openCreate(p)"
        >
          <span class="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-md bg-panel text-muted"><Icon name="cpu" :size="14" /></span>
          <span class="min-w-0 flex-1">
            <span class="flex items-center gap-1.5">
              <span class="truncate text-[13px] font-medium text-ink">{{ p.name }}</span>
              <span v-if="p.region" class="shrink-0 rounded bg-panel px-1.5 py-px text-[10px] text-faint">{{ p.region }}</span>
            </span>
            <span class="mt-0.5 block truncate font-mono text-[11px] text-faint">{{ p.baseUrl }}</span>
          </span>
        </button>
        <button
          type="button"
          class="flex items-center gap-2 rounded-card border border-dashed border-line-strong px-3 py-2.5 text-left text-[13px] text-muted transition-colors hover:border-brand/50 hover:text-ink"
          @click="openCreate()"
        >
          <Icon name="plus" :size="15" />自定义 Anthropic 兼容端点
        </button>
      </div>
    </AppModal>

    <!-- 编辑 / 新建表单 -->
    <AppModal v-if="form" :title="form.isNew ? '添加提供商' : `编辑 ${form.name || form.id}`" wide @close="form = null">
      <FormField label="提供商 ID" hint="小写字母、数字、- 和 _，创建后用作存储键。">
        <input v-model="form.id" :class="INPUT" :disabled="!form.isNew || !!form.presetId" placeholder="例如 my-gateway" />
      </FormField>
      <FormField label="显示名称">
        <input v-model="form.name" :class="INPUT" placeholder="例如 Anthropic 官方" />
      </FormField>
      <FormField label="API 地址（Base URL）" hint="Anthropic 兼容端点根地址，如 https://api.anthropic.com；留不带 /v1 也可。">
        <input v-model="form.baseUrl" :class="cx(INPUT, 'font-mono text-[12.5px]')" placeholder="https://api.anthropic.com" />
      </FormField>
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <FormField
          label="API Key"
          :hint="form.isNew ? '保存后仅显示掩码，不会明文回显。' : form.keyTouched ? '留空将保留原有 Key 不变。' : '留空则保留已保存的 Key 不变。'"
        >
          <div class="flex items-center gap-1.5">
            <input
              v-model="form.apiKey"
              :class="cx(INPUT, 'min-w-0 flex-1 font-mono text-[12.5px]')"
              :type="showKey ? 'text' : 'password'"
              :placeholder="form.isNew ? 'sk-ant-…' : '••••••••（不修改请留空）'"
              autocomplete="off"
              @input="form.keyTouched = true"
            />
            <button type="button" :class="cx(BTN_GHOST, 'h-9 shrink-0 px-3 text-[12px]')" @click="showKey = !showKey">{{ showKey ? "隐藏" : "显示" }}</button>
          </div>
        </FormField>
        <FormField label="鉴权方式" hint="Anthropic 官方为 x-api-key；多数中转 / 聚合平台为 Bearer。">
          <SelectMenu :model-value="form.authStyle" :options="AUTH_OPTIONS" @update:model-value="setAuthStyle" />
        </FormField>
      </div>
      <FormField label="模型列表（每行一个）" hint="可手动填写，也可点击「拉取模型列表」自动获取后保存。">
        <textarea
          v-model="form.modelsText"
          :class="cx(TEXTAREA, 'font-mono text-[12px]')"
          rows="6"
          placeholder="claude-sonnet-4-5&#10;claude-opus-4-1"
        />
      </FormField>
      <template #footer>
        <button type="button" :class="BTN_GHOST" @click="form = null">取消</button>
        <button v-if="!form.isNew" type="button" :class="BTN_GHOST" :disabled="fetching || saving" @click="void fetchModels(form.id, form)">
          <Icon :name="fetching ? 'loader' : 'refresh'" :size="14" :class="fetching ? 'spin' : ''" />拉取模型列表
        </button>
        <button type="button" :class="BTN_GHOST" :disabled="saving || fetching" @click="void save(true)">
          <Icon :name="saving ? 'loader' : 'refresh'" :size="14" :class="saving ? 'spin' : ''" />保存并拉取模型
        </button>
        <button type="button" :class="BTN_PRIMARY" :disabled="saving" @click="void save(false)">
          <Icon v-if="saving" name="loader" :size="14" class="spin" />保存
        </button>
      </template>
    </AppModal>
  </PageShell>
</template>
