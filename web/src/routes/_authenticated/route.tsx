import { createFileRoute, redirect } from '@tanstack/react-router'
import { useAuthStore } from '@/stores/auth-store'
import { ensureSession, passwordChangeRedirect } from '@/lib/session'
import { AuthenticatedGate } from '@/components/layout/authenticated-gate'

export const Route = createFileRoute('/_authenticated')({
  beforeLoad: async ({ location }) => {
    const isHome = location.pathname === '/'
    let signedIn: boolean
    try {
      signedIn = await ensureSession()
    } catch (error) {
      if (!isHome) throw error
      signedIn = false
    }
    if (!signedIn) {
      if (isHome) return { guest: true }
      throw redirect({
        to: '/sign-in',
        search: { redirect: location.href },
      })
    }
    const to = passwordChangeRedirect(
      useAuthStore.getState().auth.user,
      location.pathname
    )
    if (to) throw redirect({ to, search: { redirect: location.href } })
    return { guest: false }
  },
  component: AuthenticatedGate,
})
