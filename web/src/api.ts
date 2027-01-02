export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

async function parse(res: Response): Promise<any> {
  const text = await res.text()
  let data: any = null
  try {
    data = text ? JSON.parse(text) : null
  } catch {
    data = text
  }
  if (!res.ok) {
    const msg = typeof data === "object" && data && data.error ? data.error : data || `请求失败（${res.status}）`
    if (res.status === 401 && !location.pathname.startsWith("/api")) {
      window.dispatchEvent(new CustomEvent("ccw-unauthorized"))
    }
    throw new ApiError(res.status, String(msg))
  }
  return data
}

export async function api<T = any>(path: string, opts: { method?: string; body?: any; form?: FormData } = {}): Promise<T> {
  const init: RequestInit = { method: opts.method || "GET", credentials: "same-origin" }
  if (opts.form) {
    init.body = opts.form
  } else if (opts.body !== undefined) {
    init.headers = { "Content-Type": "application/json" }
    init.body = JSON.stringify(opts.body)
  }
  const res = await fetch(path, init)
  return (await parse(res)) as T
}

export async function uploadFile(file: File, conversationId?: string): Promise<{ id: string; name: string; mime: string; size: number }> {
  const fd = new FormData()
  if (conversationId) fd.append("conversationId", conversationId)
  fd.append("file", file, file.name)
  return api("/api/attachments", { method: "POST", form: fd })
}

export function wsURL(): string {
  const proto = location.protocol === "https:" ? "wss:" : "ws:"
  return `${proto}//${location.host}/api/ws`
}
