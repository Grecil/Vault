export type Theme = 'light' | 'dark'

const system = matchMedia('(prefers-color-scheme: dark)')

/** Applies the saved theme. Without one, the stylesheet follows the system. */
export function loadTheme() {
  const saved = localStorage.getItem('theme')
  if (saved === 'light' || saved === 'dark') document.documentElement.dataset.theme = saved
}

export const currentTheme = () => (document.documentElement.dataset.theme as Theme | undefined) ?? (system.matches ? 'dark' : 'light')

export function setTheme(theme: Theme) {
  document.documentElement.dataset.theme = theme
  localStorage.setItem('theme', theme)
}
