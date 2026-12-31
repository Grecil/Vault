import type { Account } from '../api'
import { formatSize, kindOf, kinds, type Kind } from '../format'

/** The quota as one band, divided by the kinds of files that fill it. */
export function StorageBand({ account }: { account?: Account }) {
  const sizes = new Map<Kind, number>()
  for (const [mimeType, size] of Object.entries(account?.usage ?? {})) {
    const kind = kindOf(mimeType)
    sizes.set(kind, (sizes.get(kind) ?? 0) + size)
  }
  const shown = (Object.keys(kinds) as Kind[]).filter((kind) => sizes.get(kind))
  // An account over its quota still fills exactly one band.
  const total = Math.max(account?.storage_quota ?? 1, account?.storage_used ?? 0)

  return (
    <section aria-label="Storage" className="flex flex-col gap-3">
      <div aria-hidden className="flex h-14 overflow-hidden rounded-md bg-surface">
        {shown.map((kind) => (
          <div key={kind} className={`min-w-1 ${kinds[kind].color}`} style={{ width: `${(sizes.get(kind)! / total) * 100}%` }} />
        ))}
      </div>
      <div className="flex min-h-5 flex-wrap items-center gap-x-5 gap-y-1 text-meta text-muted tabular-nums">
        {account && (
          <>
            <span className="font-medium text-ink">
              {formatSize(account.storage_used)} of {formatSize(account.storage_quota)}
            </span>
            {shown.map((kind) => (
              <span key={kind} className="flex items-center gap-1.5">
                <span aria-hidden className={`size-2.5 rounded-[2px] ${kinds[kind].color}`} />
                {kinds[kind].label} {formatSize(sizes.get(kind)!)}
              </span>
            ))}
            {account.storage_saved > 0 && <span className="sm:ms-auto">{formatSize(account.storage_saved)} saved on duplicates</span>}
          </>
        )}
      </div>
    </section>
  )
}
