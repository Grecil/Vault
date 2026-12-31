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
      localization={{ signIn: { start: { subtitle: '' } }, signUp: { start: { subtitle: '' } } }}
      appearance={{
        cssLayerName: 'clerk', // declared in index.css, before the utilities
        elements: {
          modalBackdrop: 'bg-shade',
          modalContent: 'outline-none',
          modalCloseButton: 'icon-button rounded-none shadow-none',
          cardBox: 'raised overflow-visible rounded-none shadow-none',
          card: 'm-0 border-0 bg-transparent shadow-none',
          footer: 'border-0 bg-transparent bg-none',
          formButtonPrimary: 'button-primary shadow-none after:hidden',
          socialButtonsBlockButton: 'button text-ink shadow-none',
          socialButtonsBlockButtonText: 'text-inherit',
          formFieldInput: 'field shadow-none',
          otpCodeFieldInput: 'border border-line [background:var(--fill)] shadow-none',
          userButtonPopoverCard: 'raised overflow-visible rounded-none shadow-none outline-none',
          userButtonPopoverActionButton: 'text-ink outline-none hover:bg-ink hover:text-page focus-visible:bg-ink focus-visible:text-page',
          userButtonPopoverActionButtonIcon: 'text-inherit opacity-100',
          userButtonPopoverMain: 'bg-transparent',
          userButtonPopoverFooter: 'bg-transparent bg-none',
          navbar: 'bg-transparent bg-none',
          navbarButton: 'text-ink',
          scrollBox: 'bg-transparent',
        },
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
          borderRadius: '0px',
        },
      }}
    >
      <RouterProvider router={router} />
      <Toaster
        position="bottom-center"
        expand
        gap={20}
        toastOptions={{
          duration: 8000,
          unstyled: true,
          // The library's own rules are outside of any layer, so overriding them takes "!".
          classNames: {
            toast:
              'raised! after:size-auto! flex w-full items-center gap-2 py-2 ps-4 pe-2 font-sans! outline-offset-2 focus-visible:shadow-none! focus-visible:outline-2! focus-visible:outline-ink!',
            error: '*:data-content:text-danger',
            icon: 'hidden',
            content: 'min-w-0 flex-1 py-2 font-semibold',
            actionButton: 'button',
            closeButton: 'icon-button order-last *:size-4.5',
          },
        }}
      />
    </ClerkProvider>
  </StrictMode>,
)
