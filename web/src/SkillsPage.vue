<script setup lang="ts">
import { computed, ref, watch } from "vue"
import { api } from "./api"
import { app } from "./store"
import type { Skill } from "./types"
import PageShell from "./PageShell.vue"
import AppModal from "./AppModal.vue"
import FormField from "./FormField.vue"
import Icon from "./Icon.vue"
import { BTN_GHOST, BTN_PRIMARY, CARD, INPUT, TEXTAREA } from "./ui"
import { cx } from "./utils"

const items = ref<Skill[]>([])
const loaded = ref(false)
const editing = ref<{ scope: "user" | "project"; name: string; content: string; isNew: boolean } | null>(null)
const saving = ref(false)

const cwd = computed(() => {
  const conv = app.conversations.find((c) => c.id === app.activeId)
  return conv?.cwd || app.newCwd || app.workspaces[0]?.path || ""
})

async function load() {
  try {
    const d = await api<{ skills: Skill[] }>(`/api/skills?cwd=${encodeURIComponent(cwd.value)}`)
    items.value = d.skills || []
  } catch (e: any) {
    if (e?.status !== 401) app.toast(e?.message || "加载技能失败")
  } finally {
    loaded.value = true
  }
}

watch(cwd, () => void load(), { immediate: true })

async function save() {
  if (!editing.value || saving.value) return
  const e = editing.value
  if (!/^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$/.test(e.name.trim())) {
    app.toast("技能名需以字母或数字开头，仅含字母、数字、- 和 _")
    return
  }
  if (!e.content.trim()) {
    app.toast("SKILL.md 内容不能为空")
    return
  }
  saving.value = true
  try {
    await api("/api/skills", {
      method: "PUT",
      body: { scope: e.scope, cwd: e.scope === "project" ? cwd.value : "", name: e.name.trim(), content: e.content },
    })
    app.toast("技能已保存", "ok")
    editing.value = null
    await load()
  } catch (err: any) {
    if (err?.status !== 401) app.toast(err?.message || "保存失败")
  } finally {
    saving.value = false
  }
}

async function remove(s: Skill) {
  const ok = await app.confirm({
    title: "删除技能",
    message: `确定删除技能「${s.name}」？`,
    tone: "danger",
    confirmLabel: "删除",
  })
  if (!ok) return
  try {
    await api(`/api/skills?scope=${s.scope}&cwd=${encodeURIComponent(cwd.value)}&name=${encodeURIComponent(s.name)}`, { method: "DELETE" })
    app.toast("已删除", "ok")
    await load()
  } catch (e: any) {
    if (e?.status !== 401) app.toast(e?.message || "删除失败")
  }
}

function openNew(scope: "user" | "project") {
  editing.value = {
    scope,
    name: "",
    isNew: true,
    content: "---\nname: my-skill\ndescription: 一句话说明这个技能什么时候使用\n---\n\n# 技能说明\n\n在这里写具体步骤与约束。\n",
  }
}
</script>

<template>
  <PageShell icon="sparkles" title="技能中心" subtitle="管理 SKILL.md：用户级对所有项目生效，项目级只对当前工作目录生效">
    <template #actions>
      <button type="button" :class="BTN_GHOST" @click="openNew('project')"><Icon name="plus" :size="15" />项目级</button>
      <button type="button" :class="BTN_PRIMARY" @click="openNew('user')"><Icon name="plus" :size="15" />用户级技能</button>
    </template>

    <div class="mb-3 flex flex-wrap items-center gap-2 text-[12px] text-muted">
      <span>当前项目：</span>
      <code class="truncate rounded bg-panel px-1.5 py-0.5 text-[11.5px] text-ink-2">{{ cwd || "（未选择工作区）" }}</code>
    </div>

    <div v-if="loaded && items.length === 0" :class="cx(CARD, 'flex flex-col items-center gap-3 px-6 py-12 text-center')">
      <span class="flex h-11 w-11 items-center justify-center rounded-card bg-panel text-muted"><Icon name="sparkles" :size="20" /></span>
      <div class="text-[14px] font-medium text-ink">还没有技能</div>
      <p class="max-w-[440px] text-[12.5px] leading-relaxed text-muted">
        技能以 SKILL.md 保存到 <code class="rounded bg-panel px-1 text-[11.5px]">~/.claude/skills/&lt;名称&gt;/</code>（用户级）或
        <code class="rounded bg-panel px-1 text-[11.5px]">项目/.claude/skills/&lt;名称&gt;/</code>（项目级），claude 会按需加载。
      </p>
      <button type="button" :class="BTN_PRIMARY" @click="openNew('user')"><Icon name="plus" :size="15" />新建技能</button>
    </div>

    <div v-else class="grid grid-cols-1 gap-3 lg:grid-cols-2">
      <div v-for="s in items" :key="`${s.scope}-${s.name}`" :class="cx(CARD, 'flex flex-col p-4')">
        <div class="flex items-start gap-2">
          <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-card bg-brand-soft text-brand"><Icon name="sparkles" :size="15" /></span>
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2">
              <span class="truncate text-[13.5px] font-semibold text-ink">{{ s.name }}</span>
              <span :class="cx('shrink-0 rounded-full px-2 py-0.5 text-[10.5px]', s.scope === 'user' ? 'bg-panel text-muted' : 'bg-brand-soft text-brand')">
                {{ s.scope === "user" ? "用户级" : "项目级" }}
              </span>
            </div>
            <div class="mt-1 truncate font-mono text-[11px] text-faint">{{ s.path }}</div>
          </div>
        </div>
        <p v-if="s.description" class="mt-2.5 line-clamp-2 text-[12.5px] leading-relaxed text-ink-2">{{ s.description }}</p>
        <div class="mt-3 flex items-center gap-2">
          <button
            type="button"
            :class="cx(BTN_GHOST, 'h-8 px-3 text-[12.5px]')"
            @click="editing = { scope: s.scope as 'user' | 'project', name: s.name, content: s.content, isNew: false }"
          >
            编辑
          </button>
          <button
            type="button"
            class="rounded-md p-1.5 text-muted transition-colors hover:bg-danger/10 hover:text-danger"
            aria-label="删除技能"
            title="删除"
            @click="void remove(s)"
          >
            <Icon name="trash" :size="14" />
          </button>
        </div>
      </div>
    </div>

    <AppModal v-if="editing" :title="editing.isNew ? '新建技能' : `编辑技能 ${editing.name}`" wide @close="editing = null">
      <div class="mb-3.5 flex items-center gap-2">
        <button
          v-for="sc in (['user', 'project'] as const)"
          :key="sc"
          type="button"
          :disabled="!editing.isNew && editing.scope !== sc"
          :class="
            cx(
              'rounded-full px-3 py-1.5 text-[12.5px] transition-colors disabled:opacity-50',
              editing.scope === sc ? 'bg-brand text-white' : 'bg-panel text-muted hover:text-ink',
            )
          "
          @click="editing = { ...editing, scope: sc }"
        >
          {{ sc === "user" ? "用户级（~/.claude/skills）" : "项目级（.claude/skills）" }}
        </button>
      </div>
      <FormField label="技能名称" hint="对应目录名，仅字母、数字、- 和 _，例如 code-review。">
        <input v-model="editing.name" :class="cx(INPUT, 'font-mono text-[12.5px]')" :disabled="!editing.isNew" placeholder="my-skill" />
      </FormField>
      <FormField label="SKILL.md 内容" hint="顶部 --- 之间为 frontmatter（name / description），正文写步骤与约束。">
        <textarea v-model="editing.content" :class="cx(TEXTAREA, 'font-mono text-[12.5px]')" rows="14" spellcheck="false" />
      </FormField>
      <template #footer>
        <button type="button" :class="BTN_GHOST" @click="editing = null">取消</button>
        <button type="button" :class="BTN_PRIMARY" :disabled="saving" @click="void save()">
          <Icon v-if="saving" name="loader" :size="14" class="spin" />保存技能
        </button>
      </template>
    </AppModal>
  </PageShell>
</template>
