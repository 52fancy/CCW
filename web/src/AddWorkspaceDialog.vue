<script setup lang="ts">
import { onMounted, ref } from "vue"
import { api } from "./api"
import { app } from "./store"
import AppModal from "./AppModal.vue"
import Icon from "./Icon.vue"
import { BTN_GHOST, BTN_PRIMARY, INPUT } from "./ui"
import { basename, cx } from "./utils"

const emit = defineEmits<{ close: [] }>()

const path = ref("")
const dirs = ref<Array<{ name: string; path: string }>>([])
const parent = ref("")
const name = ref("")
const loading = ref(false)
const saving = ref(false)

async function browse(p: string) {
  if (loading.value) return
  loading.value = true
  try {
    const data = await api<{ path: string; parent: string; dirs: Array<{ name: string; path: string }> }>(
      `/api/fs/browse${p ? `?path=${encodeURIComponent(p)}` : ""}`,
    )
    path.value = data.path
    parent.value = data.parent
    dirs.value = data.dirs
  } catch (e: any) {
    app.toast(e.message)
  } finally {
    loading.value = false
  }
}

onMounted(() => void browse(""))

async function confirm() {
  if (!path.value || saving.value) return
  saving.value = true
  try {
    await api("/api/workspaces", { method: "POST", body: { path: path.value, name: name.value.trim() || basename(path.value) } })
    await app.loadWorkspaces()
    emit("close")
  } catch (e: any) {
    app.toast(e.message)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <AppModal title="添加工作区" @close="emit('close')">
    <div class="mb-2 flex items-center gap-2">
      <button type="button" :disabled="!parent || loading" :class="cx(BTN_GHOST, 'shrink-0')" @click="parent && void browse(parent)">上级目录</button>
      <input
        v-model="path"
        :class="cx(INPUT, 'min-w-0 flex-1 font-mono text-[12.5px]')"
        placeholder="目录路径，回车跳转"
        spellcheck="false"
        @keydown.enter="void browse(path)"
      />
      <button type="button" :disabled="loading" :class="cx(BTN_GHOST, 'shrink-0')" @click="void browse(path)">前往</button>
    </div>
    <div class="dsh-scroll h-[300px] overflow-y-auto rounded-card border border-line bg-panel/60 p-1.5">
      <div v-if="loading" class="flex items-center gap-2 p-3 text-[12px] text-muted">
        <Icon name="loader" :size="13" class="spin" />读取中…
      </div>
      <div v-if="!loading && dirs.length === 0" class="p-3 text-[12px] text-muted">此目录下没有子目录</div>
      <button v-for="d in dirs" :key="d.path" type="button" class="side-row text-[13px] text-ink-2" @click="void browse(d.path)">
        <Icon name="folder" :size="15" class="shrink-0 text-muted" />
        <span class="truncate">{{ d.name }}</span>
      </button>
    </div>
    <div class="mt-3 flex items-center gap-2">
      <input v-model="name" :class="cx(INPUT, 'max-w-[180px] shrink-0')" placeholder="显示名称（可选）" />
      <div class="min-w-0 flex-1 truncate font-mono text-[11.5px] text-muted" :title="path">{{ path }}</div>
    </div>
    <template #footer>
      <button type="button" :class="BTN_GHOST" @click="emit('close')">取消</button>
      <button type="button" :class="BTN_PRIMARY" :disabled="!path || saving" @click="void confirm()">
        <Icon v-if="saving" name="loader" :size="14" class="spin" />
        选择此目录
      </button>
    </template>
  </AppModal>
</template>
