import { Link } from 'react-router'

export function Logo() {
  return (
    <Link to="/" className="flex shrink-0 items-center gap-2.5 rounded-md text-title font-semibold">
      <img src="/vault.svg" alt="" className="size-7" />
      Vault
    </Link>
  )
}
