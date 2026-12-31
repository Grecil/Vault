import { Logo } from '../components/Logo'

export function MessagePage({ message }: { message: string }) {
  return (
    <main className="mx-auto flex max-w-5xl flex-col gap-8 px-4 py-4 sm:px-8">
      <title>{`${message} – Vault`}</title>
      <Logo />
      <h1 className="text-title font-semibold">{message}</h1>
      <a href="/" className="button self-start">
        Go to Vault
      </a>
    </main>
  )
}
