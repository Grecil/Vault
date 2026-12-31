import { SignInButton, SignUpButton, useAuth } from '@clerk/react'
import { Navigate } from 'react-router'

const blocks = [
  ['jpg', 'bg-image', 'col-span-3 row-span-3 sm:col-span-4 sm:row-span-4'],
  ['pdf', 'bg-document', 'col-span-3 row-span-2 sm:col-span-3 sm:row-span-2'],
  ['mp4', 'bg-video', 'col-span-3 row-span-3 sm:col-span-5 sm:row-span-3'],
  ['mp3', 'bg-audio', 'col-span-3 row-span-2 sm:col-span-3 sm:row-span-2'],
  ['zip', 'bg-archive', 'col-span-6 row-span-1 sm:col-span-5 sm:row-span-1'],
]

/** The storage band at full size. */
export function HomePage() {
  const { isLoaded, isSignedIn } = useAuth()
  if (isLoaded && isSignedIn) return <Navigate to="/dashboard" replace />
  return (
    <main className="grid min-h-dvh auto-rows-fr grid-cols-6 sm:grid-cols-12">
      <title>Vault</title>
      {blocks.map(([extension, color, size]) => (
        <div key={extension} aria-hidden className={`p-4 text-display font-semibold text-on-kind sm:p-6 ${color} ${size}`}>
          {extension}
        </div>
      ))}
      <div className="col-span-6 row-span-3 flex flex-col justify-between gap-8 bg-page p-4 sm:col-span-12 sm:row-span-2 sm:flex-row sm:items-end sm:p-6">
        <h1 className="text-display font-semibold">Vault</h1>
        <div className="flex flex-wrap gap-3">
          <SignInButton mode="modal">
            <button className="button">Sign in</button>
          </SignInButton>
          <SignUpButton mode="modal">
            <button className="button-primary">Create account</button>
          </SignUpButton>
        </div>
      </div>
    </main>
  )
}
