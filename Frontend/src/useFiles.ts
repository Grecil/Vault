import { useCallback, useEffect, useRef, useState } from 'react'
import { api, messageOf, type Account, type StoredFile } from './api'

interface Page {
  query: string
  files: StoredFile[]
  next_cursor: string
}

/**
 * The files matching a query, one page at a time. The previous list stays visible while a new
 * one loads. While busy is true nothing reloads, for example during uploads.
 */
export function useFiles(query: string, busy: boolean) {
  const [page, setPage] = useState<Page>()
  const [account, setAccount] = useState<Account>()
  const [error, setError] = useState<string>()
  const latest = useRef<Page>(undefined)
  const running = useRef<AbortController>(undefined)

  const load = useCallback(
    async (more: boolean) => {
      running.current?.abort()
      const { signal } = (running.current = new AbortController())
      const current = latest.current?.query === query ? latest.current : undefined
      const files = more && current ? [...current.files] : []
      let cursor = more && current ? current.next_cursor : ''
      // A reload brings back as many files as were visible before.
      const goal = more ? files.length + 1 : (current?.files.length ?? 0)
      try {
        const nextAccount = more ? undefined : await api<Account>('GET', '/me', undefined, signal)
        do {
          const next: Page = await api('GET', `/files?${query}&cursor=${cursor}`, undefined, signal)
          files.push(...next.files)
          cursor = next.next_cursor
        } while (cursor && files.length < goal)
        latest.current = { query, files, next_cursor: cursor }
        setPage(latest.current)
        if (nextAccount) setAccount(nextAccount)
        setError(undefined)
      } catch (error) {
        if (!signal.aborted) setError(messageOf(error))
      }
    },
    [query],
  )
  const reload = useCallback(() => load(false), [load])

  useEffect(() => {
    if (busy) return
    // Waits for a pause in typing, except for the first load.
    const timer = setTimeout(reload, latest.current ? 200 : 0)
    return () => clearTimeout(timer)
  }, [busy, reload])
  useEffect(() => () => running.current?.abort(), [])

  const stale = page?.query !== query
  return {
    account,
    error,
    reload,
    // The previous list must not stand in for one that failed to load.
    files: stale && error ? undefined : page?.files,
    stale,
    loadMore: page?.next_cursor ? () => load(true) : undefined,
  }
}
