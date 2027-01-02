<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from "vue"
import Icon from "./Icon.vue"
import type { SelectOption } from "./ui"
import { cx } from "./utils"

const props = withDefaults(
  defineProps<{
    modelValue: string
    options: SelectOption[]
    placeholder?: string
    disabled?: boolean
    size?: "md" | "sm"
    icon?: string
    editable?: boolean
  }>(),
  { size: "md" },
)
const emit = defineEmits<{ "update:modelValue": [value: string] }>()

const rootRef = ref<HTMLDivElement | null>(null)
const triggerRef = ref<HTMLButtonElement | null>(null)
const inputRef = ref<HTMLInputElement | null>(null)
const menuRef = ref<HTMLDivElement | null>(null)
const open = ref(false)
const active = ref(-1)
const menuStyle = ref<Record<string, string>>({})

const selected = computed(() => props.options.find((o) => o.value === props.modelValue))
const triggerClass = computed(() =>
  cx(
    "w-full rounded-card border bg-canvas text-ink outline-none transition-colors placeholder:text-faint disabled:cursor-not-allowed disabled:opacity-50",
    props.size === "sm" ? "h-8 text-[12.5px]" : "h-9 text-[13px]",
    open.value ? "border-brand" : "border-line focus:border-brand",
  ),
)

// 菜单挂在 body 上（position: fixed），避免被滚动容器裁剪
function position() {
  const el = rootRef.value
  if (!el) return
  const r = el.getBoundingClientRect()
  const gap = 6
  const vw = window.innerWidth
  const vh = window.innerHeight
  const width = Math.min(Math.max(r.width, 200), vw - 16)
  const left = Math.max(8, Math.min(r.left, vw - width - 8))
  const below = vh - r.bottom - gap - 8
  const above = r.top - gap - 8
  const placeAbove = below < 200 && above > below
  menuStyle.value = {
    left: `${left}px`,
    width: `${width}px`,
    maxHeight: `${Math.max(140, Math.min(320, placeAbove ? above : below))}px`,
    ...(placeAbove ? { bottom: `${vh - r.top + gap}px` } : { top: `${r.bottom + gap}px` }),
  }
}

function firstEnabled(): number {
  return props.options.findIndex((o) => !o.disabled)
}

function openMenu() {
  if (props.disabled || open.value) return
  open.value = true
  const idx = props.options.findIndex((o) => o.value === props.modelValue && !o.disabled)
  active.value = idx >= 0 ? idx : firstEnabled()
  void nextTick(position)
}

function closeMenu() {
  open.value = false
  active.value = -1
}

function toggle() {
  if (open.value) closeMenu()
  else openMenu()
}

function choose(o: SelectOption | undefined) {
  if (!o || o.disabled) return
  if (o.value !== props.modelValue) emit("update:modelValue", o.value)
  closeMenu()
  if (props.editable) inputRef.value?.focus()
  else triggerRef.value?.focus()
}

function move(step: number) {
  const n = props.options.length
  if (!n) return
  let i = active.value
  for (let k = 0; k < n; k++) {
    i = (i + step + n) % n
    if (!props.options[i].disabled) {
      active.value = i
      return
    }
  }
}

function onKey(e: KeyboardEvent) {
  if (props.disabled) return
  if (e.key === "ArrowDown") {
    e.preventDefault()
    if (!open.value) openMenu()
    else move(1)
  } else if (e.key === "ArrowUp") {
    e.preventDefault()
    if (!open.value) openMenu()
    else move(-1)
  } else if (e.key === "Enter") {
    if (!open.value) return
    e.preventDefault()
    e.stopPropagation()
    if (active.value >= 0) choose(props.options[active.value])
    else closeMenu()
  } else if (e.key === "Escape") {
    if (!open.value) return
    e.preventDefault()
    e.stopPropagation()
    closeMenu()
  } else if (e.key === "Tab") {
    if (open.value) closeMenu()
  }
}

function onInput(e: Event) {
  emit("update:modelValue", (e.target as HTMLInputElement).value)
}

function onDocDown(e: MouseEvent) {
  const t = e.target as Node | null
  if (t && (rootRef.value?.contains(t) || menuRef.value?.contains(t))) return
  closeMenu()
}

function onViewportChange() {
  position()
}

watch(open, (v, _prev, onCleanup) => {
  if (!v) return
  document.addEventListener("mousedown", onDocDown, true)
  window.addEventListener("resize", onViewportChange)
  window.addEventListener("scroll", onViewportChange, true)
  onCleanup(() => {
    document.removeEventListener("mousedown", onDocDown, true)
    window.removeEventListener("resize", onViewportChange)
    window.removeEventListener("scroll", onViewportChange, true)
  })
})

watch(
  () => props.disabled,
  (d) => {
    if (d) closeMenu()
  },
)

onBeforeUnmount(() => closeMenu())
</script>

<template>
  <div ref="rootRef" class="relative">
    <!-- 可输入模式：文本框 + 展开按钮 -->
    <div v-if="editable" class="relative">
      <input
        ref="inputRef"
        :value="modelValue"
        :placeholder="placeholder"
        :disabled="disabled"
        :class="cx(triggerClass, size === 'sm' ? 'pl-2.5 pr-8' : 'pl-3 pr-9')"
        spellcheck="false"
        autocomplete="off"
        role="combobox"
        aria-haspopup="listbox"
        :aria-expanded="open"
        @input="onInput"
        @click="openMenu()"
        @keydown="onKey"
      />
      <button
        type="button"
        tabindex="-1"
        class="absolute top-1/2 -translate-y-1/2 rounded-md p-1 text-faint transition-colors hover:text-ink disabled:cursor-not-allowed"
        :class="size === 'sm' ? 'right-1' : 'right-1.5'"
        :disabled="disabled"
        aria-label="展开选项"
        @click.stop="toggle()"
      >
        <Icon name="chevron-down" :size="13" :class="cx('transition-transform', open && 'rotate-180')" />
      </button>
    </div>

    <!-- 选择模式：按钮触发 -->
    <button
      v-else
      ref="triggerRef"
      type="button"
      :disabled="disabled"
      :class="cx(triggerClass, size === 'sm' ? 'px-2.5' : 'px-3', 'flex items-center gap-2 text-left')"
      role="combobox"
      aria-haspopup="listbox"
      :aria-expanded="open"
      @click="toggle()"
      @keydown="onKey"
    >
      <Icon v-if="icon" :name="icon" :size="15" class="shrink-0 text-muted" />
      <span :class="cx('min-w-0 flex-1 truncate', !selected && 'text-faint')" :title="selected?.label">{{ selected?.label || placeholder || "请选择" }}</span>
      <Icon name="chevron-down" :size="13" :class="cx('shrink-0 text-faint transition-transform', open && 'rotate-180')" />
    </button>

    <Teleport to="body">
      <div
        v-if="open"
        ref="menuRef"
        role="listbox"
        class="dsh-scroll fade-in fixed z-[90] overflow-y-auto rounded-card border border-line bg-canvas p-1.5 shadow-soft"
        :style="menuStyle"
      >
        <div v-if="options.length === 0" class="px-2.5 py-2 text-[12px] text-muted">暂无可选项</div>
        <button
          v-for="(o, i) in options"
          :key="o.value"
          type="button"
          role="option"
          :aria-selected="o.value === modelValue"
          :disabled="o.disabled"
          :class="
            cx(
              'flex w-full items-start gap-2 rounded-[10px] px-2.5 py-1.5 text-left transition-colors',
              o.disabled ? 'cursor-not-allowed opacity-45' : i === active ? 'bg-panel' : 'hover:bg-panel',
              o.value === modelValue && !o.disabled && 'bg-panel',
            )
          "
          @mousemove="active = i"
          @click="choose(o)"
        >
          <span class="min-w-0 flex-1">
            <span :class="cx('block break-words text-[13px] leading-5', o.danger ? 'text-danger' : 'text-ink')">{{ o.label }}</span>
            <span v-if="o.description" class="mt-0.5 block text-[11.5px] leading-relaxed text-muted">{{ o.description }}</span>
          </span>
          <Icon v-if="o.value === modelValue" name="check" :size="14" class="mt-0.5 shrink-0 text-brand" />
        </button>
      </div>
    </Teleport>
  </div>
</template>
