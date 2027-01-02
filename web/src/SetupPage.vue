<script setup lang="ts">
import { ref } from "vue"
import { app } from "./store"
import AuthShell from "./AuthShell.vue"
import { AUTH_INPUT } from "./ui"
import { cx } from "./utils"

const username = ref("")
const password = ref("")
const passwordConfirm = ref("")
const busy = ref(false)
const err = ref("")

async function submit() {
  if (busy.value) return
  const name = username.value.trim()
  if (!name) {
    err.value = "请输入管理员用户名"
    return
  }
  if (password.value.length < 8) {
    err.value = "密码至少 8 位"
    return
  }
  if (password.value !== passwordConfirm.value) {
    err.value = "两次输入的密码不一致"
    return
  }
  busy.value = true
  err.value = ""
  try {
    await app.setup(name, password.value)
  } catch (e: any) {
    err.value = e?.message || "初始化失败"
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <AuthShell subtitle="首次使用：设置管理员账号与密码" :busy="busy" :error="err" button-label="设置并进入" busy-label="正在初始化…" @submit="submit">
    <label class="mb-1.5 block text-[12.5px] font-medium text-ink-2" for="setup-user">管理员用户名</label>
    <input id="setup-user" v-model="username" name="username" autocomplete="username" autofocus placeholder="admin" :class="cx(AUTH_INPUT, 'mb-4')" />

    <label class="mb-1.5 block text-[12.5px] font-medium text-ink-2" for="setup-pass">密码</label>
    <input id="setup-pass" v-model="password" name="password" type="password" autocomplete="new-password" placeholder="至少 8 位" :class="cx(AUTH_INPUT, 'mb-4')" />

    <label class="mb-1.5 block text-[12.5px] font-medium text-ink-2" for="setup-pass2">确认密码</label>
    <input id="setup-pass2" v-model="passwordConfirm" name="confirm" type="password" autocomplete="new-password" placeholder="重复输入密码" :class="cx(AUTH_INPUT, 'mb-5')" />

    <template #footnote>
      账号与密码只保存在本机数据目录中，不会上传<br />
      进入后可在「设置 → 账户」随时修改密码
    </template>
  </AuthShell>
</template>
