type Theme = 'light' | 'dark'

const system = matchMedia('(prefers-color-scheme: dark)')

/** Applies the saved theme. Without one, the stylesheet follows the system. */
export function loadTheme() {
  const saved = localStorage.getItem('theme')
  if (saved === 'light' || saved === 'dark') document.documentElement.dataset.theme = saved
}

export const currentTheme = () => (document.documentElement.dataset.theme as Theme | undefined) ?? (system.matches ? 'dark' : 'light')

/** Calls back when the system switches its theme. Returns a function that stops it. */
export function onSystemChange(handle: () => void) {
  system.addEventListener('change', handle)
  return () => system.removeEventListener('change', handle)
}

export function setTheme(theme: Theme) {
  document.documentElement.dataset.theme = theme
  localStorage.setItem('theme', theme)
}
