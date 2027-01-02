<script setup lang="ts">
import { onMounted, ref } from "vue"
import { api } from "./api"
import { app } from "./store"
import PageShell from "./PageShell.vue"
import AppModal from "./AppModal.vue"
import FormField from "./FormField.vue"
import Icon from "./Icon.vue"
import type { PluginItem } from "./types"
import { BTN_GHOST, BTN_PRIMARY, CARD, INPUT } from "./ui"
import { cx } from "./utils"

const items = ref<PluginItem[]>([])
const loaded = ref(false)
const busyName = ref<string | null>(null)
const addOpen = ref(false)
const form = ref({ name: "", repo: "", description: "" })
const saving = ref(false)

async function load() {
  try {
    const d = await api<{ plugins: PluginItem[] }>("/api/plugins")
    items.value = d.plugins || []
  } catch (e: any) {
    if (e?.status !== 401) app.toast(e?.message || "加载插件失败")
  } finally {
    loaded.value = true
  }
}

onMounted(() => void load())

async function install(name: string) {
  if (busyName.value) return
  busyName.value = name
  try {
    await api(`/api/plugins/${encodeURIComponent(name)}/install`, { method: "POST" })
    app.toast("插件已安装", "ok")
    await load()
  } catch (e: any) {
    if (e?.status !== 401) app.toast(e?.message || "安装失败")
  } finally {
    busyName.value = null
  }
}

async function uninstall(name: string) {
  const ok = await app.confirm({
    title: "卸载插件",
    message: `确定卸载插件「${name}」？`,
    note: "将删除本地克隆的目录。",
    tone: "danger",
    confirmLabel: "卸载",
  })
  if (!ok) return
  busyName.value = name
  try {
    await api(`/api/plugins/${encodeURIComponent(name)}/uninstall`, { method: "POST" })
    app.toast("已卸载", "ok")
    await load()
  } catch (e: any) {
    if (e?.status !== 401) app.toast(e?.message || "卸载失败")
  } finally {
    busyName.value = null
  }
}

async function save() {
  if (saving.value) return
  if (!form.value.name.trim() || !form.value.repo.trim()) {
    app.toast("名称与仓库地址不能为空")
    return
  }
  saving.value = true
  try {
    await api("/api/plugins", { method: "POST", body: form.value })
    app.toast("已添加到插件市场", "ok")
    addOpen.value = false
    form.value = { name: "", repo: "", description: "" }
    await load()
  } catch (e: any) {
    if (e?.status !== 401) app.toast(e?.message || "保存失败")
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <PageShell icon="grid" title="插件市场" subtitle="登记插件仓库并克隆安装到本地，安装后的目录会作为 --plugin-dir 传给 claude">
    <template #actions>
      <button type="button" :class="BTN_PRIMARY" @click="addOpen = true"><Icon name="plus" :size="15" />添加插件</button>
    </template>

    <div v-if="loaded && items.length === 0" :class="cx(CARD, 'flex flex-col items-center gap-3 px-6 py-12 text-center text-[13px] text-muted')">
      还没有插件，点击右上角添加
    </div>

    <div v-else class="grid grid-cols-1 gap-3 md:grid-cols-2">
      <div v-for="p in items" :key="p.name" :class="cx(CARD, 'flex flex-col p-4')">
        <div class="flex items-start gap-2.5">
          <span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-card bg-panel-strong text-ink-2"><Icon name="grid" :size="16" /></span>
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2">
              <span class="truncate text-[13.5px] font-semibold text-ink">{{ p.name }}</span>
              <span :class="cx('shrink-0 rounded-full px-2 py-0.5 text-[10.5px]', p.installed ? 'bg-ok/12 text-ok' : 'bg-panel text-muted')">
                {{ p.installed ? "已安装" : "未安装" }}
              </span>
            </div>
            <div class="mt-0.5 truncate font-mono text-[11px] text-faint">{{ p.repo }}</div>
          </div>
        </div>
        <p v-if="p.description" class="mt-2.5 line-clamp-2 text-[12.5px] leading-relaxed text-ink-2">{{ p.description }}</p>
        <div v-if="p.installed && p.path" class="mt-1.5 truncate font-mono text-[10.5px] text-faint">{{ p.path }}</div>
        <div class="mt-3 flex items-center gap-2">
          <button v-if="p.installed" type="button" :class="cx(BTN_GHOST, 'h-8 px-3 text-[12.5px]')" :disabled="busyName === p.name" @click="void uninstall(p.name)">
            <Icon v-if="busyName === p.name" name="loader" :size="13" class="spin" />卸载
          </button>
          <button v-else type="button" :class="cx(BTN_PRIMARY, 'h-8 px-3 text-[12.5px]')" :disabled="!!busyName" @click="void install(p.name)">
            <Icon v-if="busyName === p.name" name="loader" :size="13" class="spin" />
            <Icon v-else name="plus" :size="13" />
            {{ busyName === p.name ? "克隆中…" : "安装" }}
          </button>
        </div>
      </div>
    </div>

    <AppModal v-if="addOpen" title="添加插件" @close="addOpen = false">
      <FormField label="插件名" hint="字母、数字、- _ .">
        <input v-model="form.name" :class="INPUT" placeholder="my-plugin" />
      </FormField>
      <FormField label="仓库地址">
        <input v-model="form.repo" :class="cx(INPUT, 'font-mono text-[12.5px]')" placeholder="https://github.com/owner/repo" />
      </FormField>
      <FormField label="简介">
        <input v-model="form.description" :class="INPUT" placeholder="一句话描述" />
      </FormField>
      <template #footer>
        <button type="button" :class="BTN_GHOST" @click="addOpen = false">取消</button>
        <button type="button" :class="BTN_PRIMARY" :disabled="saving" @click="void save()">
          <Icon v-if="saving" name="loader" :size="14" class="spin" />添加
        </button>
      </template>
    </AppModal>
  </PageShell>
</template>
