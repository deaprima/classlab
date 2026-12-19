import {
  Bell,
  CalendarClock,
  CalendarDays,
  ClipboardCheck,
  DoorOpen,
  FileClock,
  History,
  LayoutGrid,
  ScrollText,
  ShieldCheck,
  SlidersHorizontal,
  TriangleAlert,
  Users,
} from 'lucide-react'
import { type UserRole } from '@/lib/api-types'
import { type NavItem } from '../types'

type MenuItem = Omit<NavItem, 'items' | 'roles'> & { url?: string }

const REQUESTER_MENU: MenuItem[] = [
  { title: 'Dashboard', url: '/', icon: LayoutGrid },
  { title: 'Jadwal Ruang', url: '/schedule', icon: CalendarDays },
  { title: 'Pengajuan Saya', url: '/bookings', icon: FileClock },
  { title: 'Riwayat', url: '/history', icon: History },
  { title: 'Lapor Kerusakan', url: '/reports', icon: TriangleAlert },
]

const MENUS: Record<UserRole, MenuItem[]> = {
  MAHASISWA: REQUESTER_MENU,
  ORGANISASI: REQUESTER_MENU,
  TU: [
    { title: 'Beranda', url: '/', icon: LayoutGrid },
    { title: 'Approval', url: '/approvals', icon: ClipboardCheck },
    { title: 'Ruang', url: '/admin/rooms', icon: DoorOpen },
    { title: 'Jadwal', url: '/admin/schedules', icon: CalendarDays },
    { title: 'Verifikasi', url: '/verify', icon: ShieldCheck },
    { title: 'Laporan', url: '/reports', icon: TriangleAlert },
    { title: 'Mahasiswa', url: '/manage/students', icon: Users },
  ],
  KALAB: [
    { title: 'Beranda', url: '/', icon: LayoutGrid },
    { title: 'Approval Lab', url: '/approvals', icon: ClipboardCheck },
    { title: 'Ruang', url: '/admin/rooms', icon: DoorOpen },
    { title: 'Jadwal', url: '/admin/schedules', icon: CalendarDays },
    { title: 'Papan Ruang', url: '/today', icon: CalendarClock },
    { title: 'Laporan', url: '/reports', icon: TriangleAlert },
  ],
  OB: [
    { title: 'Beranda', url: '/', icon: LayoutGrid },
    { title: 'Papan Ruang', url: '/today', icon: CalendarClock },
    { title: 'Verifikasi', url: '/verify', icon: ShieldCheck },
    { title: 'Laporan', url: '/reports', icon: TriangleAlert },
    { title: 'Notifikasi', url: '/notifications', icon: Bell },
  ],
  ADMIN: [
    { title: 'Beranda', url: '/', icon: LayoutGrid },
    { title: 'Approval', url: '/approvals', icon: ClipboardCheck },
    { title: 'Ruang', url: '/admin/rooms', icon: DoorOpen },
    { title: 'Jadwal', url: '/admin/schedules', icon: CalendarDays },
    { title: 'Pengguna', url: '/admin/users', icon: Users },
    {
      title: 'Kebijakan Ruang',
      url: '/admin/room-types',
      icon: SlidersHorizontal,
    },
    { title: 'Audit Log', url: '/admin/audit', icon: ScrollText },
  ],
}

export function plannedMenuForRole(role: UserRole): readonly MenuItem[] {
  return MENUS[role]
}

export function navGroupsForRole(
  role: UserRole | undefined
): { title: string; items: NavItem[] }[] {
  if (!role) return []
  const items = MENUS[role].filter(
    (item): item is MenuItem & { url: string } => !!item.url
  )
  return [{ title: 'Menu', items }]
}
