import { Autocomplete } from '@base-ui/react/autocomplete'
import { useState, type FormEvent } from 'react'
import { api, messageOf, type StoredFile } from '../api'
import { Modal } from './Modal'

interface Props {
  files: StoredFile[]
  folders: string[]
  onDone: () => void
  onClose: () => void
}

/** Renames and moves one file, or moves several. */
export function EditDialog({ files, folders, onDone, onClose }: Props) {
  const single = files.length === 1 ? files[0] : undefined
  const [name, setName] = useState(single?.name ?? '')
  const [current] = useState(files.every((f) => f.folder === files[0].folder) ? files[0].folder : '')
  const [folder, setFolder] = useState(current)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  async function save(event: FormEvent) {
    event.preventDefault()
    setBusy(true)
    try {
      for (const file of files) await api('PATCH', `/files/${file.id}`, single ? { name, folder } : { folder })
      onDone()
      onClose()
    } catch (error) {
      setError(messageOf(error))
      setBusy(false)
    }
  }

  return (
    <Modal title={single ? 'Rename or move' : `Move ${files.length} files`} onClose={onClose}>
      <form onSubmit={save} className="flex flex-col gap-4">
        {single && (
          <label className="flex flex-col gap-1.5 font-semibold">
            Name
            <input autoFocus className="field font-normal" value={name} maxLength={255} required onChange={(e) => setName(e.target.value)} />
          </label>
        )}
        <label className="flex flex-col gap-1.5 font-semibold">
          Folder
          {/* Lists every folder until something is typed. */}
          <Autocomplete.Root items={folders} mode={folder === current ? 'none' : 'list'} value={folder} onValueChange={setFolder} openOnInputClick>
            <Autocomplete.Input className="field font-normal" maxLength={100} placeholder="None" />
            <Autocomplete.Portal>
              <Autocomplete.Positioner align="start" sideOffset={4}>
                <Autocomplete.Popup className="raised relative min-w-(--anchor-width) p-1 outline-none data-empty:hidden">
                  <Autocomplete.List className="menu-list max-w-(--anchor-width)">
                    {(name: string) => (
                      <Autocomplete.Item key={name} value={name} className={`menu-item py-2 wrap-anywhere ${name === folder ? 'font-semibold' : ''}`}>
                        {name}
                      </Autocomplete.Item>
                    )}
                  </Autocomplete.List>
                </Autocomplete.Popup>
              </Autocomplete.Positioner>
            </Autocomplete.Portal>
          </Autocomplete.Root>
        </label>
        <p role="alert" className="text-danger empty:hidden">
          {error}
        </p>
        <button className="button-primary self-end" disabled={busy}>
          Save
        </button>
      </form>
    </Modal>
  )
}
