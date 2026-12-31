import { Moon, Sun } from 'lucide-react'
import { useEffect, useState } from 'react'
import { currentTheme, onSystemChange, setTheme } from '../theme'

export function ThemeButton() {
  const [theme, setShown] = useState(currentTheme)
  useEffect(() => onSystemChange(() => setShown(currentTheme())), [])
  const other = theme === 'dark' ? 'light' : 'dark'
  return (
    <button
      className="icon-button"
      aria-label={`Use ${other} theme`}
      onClick={() => {
        setTheme(other)
        setShown(other)
      }}
    >
      {theme === 'dark' ? <Sun size={18} /> : <Moon size={18} />}
    </button>
  )
}
