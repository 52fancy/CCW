// 内联 SVG 图标：name → { 默认尺寸, 内部图形 }。组件见 Icon.vue。
export const ICONS: Record<string, { size: number; d: string }> = {
  plus: { size: 18, d: '<path d="M12 5v14M5 12h14" />' },
  settings: {
    size: 18,
    d: '<circle cx="12" cy="12" r="3" /><path d="M19.4 15a1.7 1.7 0 0 0 .34 1.87l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.7 1.7 0 0 0-1.87-.34 1.7 1.7 0 0 0-1 1.55V21a2 2 0 1 1-4 0v-.09a1.7 1.7 0 0 0-1.1-1.55 1.7 1.7 0 0 0-1.87.34l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.7 1.7 0 0 0 .34-1.87 1.7 1.7 0 0 0-1.55-1H3a2 2 0 1 1 0-4h.09a1.7 1.7 0 0 0 1.55-1.1 1.7 1.7 0 0 0-.34-1.87l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.7 1.7 0 0 0 1.87.34H9a1.7 1.7 0 0 0 1-1.55V3a2 2 0 1 1 4 0v.09a1.7 1.7 0 0 0 1 1.55 1.7 1.7 0 0 0 1.87-.34l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.7 1.7 0 0 0-.34 1.87V9a1.7 1.7 0 0 0 1.55 1H21a2 2 0 1 1 0 4h-.09a1.7 1.7 0 0 0-1.51 1Z" />',
  },
  "panel-right": {
    size: 18,
    d: '<rect x="3" y="4" width="18" height="16" rx="3" /><path d="M15 4v16" />',
  },
  folder: {
    size: 16,
    d: '<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7Z" />',
  },
  "folder-open": {
    size: 16,
    d: '<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v1H3V7Z" /><path d="M3 10h18l-1.5 8a2 2 0 0 1-2 1.6H6.5a2 2 0 0 1-2-1.6L3 10Z" />',
  },
  "chevron-right": { size: 14, d: '<path d="m9 6 6 6-6 6" />' },
  "chevron-down": { size: 14, d: '<path d="m6 9 6 6 6-6" />' },
  x: { size: 16, d: '<path d="M6 6l12 12M18 6 6 18" />' },
  send: { size: 16, d: '<path d="M12 19V5M5 12l7-7 7 7" />' },
  "arrow-down": { size: 16, d: '<path d="M12 5v14M5 12l7 7 7-7" />' },
  stop: { size: 14, d: '<rect x="6" y="6" width="12" height="12" rx="2" fill="currentColor" />' },
  paperclip: {
    size: 16,
    d: '<path d="m21 11-8.5 8.5a5 5 0 0 1-7-7L14 4a3.5 3.5 0 0 1 5 5l-8.5 8.5a2 2 0 0 1-3-3L15 7" />',
  },
  shield: { size: 16, d: '<path d="M12 3 4.5 6v5.5c0 4.5 3 7.8 7.5 9.5 4.5-1.7 7.5-5 7.5-9.5V6L12 3Z" />' },
  cpu: {
    size: 16,
    d: '<rect x="6" y="6" width="12" height="12" rx="2" /><path d="M9 2v3M15 2v3M9 19v3M15 19v3M2 9h3M2 15h3M19 9h3M19 15h3" /><rect x="9.5" y="9.5" width="5" height="5" rx="1" />',
  },
  clock: { size: 16, d: '<circle cx="12" cy="12" r="8.5" /><path d="M12 7.5V12l3 2" />' },
  sparkles: {
    size: 16,
    d: '<path d="m12 3 1.8 5.2L19 10l-5.2 1.8L12 17l-1.8-5.2L5 10l5.2-1.8L12 3Z" /><path d="M19 16v4M17 18h4" />',
  },
  plug: { size: 16, d: '<path d="M9 3v5M15 3v5M6 8h12v3a6 6 0 0 1-6 6 6 6 0 0 1-6-6V8ZM12 17v4" />' },
  grid: {
    size: 16,
    d: '<rect x="4" y="4" width="6.5" height="6.5" rx="1.5" /><rect x="13.5" y="4" width="6.5" height="6.5" rx="1.5" /><rect x="4" y="13.5" width="6.5" height="6.5" rx="1.5" /><rect x="13.5" y="13.5" width="6.5" height="6.5" rx="1.5" />',
  },
  chart: { size: 16, d: '<path d="M4 20V10M10 20V4M16 20v-7M22 20H2" />' },
  chat: { size: 16, d: '<path d="M21 12a8 8 0 0 1-8 8H4l2-3.2A8 8 0 1 1 21 12Z" />' },
  pin: { size: 14, d: '<path d="M9 4h6l-1 6 4 3v2H6v-2l4-3-1-6ZM12 15v5" />' },
  archive: {
    size: 14,
    d: '<rect x="3" y="4" width="18" height="4" rx="1.2" /><path d="M5 8v10a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8M10 12h4" />',
  },
  trash: { size: 14, d: '<path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v6M14 11v6" />' },
  edit: { size: 14, d: '<path d="M4 20h4L19 9a2.8 2.8 0 0 0-4-4L4 16v4ZM13.5 6.5l4 4" />' },
  check: { size: 14, d: '<path d="m4.5 12.5 5 5 10-11" />' },
  copy: {
    size: 14,
    d: '<rect x="8" y="8" width="12" height="12" rx="2" /><path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2" />',
  },
  refresh: {
    size: 15,
    d: '<path d="M20 11a8 8 0 0 0-14.5-4M4 4v4h4M4 13a8 8 0 0 0 14.5 4M20 20v-4h-4" />',
  },
  terminal: {
    size: 15,
    d: '<rect x="3" y="4" width="18" height="16" rx="2.5" /><path d="m7 9 3 3-3 3M12.5 15H17" />',
  },
  file: { size: 15, d: '<path d="M6 3h8l4 4v14H6V3Z" /><path d="M14 3v4h4" />' },
  image: {
    size: 15,
    d: '<rect x="3" y="4" width="18" height="16" rx="2.5" /><circle cx="8.5" cy="9.5" r="1.5" /><path d="m4 17 5-4 4 3 3-2 4 4" />',
  },
  "git-branch": {
    size: 15,
    d: '<circle cx="6" cy="5" r="2" /><circle cx="6" cy="19" r="2" /><circle cx="18" cy="8" r="2" /><path d="M6 7v10M18 10c0 4-4 4-6 4.5-3 .7-4 2-4 2.5" />',
  },
  "git-pr": {
    size: 15,
    d: '<circle cx="6" cy="5" r="2" /><circle cx="6" cy="19" r="2" /><circle cx="18" cy="19" r="2" /><path d="M6 7v10M18 17V9a3 3 0 0 0-3-3h-3M14 4l-2 2 2 2" />',
  },
  search: { size: 15, d: '<circle cx="11" cy="11" r="6.5" /><path d="m20 20-3.8-3.8" />' },
  sun: {
    size: 16,
    d: '<circle cx="12" cy="12" r="4" /><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" />',
  },
  moon: { size: 16, d: '<path d="M20 14.5A8 8 0 0 1 9.5 4a8 8 0 1 0 10.5 10.5Z" />' },
  monitor: { size: 16, d: '<rect x="3" y="4" width="18" height="12" rx="2" /><path d="M8 20h8M12 16v4" />' },
  logout: { size: 16, d: '<path d="M10 4H6a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h4M15 16l4-4-4-4M19 12H9" />' },
  alert: { size: 15, d: '<path d="M12 3 2.5 20h19L12 3Z" /><path d="M12 10v4M12 17.2v.3" />' },
  loader: { size: 15, d: '<path d="M12 3a9 9 0 1 0 9 9" />' },
  "arrow-left": { size: 16, d: '<path d="M19 12H5M11 6l-6 6 6 6" />' },
  menu: { size: 18, d: '<path d="M4 7h16M4 12h16M4 17h16" />' },
  more: {
    size: 15,
    d: '<circle cx="5" cy="12" r="1.2" fill="currentColor" /><circle cx="12" cy="12" r="1.2" fill="currentColor" /><circle cx="19" cy="12" r="1.2" fill="currentColor" />',
  },
  layers: { size: 15, d: '<path d="m12 3 9 5-9 5-9-5 9-5ZM3 13l9 5 9-5M3 17.5l9 5 9-5" />' },
  user: { size: 15, d: '<circle cx="12" cy="8" r="4" /><path d="M4 21a8 8 0 0 1 16 0" />' },
  wrench: {
    size: 15,
    d: '<path d="M14.5 6.5a4 4 0 0 0 5 5L11 20a2.1 2.1 0 0 1-3-3l8.5-8.5a4 4 0 0 0-2-2Z" />',
  },
  globe: {
    size: 15,
    d: '<circle cx="12" cy="12" r="9" /><path d="M3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18" />',
  },
}
