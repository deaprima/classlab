import { ACCESS, useHasRole } from '@/lib/rbac'
import { Bookings } from '@/features/bookings'
import { MyBookings } from './my-bookings-page'

export function BookingsEntry() {
  const requester = useHasRole(ACCESS.createBooking)
  return requester ? <MyBookings /> : <Bookings />
}
