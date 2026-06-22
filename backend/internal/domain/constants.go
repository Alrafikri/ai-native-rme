package domain

const (
	EncounterTypeNew      = "new"
	EncounterTypeFollowUp = "follow_up"

	EncounterStatusActive    = "active"
	EncounterStatusCompleted = "completed"

	AppointmentStatusWaiting       = "waiting"
	AppointmentStatusCheckedIn     = "checked_in"
	AppointmentStatusInConsultation = "in_consultation"
	AppointmentStatusCompleted     = "completed"
	AppointmentStatusCancelled     = "cancelled"

	PrescriptionStatusActive    = "active"
	PrescriptionStatusDispensed = "dispensed"

	LabOrderStatusRequested = "requested"
	LabOrderStatusCompleted = "completed"

	InvoiceStatusUnpaid   = "unpaid"
	InvoiceStatusPaid     = "paid"
	InvoiceStatusCancelled = "cancelled"
)
