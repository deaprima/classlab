import { z } from 'zod'
import { createFileRoute } from '@tanstack/react-router'
import { ACCESS, requireRole } from '@/lib/rbac'
import { CheckInPage } from '@/features/attendance/pages'

const searchSchema = z.object({
  room: z.string().optional().catch(undefined),
  t: z.string().optional().catch(undefined),
})

export const Route = createFileRoute('/_authenticated/check-in')({
  validateSearch: searchSchema,
  beforeLoad: () => requireRole(ACCESS.createBooking),
  component: CheckInPage,
})
