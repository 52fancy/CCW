<script setup lang="ts">
import { ref } from "vue"
import { app } from "./store"
import AuthShell from "./AuthShell.vue"
import { AUTH_INPUT } from "./ui"
import { cx } from "./utils"

const username = ref("")
const password = ref("")
const busy = ref(false)
const err = ref("")

async function submit() {
  if (busy.value) return
  if (!username.value.trim() || !password.value) {
    err.value = "请输入管理员用户名和密码"
    return
  }
  busy.value = true
  err.value = ""
  try {
    await app.login(username.value.trim(), password.value)
  } catch (e: any) {
    err.value = e?.message || "登录失败"
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <AuthShell subtitle="管理员登录后使用本地 claude CLI 工作台" :busy="busy" :error="err" button-label="登录" busy-label="登录中…" @submit="submit">
    <label class="mb-1.5 block text-[12.5px] font-medium text-ink-2" for="login-user">用户名</label>
    <input id="login-user" v-model="username" name="username" autocomplete="username" autofocus placeholder="admin" :class="cx(AUTH_INPUT, 'mb-4')" />

    <label class="mb-1.5 block text-[12.5px] font-medium text-ink-2" for="login-pass">密码</label>
    <input id="login-pass" v-model="password" name="password" type="password" autocomplete="current-password" placeholder="••••••••" :class="cx(AUTH_INPUT, 'mb-5')" />

    <template #footnote>
      使用首次使用时设置的管理员账号登录<br />
      登录后可在「设置 → 账户」修改密码
    </template>
  </AuthShell>
</template>
