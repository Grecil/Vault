import { SignInButton, SignUpButton, useAuth } from '@clerk/react'
import { Navigate } from 'react-router'

// Each step fills another quarter of the pixels.
const steps = ['', 'texture-dots', 'texture-checker', 'texture-grid', 'texture-solid']

export function HomePage() {
  const { isLoaded, isSignedIn } = useAuth()
  if (isLoaded && isSignedIn) return <Navigate to="/dashboard" replace />
  return (
    <main className="relative flex min-h-dvh flex-col gap-6 p-4 sm:p-8">
      <title>Vault</title>
      <div aria-hidden className="absolute end-0 bottom-0 grid grid-cols-3 bg-page [clip-path:polygon(calc(100%/3)_0,100%_0,100%_100%,0_100%,0_calc(100%/3),calc(100%/3)_calc(100%/3))] [--pixel:8px] *:size-[round(down,min(100vw,75dvh,100dvh-10rem)/3,16px)]">
        {[0, 1, 2, 1, 2, 3, 2, 3, 4].map((step, i) => (
          <div key={i} className={steps[step]} />
        ))}
      </div>
      <h1 className="relative font-pixel text-display">Vault</h1>
      <div className="relative flex flex-wrap gap-3">
        <SignUpButton mode="modal">
          <button className="button-primary">Create account</button>
        </SignUpButton>
        <SignInButton mode="modal">
          <button className="button">Sign in</button>
        </SignInButton>
      </div>
    </main>
  )
}
