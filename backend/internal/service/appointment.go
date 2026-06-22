package service

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/anomalyco/ai-native-rme/internal/repository"
)

type AppointmentService struct {
	store *repository.Store
}

func NewAppointmentService(store *repository.Store) *AppointmentService {
	return &AppointmentService{store: store}
}

type CreateAppointmentInput struct {
	TenantID        pgtype.UUID
	ClinicID        pgtype.UUID
	PatientID       pgtype.UUID
	DoctorID        pgtype.UUID
	AppointmentTime time.Time
	Complaint       string
}

func (s *AppointmentService) Create(ctx context.Context, input CreateAppointmentInput) (*repository.Appointment, error) {
	apptDate := pgDate(input.AppointmentTime)
	queueNo, err := s.store.GetNextQueueNumber(ctx, repository.GetNextQueueNumberParams{
		TenantID: input.TenantID,
		ClinicID: input.ClinicID,
		Column3:  apptDate,
	})
	if err != nil {
		queueNo = 1
	}

	appt, err := s.store.CreateAppointment(ctx, repository.CreateAppointmentParams{
		TenantID:        input.TenantID,
		ClinicID:        input.ClinicID,
		PatientID:       input.PatientID,
		DoctorID:        input.DoctorID,
		AppointmentTime: pgTimestamp(input.AppointmentTime),
		Complaint:       pgText(input.Complaint),
		Status:          "waiting",
		QueueNumber:     pgInt(int(queueNo)),
	})
	if err != nil {
		return nil, err
	}
	return &appt, nil
}

func (s *AppointmentService) UpdateStatus(ctx context.Context, tenantID, appointmentID pgtype.UUID, status string) (*repository.Appointment, error) {
	appt, err := s.store.UpdateAppointmentStatus(ctx, repository.UpdateAppointmentStatusParams{
		ID:       appointmentID,
		TenantID: tenantID,
		Status:   status,
	})
	if err != nil {
		return nil, err
	}
	return &appt, nil
}

func (s *AppointmentService) ListByDate(ctx context.Context, tenantID, clinicID pgtype.UUID, date time.Time) ([]*repository.ListAppointmentsRow, error) {
	items, err := s.store.ListAppointments(ctx, repository.ListAppointmentsParams{
		TenantID: tenantID,
		ClinicID: clinicID,
		Column3:  pgDate(date),
	})
	if err != nil {
		return nil, err
	}
	result := make([]*repository.ListAppointmentsRow, len(items))
	for i := range items {
		result[i] = &items[i]
	}
	return result, nil
}
