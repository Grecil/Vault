import { Logo } from '../components/Logo'

export function MessagePage({ message, retry }: { message: string; retry?: boolean }) {
  return (
    <main className="mx-auto flex max-w-5xl flex-col gap-8 px-4 py-4 sm:px-8">
      <title>{`${message} – Vault`}</title>
      <Logo />
      <h1 className="text-title font-semibold">{message}</h1>
      <a href={retry ? '' : '/'} className="button self-start">
        {retry ? 'Try again' : 'Go to Vault'}
      </a>
    </main>
  )
}
