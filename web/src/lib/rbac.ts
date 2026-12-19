import { redirect } from '@tanstack/react-router'
import { useAuthStore } from '@/stores/auth-store'
import { type User, type UserRole } from './api-types'

export const ROLE_LABELS: Record<UserRole, string> = {
  MAHASISWA: 'Mahasiswa',
  ORGANISASI: 'Organisasi',
  TU: 'TU',
  KALAB: 'Pengurus Lab',
  OB: 'OB',
  ADMIN: 'Admin',
}

export const ACCESS = {
  createBooking: ['MAHASISWA', 'ORGANISASI'],
  viewBookings: ['MAHASISWA', 'ORGANISASI', 'TU', 'KALAB', 'ADMIN'],
  approveBookings: ['TU', 'KALAB', 'ADMIN'],
  manageRooms: ['TU', 'KALAB', 'ADMIN'],
  manageSchedules: ['TU', 'KALAB', 'ADMIN'],
  verifyCheckouts: ['TU', 'KALAB', 'OB', 'ADMIN'],
  viewRoomBoard: ['TU', 'KALAB', 'OB', 'ADMIN'],
  manageImports: ['TU', 'ADMIN'],
  manageStudents: ['TU', 'ADMIN'],
  manageUsers: ['ADMIN'],
  viewAudit: ['ADMIN'],
  managePolicies: ['ADMIN'],
  updateReportStatus: ['TU', 'KALAB', 'ADMIN'],
} as const satisfies Record<string, readonly UserRole[]>

export function hasRole(
  user: Pick<User, 'role'> | null,
  roles: readonly UserRole[]
): boolean {
  return !!user && roles.includes(user.role)
}

export function requireRole(roles: readonly UserRole[]) {
  if (!hasRole(useAuthStore.getState().auth.user, roles)) {
    throw redirect({ to: '/403' })
  }
}

export function useHasRole(roles: readonly UserRole[]): boolean {
  return useAuthStore((state) => hasRole(state.auth.user, roles))
}
