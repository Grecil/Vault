import { Link } from 'react-router'

export function Logo() {
  return (
    <Link to="/" className="flex shrink-0 items-center gap-3 font-pixel text-logo">
      <img src="/vault.svg" alt="" className="size-8" />
      Vault
    </Link>
  )
}
