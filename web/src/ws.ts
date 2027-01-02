import { wsURL } from "./api"
import { app } from "./store"

let retry = 0
let sock: WebSocket | null = null
let stopped = false
let pingTimer: number | undefined

function connect() {
  if (stopped) return
  try {
    sock = new WebSocket(wsURL())
  } catch {
    scheduleReconnect()
    return
  }
  sock.onopen = () => {
    retry = 0
    clearInterval(pingTimer)
    pingTimer = window.setInterval(() => {
      if (sock && sock.readyState === 1) sock.send(JSON.stringify({ type: "ping" }))
    }, 20000)
    // 重连后重新拉一次列表与当前对话（补上断线期间的事件）
    void app.loadConversations()
    if (app.activeId) void app.openConversation(app.activeId)
  }
  sock.onmessage = (e) => {
    try {
      app.handleWS(JSON.parse(e.data))
    } catch {
      /* 忽略无法解析的帧 */
    }
  }
  sock.onclose = () => {
    clearInterval(pingTimer)
    sock = null
    scheduleReconnect()
  }
  sock.onerror = () => {
    try {
      sock?.close()
    } catch {}
  }
}

function scheduleReconnect() {
  if (stopped) return
  const delay = Math.min(15000, 600 * Math.pow(1.7, retry++))
  window.setTimeout(connect, delay)
}

export function startSocket() {
  stopped = false
  connect()
}

export function stopSocket() {
  stopped = true
  clearInterval(pingTimer)
  try {
    sock?.close()
  } catch {}
  sock = null
}
