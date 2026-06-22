package service

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/anomalyco/ai-native-rme/internal/repository"
)

type PatientService struct {
	store *repository.Store
}

func NewPatientService(store *repository.Store) *PatientService {
	return &PatientService{store: store}
}

type CreatePatientInput struct {
	TenantID   pgtype.UUID
	ClinicID   pgtype.UUID
	NIK        string
	Name       string
	BirthPlace string
	BirthDate  string
	Gender     string
	Address    string
	City       string
	Province   string
	Phone      string
	Email      string
	BloodType  string
	BPJSID     string
	Allergies  string
}

func (s *PatientService) Create(ctx context.Context, input CreatePatientInput) (*repository.Patient, error) {
	birthDate, err := time.Parse("2006-01-02", input.BirthDate)
	if err != nil {
		return nil, fmt.Errorf("invalid birth date: %w", err)
	}

	mrNo, err := s.store.GetNextMedicalRecordNo(ctx, input.TenantID)
	if err != nil {
		mrNo = 1000
	}

	patient, err := s.store.CreatePatient(ctx, repository.CreatePatientParams{
		TenantID:        input.TenantID,
		ClinicID:        input.ClinicID,
		MedicalRecordNo: fmt.Sprintf("RM-%06d", mrNo),
		Nik:             input.NIK,
		Name:            input.Name,
		BirthPlace:      pgText(input.BirthPlace),
		BirthDate:       pgDate(birthDate),
		Gender:          input.Gender,
		Address:         pgText(input.Address),
		City:            pgText(input.City),
		Province:        pgText(input.Province),
		Phone:           pgText(input.Phone),
		Email:           pgText(input.Email),
		BloodType:       pgText(input.BloodType),
		BpjsID:          pgText(input.BPJSID),
		Allergies:       pgText(input.Allergies),
	})
	if err != nil {
		return nil, err
	}
	return &patient, nil
}

func (s *PatientService) Search(ctx context.Context, tenantID, clinicID pgtype.UUID, query string) ([]*repository.Patient, error) {
	if query == "" {
		items, err := s.store.ListPatients(ctx, repository.ListPatientsParams{
			TenantID: tenantID,
			ClinicID: clinicID,
			Limit:    20,
			Offset:   0,
		})
		if err != nil {
			return nil, err
		}
		result := make([]*repository.Patient, len(items))
		for i := range items {
			result[i] = &items[i]
		}
		return result, nil
	}

	items, err := s.store.SearchPatients(ctx, repository.SearchPatientsParams{
		TenantID: tenantID,
		ClinicID: clinicID,
		Column3:  pgText(query),
	})
	if err != nil {
		return nil, err
	}
	result := make([]*repository.Patient, len(items))
	for i := range items {
		result[i] = &items[i]
	}
	return result, nil
}

func (s *PatientService) GetByID(ctx context.Context, tenantID, patientID pgtype.UUID) (*repository.Patient, error) {
	patient, err := s.store.GetPatientByID(ctx, repository.GetPatientByIDParams{
		ID:       patientID,
		TenantID: tenantID,
	})
	if err != nil {
		return nil, err
	}
	return &patient, nil
}
