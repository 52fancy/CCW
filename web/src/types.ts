export interface Conversation {
  id: string
  title: string
  cwd: string
  providerId: string
  model: string
  effort: string
  contextWindow: number
  maxOutput: number
  permissionMode: string
  mode: string
  archived: boolean
  pinned: boolean
  started: boolean
  createdAt: number
  updatedAt: number
  lastMessageAt: number
}

export interface Entry {
  seq: number
  role: "user" | "assistant" | "system"
  kind: "text" | "message" | "tool_result" | "result" | "event"
  payload: any
  ts: number
}

export interface Permission {
  requestId: string
  toolName: string
  displayName?: string
  description?: string
  input: any
  suggestions?: any
  toolUseId?: string
  agentId?: string
  blockedPath?: string
  ts: number
}

export interface AttachmentMeta {
  id: string
  name: string
  mime: string
  size: number
}

export interface Provider {
  id: string
  name: string
  baseUrl: string
  apiKey: string
  authStyle: "x-api-key" | "bearer"
  models: string[]
  createdAt: number
  updatedAt: number
}

export interface Preset {
  id: string
  name: string
  baseUrl: string
  authStyle: string
  region: string
}

export interface Workspace {
  path: string
  name: string
  createdAt: number
}

export interface Skill {
  name: string
  scope: "user" | "project"
  description: string
  content: string
  path: string
}

export interface PluginItem {
  name: string
  repo: string
  description: string
  installed: boolean
  path: string
  installedAt: number
}

export type SessionState = "starting" | "idle" | "busy" | "error" | "exited" | "offline"

export interface QueuedMessage {
  id: string
  text: string
  attachments: AttachmentMeta[]
}

export interface Me {
  authenticated: boolean
  username?: string
  needsSetup?: boolean
  version?: string
  dataDir?: string
  claudeBin?: string
  isRoot?: boolean
}

export interface StreamState {
  text: string
  thinking: string
  messageId?: string
  active: boolean
}
