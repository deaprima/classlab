import { getRouteApi } from '@tanstack/react-router'
import { Landing } from '@/features/landing'
import { AuthenticatedLayout } from './authenticated-layout'

const route = getRouteApi('/_authenticated')

export function AuthenticatedGate() {
  const { guest } = route.useRouteContext()
  return guest ? <Landing /> : <AuthenticatedLayout />
}
