import { useQuery } from '@tanstack/react-query'
import { useAuthStore } from '@/stores/auth-store'
import { api } from '@/lib/api-client'
import { type RoomType, type RoomTypeListResponse } from '@/lib/api-types'
import { queryKeys } from '@/lib/query-keys'
import { ROOM_TYPES } from '@/features/rooms/labels'

export function useRoomTypes() {
  return useQuery({
    queryKey: queryKeys.roomTypes.all,
    queryFn: async () =>
      (await api.get<RoomTypeListResponse>('/room-types')).data.data,
    staleTime: Infinity,
  })
}

export function useManagedTypes(): RoomType[] {
  const role = useAuthStore((s) => s.auth.user?.role)
  const policies = useRoomTypes()
  if (role !== 'TU' && role !== 'KALAB') return [...ROOM_TYPES]
  return (policies.data ?? [])
    .filter((p) => p.approver_roles.includes(role))
    .map((p) => p.type)
}
