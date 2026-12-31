import { ClerkProvider } from '@clerk/react'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { createBrowserRouter, RouterProvider } from 'react-router'
import { Toaster } from 'sonner'
import './index.css'
import { HomePage } from './pages/HomePage'
import { MessagePage } from './pages/MessagePage'
import { SharePage } from './pages/SharePage'
import { loadTheme } from './theme'

loadTheme()

const router = createBrowserRouter([
  {
    hydrateFallbackElement: <></>,
    errorElement: <MessagePage message="This page stopped working" retry />,
    children: [
      { path: '/', element: <HomePage /> },
      { path: '/dashboard', lazy: async () => ({ Component: (await import('./pages/FilesPage')).FilesPage }) },
      { path: '/s/:id', element: <SharePage /> },
      { path: '*', element: <MessagePage message="Page not found" /> },
    ],
  },
])

const color = (name: string) => `var(--color-${name})`

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <ClerkProvider
      publishableKey={import.meta.env.VITE_CLERK_PUBLISHABLE_KEY}
      afterSignOutUrl="/"
      signInFallbackRedirectUrl="/dashboard"
      signUpFallbackRedirectUrl="/dashboard"
      appearance={{
        variables: {
          colorPrimary: color('ink'),
          colorPrimaryForeground: color('page'),
          colorBackground: color('page'),
          colorForeground: color('ink'),
          colorMutedForeground: color('muted'),
          colorNeutral: color('ink'),
          colorInput: color('page'),
          colorInputForeground: color('ink'),
          colorDanger: color('danger'),
          fontFamily: 'inherit',
          borderRadius: '8px',
        },
      }}
    >
      <RouterProvider router={router} />
      <Toaster
        position="bottom-center"
        toastOptions={{
          duration: 8000,
          style: { background: color('ink'), color: color('page'), border: 0, fontFamily: 'inherit' },
          actionButtonStyle: { background: color('page'), color: color('ink') },
        }}
      />
    </ClerkProvider>
  </StrictMode>,
)
