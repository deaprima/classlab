export const attendanceRules = {
  checkInEarlyMinutes: 15,
  checkInLateMinutes: 15,
  blockThresholdPoints: 6,
  blockDays: 14,
} as const

export const bookingChangeRules = {
  editCutoffMinutes: 60,
  lateCancelHours: 2,
} as const

export const violationRules = {
  pointsNoShow: 2,
  pointsNoCheckout: 1,
  pointsLateCancel: 1,
  windowDays: 30,
  maxActiveBookings: 2,
  maxActiveBookingsOrganization: 5,
  pendingExpiryHours: 24,
  photoRetentionDays: 60,
} as const
