export const INPUT =
  "h-9 w-full rounded-card border border-line bg-canvas px-3 text-[13px] text-ink outline-none transition-colors placeholder:text-faint focus:border-brand"
export const AUTH_INPUT =
  "h-10 w-full rounded-card border border-line bg-canvas px-3 text-[14px] text-ink outline-none transition-colors placeholder:text-faint focus:border-brand"
export const TEXTAREA =
  "w-full resize-y rounded-card border border-line bg-canvas px-3 py-2 text-[13px] leading-relaxed text-ink outline-none transition-colors placeholder:text-faint focus:border-brand"
export const BTN =
  "inline-flex h-9 items-center justify-center gap-1.5 rounded-card px-3.5 text-[13px] font-medium transition-colors disabled:opacity-50"
export const BTN_PRIMARY = `${BTN} bg-brand text-white hover:bg-brand-hover`
export const BTN_GHOST = `${BTN} border border-line bg-canvas text-ink hover:border-line-strong`
export const BTN_DANGER = `${BTN} bg-danger text-canvas hover:bg-danger/90`
export const CARD = "rounded-card border border-line bg-canvas"

// 自定义下拉框（SelectMenu.vue）的选项
export interface SelectOption {
  value: string
  label: string
  description?: string
  disabled?: boolean
  danger?: boolean
}
