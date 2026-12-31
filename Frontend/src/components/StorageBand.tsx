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
      <div aria-hidden className="isolate flex gap-2 overflow-hidden border border-line p-2">
        {shown.map((kind) => (
          <div
            key={kind}
            className={`h-11 shrink-0 ${kinds[kind].texture}`}
            // Whole pixels of the texture only.
            style={{ width: `calc(round((100% - 4rem) * ${sizes.get(kind)! / total}, 8px) + 4px)` }}
          />
        ))}
        {/* Free space is a hole up to the border: its shadow paints the band behind the kinds. */}
        <div className="-z-1 -my-2 -me-2 h-15 flex-1 shadow-[0_0_0_100vmax_var(--color-page)]" />
      </div>
      <div className="flex min-h-5 flex-wrap items-center gap-x-4 gap-y-1 text-meta text-muted">
        {account && (
          <>
            <span className="font-semibold text-ink">
              {formatSize(account.storage_used)} of {formatSize(account.storage_quota)}
            </span>
            {shown.map((kind) => (
              <span key={kind} className="flex items-center gap-1.5">
                <span aria-hidden className={`size-3.5 [--pixel:2px] ${kinds[kind].texture}`} />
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
