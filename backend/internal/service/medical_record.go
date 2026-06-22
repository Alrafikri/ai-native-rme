package service

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/anomalyco/ai-native-rme/internal/repository"
)

type MedicalRecordService struct {
	store *repository.Store
}

func NewMedicalRecordService(store *repository.Store) *MedicalRecordService {
	return &MedicalRecordService{store: store}
}

type StartEncounterInput struct {
	TenantID      pgtype.UUID
	ClinicID      pgtype.UUID
	PatientID     pgtype.UUID
	DoctorID      pgtype.UUID
	AppointmentID *pgtype.UUID
	EncounterType string
}

func (s *MedicalRecordService) StartEncounter(ctx context.Context, input StartEncounterInput) (*repository.Encounter, error) {
	var apptID pgtype.UUID
	if input.AppointmentID != nil {
		apptID = *input.AppointmentID
	}

	enc, err := s.store.CreateEncounter(ctx, repository.CreateEncounterParams{
		TenantID:      input.TenantID,
		ClinicID:      input.ClinicID,
		PatientID:     input.PatientID,
		DoctorID:      input.DoctorID,
		AppointmentID: apptID,
		EncounterType: input.EncounterType,
		Status:        "active",
	})
	if err != nil {
		return nil, err
	}
	return &enc, nil
}

type SaveSOAPInput struct {
	TenantID             pgtype.UUID
	EncounterID          pgtype.UUID
	PatientID            pgtype.UUID
	Subjective           string
	Objective            string
	Assessment           string
	Plan                 string
	DiagnosisCode        string
	DiagnosisDescription string
	ProcedureCode        string
	ProcedureDescription string
	CreatedBy            pgtype.UUID
}

func (s *MedicalRecordService) SaveSOAP(ctx context.Context, input SaveSOAPInput) (*repository.MedicalRecord, error) {
	record, err := s.store.UpsertMedicalRecord(ctx, repository.UpsertMedicalRecordParams{
		TenantID:             input.TenantID,
		EncounterID:          input.EncounterID,
		PatientID:            input.PatientID,
		Subjective:           pgText(input.Subjective),
		Objective:            pgText(input.Objective),
		Assessment:           pgText(input.Assessment),
		Plan:                 pgText(input.Plan),
		DiagnosisCode:        pgText(input.DiagnosisCode),
		DiagnosisDescription: pgText(input.DiagnosisDescription),
		ProcedureCode:        pgText(input.ProcedureCode),
		ProcedureDescription: pgText(input.ProcedureDescription),
		CreatedBy:            input.CreatedBy,
	})
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (s *MedicalRecordService) GetMedicalRecord(ctx context.Context, tenantID, encounterID pgtype.UUID) (*repository.MedicalRecord, error) {
	record, err := s.store.GetMedicalRecord(ctx, repository.GetMedicalRecordParams{
		EncounterID: encounterID,
		TenantID:    tenantID,
	})
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (s *MedicalRecordService) GetEncounter(ctx context.Context, tenantID, encounterID pgtype.UUID) (*repository.GetEncounterByIDRow, error) {
	row, err := s.store.GetEncounterByID(ctx, repository.GetEncounterByIDParams{
		ID:       encounterID,
		TenantID: tenantID,
	})
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (s *MedicalRecordService) CompleteEncounter(ctx context.Context, tenantID, encounterID pgtype.UUID) error {
	_, err := s.store.CompleteEncounter(ctx, repository.CompleteEncounterParams{
		ID:       encounterID,
		TenantID: tenantID,
	})
	return err
}

func (s *MedicalRecordService) GenerateInvoice(ctx context.Context, tenantID, clinicID, encounterID, patientID pgtype.UUID, consultationFee float64) (*repository.Invoice, error) {
	invoiceNo := fmt.Sprintf("INV-%s-%04d", time.Now().Format("20060102"), 1)

	subTotal := consultationFee
	tax := subTotal * 0.1
	total := subTotal + tax

	invoice, err := s.store.CreateInvoice(ctx, repository.CreateInvoiceParams{
		TenantID:      tenantID,
		ClinicID:      clinicID,
		EncounterID:   encounterID,
		PatientID:     patientID,
		InvoiceNumber: invoiceNo,
		SubTotal:      pgNumeric(subTotal),
		Tax:           pgNumeric(tax),
		Total:         pgNumeric(total),
		PaymentMethod: pgText("tunai"),
		Status:        "unpaid",
	})
	if err != nil {
		return nil, err
	}

	_, err = s.store.CreateInvoiceItem(ctx, repository.CreateInvoiceItemParams{
		InvoiceID:  invoice.ID,
		ItemType:   "consultation",
		ItemName:   "Biaya Konsultasi Dokter Umum",
		Quantity:   1,
		UnitPrice:  pgNumeric(consultationFee),
		TotalPrice: pgNumeric(consultationFee),
	})
	if err != nil {
		return nil, err
	}

	return &invoice, nil
}
