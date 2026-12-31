import { Popover } from '@base-ui/react/popover'
import { Calendar, ChevronLeft, ChevronRight } from 'lucide-react'
import { useRef, useState, type KeyboardEvent, type RefObject } from 'react'
import { flushSync } from 'react-dom'
import { addDays, addMonths, weekStart } from '../dates'
import { formatDate } from '../format'

interface Props {
  /** A day such as 2026-01-31, or empty. */
  value: string
  min: string
  onChange: (value: string) => void
}

const formatter = (options: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat(undefined, { ...options, timeZone: 'UTC' })
const monthName = formatter({ month: 'long', year: 'numeric' })
const weekday = formatter({ weekday: 'short' })
const fullDate = formatter({ dateStyle: 'full' })
// Some browsers do not know where a week starts.
const firstDay = new Intl.Locale(monthName.resolvedOptions().locale).getWeekInfo?.().firstDay ?? 7

const item = 'outline-hidden focus:bg-ink focus:text-page'

/** A date field that opens a calendar. Place it inside a label. */
export function DatePicker({ value, min, onChange }: Props) {
  const [open, setOpen] = useState(false)
  const grid = useRef<HTMLTableElement>(null)
  return (
    <Popover.Root open={open} onOpenChange={setOpen}>
      <Popover.Trigger className="field flex items-center justify-between gap-2 font-normal">
        {value ? formatDate(`${value}T00:00`) : <span className="text-muted">None</span>}
        <Calendar size={18} aria-hidden className="shrink-0" />
      </Popover.Trigger>
      <Popover.Portal>
        <Popover.Positioner align="start" sideOffset={4}>
          <Popover.Popup
            aria-label="Choose a date"
            className="raised relative p-1 outline-none"
            initialFocus={() => focusable(grid)}
            // One highlight for pointer and keyboard, as in a menu.
            onPointerMove={(e) => (e.target as Element).closest('button')?.focus()}
          >
            <Month
              grid={grid}
              value={value}
              min={min}
              onPick={(date) => {
                onChange(date)
                setOpen(false)
              }}
            />
          </Popover.Popup>
        </Popover.Positioner>
      </Popover.Portal>
    </Popover.Root>
  )
}

const focusable = (grid: RefObject<HTMLTableElement | null>) => grid.current!.querySelector<HTMLElement>('[tabindex="0"]')

function Month({ grid, value, min, onPick }: Omit<Props, 'onChange'> & { grid: RefObject<HTMLTableElement | null>; onPick: (date: string) => void }) {
  const [active, setActive] = useState(value > min ? value : min)
  const [month, setMonth] = useState(active.slice(0, 7))
  const start = weekStart(`${month}-01`, firstDay)

  function show(date: string) {
    const next = date > min ? date : min
    setActive(next)
    setMonth(next.slice(0, 7))
  }

  function move(event: KeyboardEvent) {
    const next = {
      ArrowLeft: () => addDays(active, -1),
      ArrowRight: () => addDays(active, 1),
      ArrowUp: () => addDays(active, -7),
      ArrowDown: () => addDays(active, 7),
      Home: () => weekStart(active, firstDay),
      End: () => addDays(weekStart(active, firstDay), 6),
      PageUp: () => addMonths(active, event.shiftKey ? -12 : -1),
      PageDown: () => addMonths(active, event.shiftKey ? 12 : 1),
    }[event.key]
    if (!next) return
    event.preventDefault()
    flushSync(() => show(next()))
    focusable(grid)?.focus()
  }

  return (
    <div className="menu-list">
      <div className="flex items-center">
        <button
          type="button"
          className={`icon-button aria-disabled:opacity-50 ${item}`}
          aria-label="Previous month"
          aria-disabled={month <= min.slice(0, 7)}
          onClick={() => show(addMonths(`${month}-01`, -1))}
        >
          <ChevronLeft size={18} />
        </button>
        <span role="status" className="flex-1 text-center font-semibold">
          {monthName.format(new Date(month))}
        </span>
        <button type="button" className={`icon-button ${item}`} aria-label="Next month" onClick={() => show(addMonths(`${month}-01`, 1))}>
          <ChevronRight size={18} />
        </button>
      </div>
      <table ref={grid} role="grid" aria-label={monthName.format(new Date(month))} className="tabular-nums" onKeyDown={move}>
        <thead>
          <tr>
            {Array.from({ length: 7 }, (_, i) => (
              <th key={i} scope="col" className="py-1 text-meta font-normal text-muted">
                {weekday.format(new Date(addDays(start, i)))}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {Array.from({ length: 6 }, (_, week) => (
            <tr key={week}>
              {Array.from({ length: 7 }, (_, i) => addDays(start, week * 7 + i)).map((date) => (
                <td key={date} role="gridcell" aria-selected={date === value} className="p-0">
                  <button
                    type="button"
                    className={`size-10 disabled:cursor-default disabled:opacity-50 ${item} ${date.startsWith(month) ? '' : 'text-muted'} ${date === value ? 'border border-ink font-semibold' : ''}`}
                    aria-label={fullDate.format(new Date(date))}
                    tabIndex={date === active ? 0 : -1}
                    disabled={date < min}
                    onFocus={() => setActive(date)}
                    onClick={() => onPick(date)}
                  >
                    {Number(date.slice(8))}
                  </button>
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
      <button type="button" className={`flex min-h-10 w-full items-center px-3 ${item} ${value ? '' : 'font-semibold'}`} onClick={() => onPick('')}>
        None
      </button>
    </div>
  )
}
