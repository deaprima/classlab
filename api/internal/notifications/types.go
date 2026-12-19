package notifications

const (
	TypeBookingCreated    = "BOOKING_CREATED"
	TypeBookingApproved   = "BOOKING_APPROVED"
	TypeBookingRejected   = "BOOKING_REJECTED"
	TypeBookingCancelled  = "BOOKING_CANCELLED"
	TypeBookingEdited     = "BOOKING_EDITED"
	TypeBookingNoShow     = "BOOKING_NO_SHOW"
	TypeBookingAutoClosed = "BOOKING_AUTO_CLOSED"
	TypeBookingBlocked    = "BOOKING_BLOCKED"
	TypeBookingExpired    = "BOOKING_EXPIRED"

	TypeReminderCheckin     = "REMINDER_CHECKIN"
	TypeReminderCheckinLast = "REMINDER_CHECKIN_LAST"
	TypeReminderCheckout    = "REMINDER_CHECKOUT"

	TypeReportCreated       = "REPORT_CREATED"
	TypeReportStatusChanged = "REPORT_STATUS_CHANGED"
)

const (
	RefBooking = "BOOKING"
	RefReport  = "REPORT"
)

func Types() []string {
	return []string{
		TypeBookingCreated, TypeBookingApproved, TypeBookingRejected, TypeBookingCancelled, TypeBookingEdited,
		TypeBookingNoShow, TypeBookingAutoClosed, TypeBookingBlocked, TypeBookingExpired,
		TypeReminderCheckin, TypeReminderCheckinLast, TypeReminderCheckout,
		TypeReportCreated, TypeReportStatusChanged,
	}
}
