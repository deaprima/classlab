import {
  keepPreviousData,
  type QueryClient,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import { toast } from 'sonner'
import { api } from '@/lib/api-client'
import {
  type ImportKind,
  type ImportListResponse,
  type ImportUsersPreview,
  type ImportUsersResult,
  type RollbackResult,
  type ScheduleApplyResult,
  type SchedulePreview,
} from '@/lib/api-types'
import { queryKeys } from '@/lib/query-keys'

export type ImportPreview = ImportUsersPreview | SchedulePreview
export type ImportResult = ImportUsersResult | ScheduleApplyResult

type ImportRequest = {
  kind: ImportKind
  file: File
  semester?: string
  planHash?: string
}

const PATH: Record<ImportKind, string> = {
  USERS: '/imports/users',
  SCHEDULES: '/imports/schedules',
}

function body({ kind, file, semester, planHash }: ImportRequest) {
  const form = new FormData()
  form.append('file', file)
  if (kind === 'USERS' && semester) form.append('semester', semester)
  if (planHash) form.append('plan_hash', planHash)
  return form
}

export function usePreviewImport() {
  return useMutation({
    mutationFn: async (input: ImportRequest) =>
      (
        await api.post<ImportPreview>(PATH[input.kind], body(input), {
          params: { dry_run: true },
        })
      ).data,
  })
}

function invalidateAfterImport(queryClient: QueryClient, kind: ImportKind) {
  queryClient.invalidateQueries({ queryKey: queryKeys.imports.all })
  if (kind === 'USERS') {
    queryClient.invalidateQueries({ queryKey: queryKeys.users.all })
    return
  }
  queryClient.invalidateQueries({ queryKey: queryKeys.rooms.all })
  queryClient.invalidateQueries({ queryKey: queryKeys.availability.all })
  queryClient.invalidateQueries({ queryKey: queryKeys.bookings.all })
}

export function useApplyImport() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async (input: ImportRequest) =>
      (await api.post<ImportResult>(PATH[input.kind], body(input))).data,
    onSuccess: (_, input) => invalidateAfterImport(queryClient, input.kind),
  })
}

export function useImports(query: {
  kind?: ImportKind
  page?: number
  per_page?: number
}) {
  return useQuery({
    queryKey: queryKeys.imports.list(query),
    queryFn: async () =>
      (await api.get<ImportListResponse>('/imports', { params: query })).data,
    placeholderData: keepPreviousData,
  })
}

export function useRollbackImport(options: { onSuccess?: () => void } = {}) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async (id: string) =>
      (await api.post<RollbackResult>(`/imports/${id}/rollback`)).data,
    onSuccess: (result) => {
      invalidateAfterImport(queryClient, 'SCHEDULES')
      toast.success(
        `Impor di-rollback: ${result.deleted_occurrences} pertemuan dihapus.`
      )
      options.onSuccess?.()
    },
  })
}
