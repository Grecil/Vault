import { useAuth, UserButton } from '@clerk/react'
import { Upload, X } from 'lucide-react'
import { useRef, useState } from 'react'
import { Link, Navigate, useSearchParams } from 'react-router'
import { toast } from 'sonner'
import { api, showError, type Share, type StoredFile } from '../api'
import { ConfirmDialog } from '../components/ConfirmDialog'
import { EditDialog } from '../components/EditDialog'
import { FileRow, type Action } from '../components/FileRow'
import { Logo } from '../components/Logo'
import { PreviewDialog } from '../components/PreviewDialog'
import { ShareDialog } from '../components/ShareDialog'
import { StorageBand } from '../components/StorageBand'
import { ThemeButton } from '../components/ThemeButton'
import { UploadPanel } from '../components/UploadPanel'
import { canPreview } from '../format'
import { useDrop } from '../useDrop'
import { useFiles } from '../useFiles'
import { useUploads } from '../useUploads'

const views = [
  ['', 'Files'],
  ['shared', 'Shared'],
  ['trash', 'Trash'],
]

const sorts = [
  ['date-desc', 'Newest'],
  ['date-asc', 'Oldest'],
  ['name-asc', 'Name A–Z'],
  ['name-desc', 'Name Z–A'],
  ['size-desc', 'Largest'],
  ['size-asc', 'Smallest'],
]

type Open = { dialog: 'preview' | 'edit' | 'share' | 'delete'; files: StoredFile[] } | { dialog: 'empty' }

const count = (n: number) => (n === 1 ? '1 file' : `${n} files`)

export function FilesPage() {
  const { isLoaded, isSignedIn } = useAuth()
  if (!isLoaded) return null
  return isSignedIn ? <Files /> : <Navigate to="/" replace />
}

function Files() {
  const [params, setParams] = useSearchParams()
  const [view, search, folder] = ['view', 'search', 'folder'].map((key) => params.get(key) ?? '')
  const sort = params.get('sort') ?? 'date-desc'
  const [by, order] = sort.split('-')
  const query = new URLSearchParams({ view, search, folder, sort: by, order }).toString()

  const [maxSize, setMaxSize] = useState(Infinity)
  const uploads = useUploads(maxSize)
  const { account, files, stale, error, reload, loadMore } = useFiles(query, uploads.active)
  if (account && account.max_file_size !== maxSize) setMaxSize(account.max_file_size)

  const [selection, setSelection] = useState<Set<string>>(new Set())
  const [open, setOpen] = useState<Open>()
  const picker = useRef<HTMLInputElement>(null)
  const list = useRef<HTMLUListElement>(null)

  const trash = view === 'trash'
  const upload = (chosen: File[]) => uploads.add(chosen, trash ? '' : folder)
  const dragging = useDrop(upload)
  const selected = files?.filter((file) => selection.has(file.id)) ?? []

  function set(key: string, value: string) {
    setSelection(new Set())
    setParams(
      (current) => {
        if (value) current.set(key, value)
        else current.delete(key)
        return current
      },
      { replace: true },
    )
  }

  /** Runs one request per file, then shows what is left. */
  async function each(targets: StoredFile[], method: string, path: (id: string) => string): Promise<boolean> {
    let ok = true
    try {
      for (const file of targets) await api(method, path(file.id))
    } catch (error) {
      showError(error)
      ok = false
    }
    setSelection(new Set())
    await reload()
    // The focused button may be gone together with its row.
    if (document.activeElement === document.body) list.current?.focus()
    return ok
  }

  const restore = (targets: StoredFile[]) => each(targets, 'POST', (id) => `/trash/${id}/restore`)

  async function moveToTrash(targets: StoredFile[]) {
    if (await each(targets, 'DELETE', (id) => `/files/${id}`)) {
      toast(`${count(targets.length)} moved to trash`, { action: { label: 'Undo', onClick: () => restore(targets) } })
    }
  }

  async function download(file: StoredFile) {
    try {
      location.assign((await api<{ url: string }>('GET', `/files/${file.id}/download`)).url)
    } catch (error) {
      showError(error)
    }
  }

  function actionsFor(file: StoredFile): Action[] {
    if (trash) {
      return [
        { label: 'Restore', run: () => restore([file]) },
        { label: 'Delete forever', run: () => setOpen({ dialog: 'delete', files: [file] }), danger: true },
      ]
    }
    return [
      { label: 'Download', run: () => download(file) },
      { label: 'Share', run: () => setOpen({ dialog: 'share', files: [file] }) },
      { label: 'Rename or move', run: () => setOpen({ dialog: 'edit', files: [file] }) },
      { label: 'Delete', run: () => moveToTrash([file]) },
    ]
  }

  /** Copies a link to each file. Files that already have one keep it, with its settings. */
  async function shareAll(targets: StoredFile[]) {
    try {
      const links: string[] = []
      for (const file of targets) {
        const share = file.share ?? (await api<Share>('PUT', `/files/${file.id}/share`, {}))
        links.push(`${file.name}: ${location.origin}/s/${share.id}`)
      }
      await navigator.clipboard.writeText(links.join('\n')).then(
        () => toast(`${links.length} links copied`),
        () => showError('Links created, but not copied. Copy each one from its Share menu.'),
      )
    } catch (error) {
      showError(error)
    }
    reload()
  }

  const close = () => setOpen(undefined)
  const title = views.find(([value]) => value === view)?.[1] ?? 'Files'
  const filtered = search || folder
  const empty = filtered ? 'No matching files' : trash ? 'Trash is empty' : view === 'shared' ? 'No shared files' : 'No files'

  return (
    <div className="mx-auto flex max-w-5xl flex-col gap-8 px-4 pt-4 pb-28 sm:px-8">
      <title>{`${title} – Vault`}</title>
      <header className="flex flex-wrap items-center gap-x-3 gap-y-4">
        <Logo />
        <input
          type="search"
          aria-label="Search files"
          placeholder="Search"
          className="field order-last basis-full sm:order-none sm:mx-6 sm:flex-1 sm:basis-0"
          value={search}
          onChange={(e) => set('search', e.target.value)}
        />
        <div className="ms-auto flex items-center gap-2 sm:ms-0">
          <ThemeButton />
          <UserButton />
          <button className="button-primary px-3 sm:ms-2 sm:px-4" onClick={() => picker.current?.click()}>
            <Upload size={18} aria-hidden />
            Upload
          </button>
        </div>
        <input
          ref={picker}
          type="file"
          multiple
          hidden
          onChange={(e) => {
            upload([...(e.target.files ?? [])])
            e.target.value = '' // choosing the same file again must fire another change
          }}
        />
      </header>

      <main className="flex flex-col gap-8">
        <h1 className="sr-only">{title}</h1>
        <StorageBand account={account} />

        <div className="flex flex-col gap-3">
          <div className="flex min-h-10 flex-wrap items-center gap-3">
            {selected.length > 0 ? (
              <>
                <div className="-ms-2.5 flex basis-full items-center gap-1 sm:me-auto sm:basis-auto">
                  <button className="icon-button" aria-label="Clear selection" onClick={() => setSelection(new Set())}>
                    <X size={18} />
                  </button>
                  <span role="status" className="font-medium tabular-nums">
                    {count(selected.length)} selected
                  </span>
                </div>
                {selected.length < files!.length && (
                  <button className="button" onClick={() => setSelection(new Set(files!.map((file) => file.id)))}>
                    Select all
                  </button>
                )}
                {trash ? (
                  <>
                    <button className="button" onClick={() => restore(selected)}>
                      Restore
                    </button>
                    <button className="button text-danger" onClick={() => setOpen({ dialog: 'delete', files: selected })}>
                      Delete forever
                    </button>
                  </>
                ) : (
                  <>
                    <button className="button" onClick={() => (selected.length > 1 ? shareAll(selected) : setOpen({ dialog: 'share', files: selected }))}>
                      Share
                    </button>
                    <button className="button" onClick={() => setOpen({ dialog: 'edit', files: selected })}>
                      Move
                    </button>
                    <button className="button" onClick={() => moveToTrash(selected)}>
                      Delete
                    </button>
                  </>
                )}
              </>
            ) : (
              <>
                <nav aria-label="Views" className="-ms-3 flex basis-full sm:me-auto sm:basis-auto">
                  {views.map(([value, label]) => (
                    <Link
                      key={value}
                      to={{ search: value && `view=${value}` }}
                      aria-current={value === view ? 'page' : undefined}
                      className="flex min-h-10 items-center rounded-md px-3 text-muted hover:text-ink aria-[current]:font-semibold aria-[current]:text-ink"
                    >
                      {label}
                    </Link>
                  ))}
                </nav>
                {trash ? (
                  files?.length !== 0 && (
                    <button className="button" onClick={() => setOpen({ dialog: 'empty' })}>
                      Empty trash
                    </button>
                  )
                ) : (
                  <>
                    {(folder || !!account?.folders.length) && (
                      <select aria-label="Folder" className="field flex-1 sm:max-w-44 sm:flex-none" value={folder} onChange={(e) => set('folder', e.target.value)}>
                        <option value="">All folders</option>
                        {[...new Set([...(account?.folders ?? []), ...(folder ? [folder] : [])])].map((name) => (
                          <option key={name}>{name}</option>
                        ))}
                      </select>
                    )}
                    <select aria-label="Sort" className="field flex-1 sm:w-auto sm:flex-none" value={sort} onChange={(e) => set('sort', e.target.value)}>
                      {sorts.map(([value, label]) => (
                        <option key={value} value={value}>
                          {label}
                        </option>
                      ))}
                    </select>
                  </>
                )}
              </>
            )}
          </div>

          {error && (
            <div role="alert" className="flex flex-wrap items-center gap-3">
              <span className="text-danger">{error}</span>
              <button className="button" onClick={reload}>
                Try again
              </button>
            </div>
          )}
          <ul aria-label="Files" ref={list} tabIndex={-1} aria-busy={stale} className={`outline-none ${stale && !error ? 'opacity-60' : ''}`}>
            {files?.map((file) => (
              <FileRow
                key={file.id}
                file={file}
                selected={selection.has(file.id)}
                onSelect={(on) =>
                  setSelection((current) => {
                    const next = new Set(current)
                    if (on) next.add(file.id)
                    else next.delete(file.id)
                    return next
                  })
                }
                onOpen={trash ? undefined : () => (canPreview(file.mime_type) ? setOpen({ dialog: 'preview', files: [file] }) : download(file))}
                actions={actionsFor(file)}
              />
            ))}
          </ul>
          <p role="status" className="text-muted empty:hidden">
            {files?.length === 0 && !stale && !error ? empty : ''}
          </p>
          {loadMore && !stale && (
            <button className="button self-start" onClick={loadMore}>
              Show more
            </button>
          )}
        </div>
      </main>

      {dragging && (
        <div className="pointer-events-none fixed inset-3 z-20 flex items-center justify-center rounded-lg border-2 border-dashed border-ink bg-page/90 text-title font-semibold">
          {folder && !trash ? `Upload to ${folder}` : 'Upload'}
        </div>
      )}
      <UploadPanel {...uploads} />

      {open?.dialog === 'preview' && <PreviewDialog file={open.files[0]} onDownload={() => download(open.files[0])} onClose={close} />}
      {open?.dialog === 'share' && <ShareDialog file={open.files[0]} onChange={reload} onClose={close} />}
      {open?.dialog === 'edit' && (
        <EditDialog
          files={open.files}
          folders={account?.folders ?? []}
          onDone={() => {
            setSelection(new Set())
            reload()
          }}
          onClose={close}
        />
      )}
      {open?.dialog === 'delete' && (
        <ConfirmDialog
          title={`Delete ${open.files.length === 1 ? open.files[0].name : count(open.files.length)} forever`}
          detail="This cannot be undone."
          action="Delete forever"
          onConfirm={async () => void (await each(open.files, 'DELETE', (id) => `/trash/${id}`))}
          onClose={close}
        />
      )}
      {open?.dialog === 'empty' && (
        <ConfirmDialog
          title="Empty trash"
          detail="Every file in the trash will be deleted. This cannot be undone."
          action="Empty trash"
          onConfirm={async () => {
            await api('DELETE', '/trash').catch(showError)
            await reload()
          }}
          onClose={close}
        />
      )}
    </div>
  )
}
