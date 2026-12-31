import { Menu } from '@base-ui/react/menu'
import { EllipsisVertical, Link2 } from 'lucide-react'
import type { StoredFile } from '../api'
import { formatDate, formatSize } from '../format'
import { FileMark } from './FileMark'

export interface Action {
  label: string
  run: () => void
  danger?: boolean
}

interface Props {
  file: StoredFile
  selected: boolean
  onSelect: (selected: boolean) => void
  onOpen?: () => void
  actions: Action[]
}

const trashDays = 30

export function FileRow({ file, selected, onSelect, onOpen, actions }: Props) {
  const date = file.deleted_at
    ? `Deletes ${formatDate(new Date(file.deleted_at).getTime() + trashDays * 24 * 60 * 60 * 1000)}`
    : formatDate(file.uploaded_at)
  return (
    <li
      className={`-mx-2 flex min-h-14 items-center gap-3 rounded-md px-2 has-[button:hover]:bg-surface sm:gap-4 ${selected ? 'bg-surface' : ''}`}
    >
      <label className="-m-2 flex shrink-0 p-3">
        <input type="checkbox" className="size-4" aria-label={`Select ${file.name}`} checked={selected} onChange={(e) => onSelect(e.target.checked)} />
      </label>
      <FileMark name={file.name} mimeType={file.mime_type} className="size-10 rounded-sm text-meta" />
      <div className="min-w-0 flex-1 py-1.5">
        {onOpen ? (
          <button className="block max-w-full truncate rounded-sm font-medium hover:underline" title={file.name} onClick={onOpen}>
            {file.name}
          </button>
        ) : (
          <div className="truncate font-medium" title={file.name}>
            {file.name}
          </div>
        )}
        <div className="truncate text-meta text-muted tabular-nums sm:hidden">
          {formatSize(file.size)}, {date}
        </div>
        {file.folder && <div className="truncate text-meta text-muted">{file.folder}</div>}
      </div>
      {file.share && !file.deleted_at && <Link2 size={18} role="img" aria-label="Shared" className="shrink-0 text-muted" />}
      <span className="hidden w-20 shrink-0 text-end text-muted tabular-nums sm:block">{formatSize(file.size)}</span>
      <time
        dateTime={file.deleted_at ?? file.uploaded_at}
        className={`hidden shrink-0 text-end text-muted tabular-nums sm:block ${file.deleted_at ? 'w-40' : 'w-28'}`}
      >
        {date}
      </time>
      <Menu.Root>
        <Menu.Trigger className="icon-button" aria-label={`Actions for ${file.name}`}>
          <EllipsisVertical size={18} />
        </Menu.Trigger>
        <Menu.Portal>
          <Menu.Positioner align="end" sideOffset={4}>
            <Menu.Popup className="min-w-44 rounded-md border border-transparent bg-page p-1 shadow-overlay outline-none">
              {actions.map((action) => (
                <Menu.Item
                  key={action.label}
                  onClick={action.run}
                  className={`flex min-h-10 cursor-pointer items-center rounded-sm px-3 outline-hidden data-highlighted:bg-ink data-highlighted:text-page ${action.danger ? 'text-danger' : ''}`}
                >
                  {action.label}
                </Menu.Item>
              ))}
            </Menu.Popup>
          </Menu.Positioner>
        </Menu.Portal>
      </Menu.Root>
    </li>
  )
}
