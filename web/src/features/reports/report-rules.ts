import { z } from 'zod'
import { type ReportStatus } from '@/lib/api-types'

export const DESCRIPTION_MAX = 2000
export const NOTE_MAX = 500
const PHOTO_MAX_BYTES = 5 * 1024 * 1024
export const PHOTO_TYPES = ['image/jpeg', 'image/png', 'image/webp']

const FLOW: ReportStatus[] = ['BARU', 'DITERIMA', 'DIPROSES', 'SELESAI']

export function nextReportStatus(status: ReportStatus): ReportStatus | null {
  const i = FLOW.indexOf(status)
  return i >= 0 && i < FLOW.length - 1 ? FLOW[i + 1] : null
}

export const reportFormSchema = z.object({
  room_id: z.string().min(1, 'Pilih ruang.'),
  description: z
    .string()
    .trim()
    .min(1, 'Jelaskan kerusakannya.')
    .max(DESCRIPTION_MAX, `Deskripsi maksimal ${DESCRIPTION_MAX} karakter.`),
  photo: z
    .instanceof(File)
    .optional()
    .refine(
      (f) => !f || PHOTO_TYPES.includes(f.type),
      'Foto harus berformat JPG, PNG, atau WebP.'
    )
    .refine(
      (f) => !f || f.size <= PHOTO_MAX_BYTES,
      'Ukuran foto maksimal 5 MB.'
    ),
})

export type ReportFormValues = z.input<typeof reportFormSchema>

export const REPORT_FLOW: readonly ReportStatus[] = FLOW

export function remainingSteps(status: ReportStatus): ReportStatus[] {
  return FLOW.slice(FLOW.indexOf(status) + 1)
}
