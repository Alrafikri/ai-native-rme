package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/anomalyco/ai-native-rme/internal/domain"
	"github.com/anomalyco/ai-native-rme/internal/service"
)

type MedicalRecordHandler struct {
	mrService *service.MedicalRecordService
}

func NewMedicalRecordHandler(mrService *service.MedicalRecordService) *MedicalRecordHandler {
	return &MedicalRecordHandler{mrService: mrService}
}

func (h *MedicalRecordHandler) StartEncounter(c *gin.Context) {
	tenantID := strToPgUUID(c.GetString("tenant_id"))
	clinicID := strToPgUUID(c.GetString("clinic_id"))

	var req struct {
		PatientID     string `json:"patient_id" binding:"required"`
		AppointmentID string `json:"appointment_id"`
		EncounterType string `json:"encounter_type"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.EncounterType == "" {
		req.EncounterType = domain.EncounterTypeNew
	}

	doctorID := strToPgUUID(c.GetString("staff_id"))

	var apptID *pgtype.UUID
	if req.AppointmentID != "" {
		id := strToPgUUID(req.AppointmentID)
		apptID = &id
	}

	encounter, err := h.mrService.StartEncounter(c.Request.Context(), service.StartEncounterInput{
		TenantID:      tenantID,
		ClinicID:      clinicID,
		PatientID:     strToPgUUID(req.PatientID),
		DoctorID:      doctorID,
		AppointmentID: apptID,
		EncounterType: req.EncounterType,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "data": encounter})
}

func (h *MedicalRecordHandler) SaveSOAP(c *gin.Context) {
	tenantID := strToPgUUID(c.GetString("tenant_id"))
	userID := strToPgUUID(c.GetString("user_id"))

	var req struct {
		EncounterID          string `json:"encounter_id" binding:"required"`
		PatientID            string `json:"patient_id" binding:"required"`
		Subjective           string `json:"subjective"`
		Objective            string `json:"objective"`
		Assessment           string `json:"assessment"`
		Plan                 string `json:"plan"`
		DiagnosisCode        string `json:"diagnosis_code"`
		DiagnosisDescription string `json:"diagnosis_description"`
		ProcedureCode        string `json:"procedure_code"`
		ProcedureDescription string `json:"procedure_description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	record, err := h.mrService.SaveSOAP(c.Request.Context(), service.SaveSOAPInput{
		TenantID:             tenantID,
		EncounterID:          strToPgUUID(req.EncounterID),
		PatientID:            strToPgUUID(req.PatientID),
		Subjective:           req.Subjective,
		Objective:            req.Objective,
		Assessment:           req.Assessment,
		Plan:                 req.Plan,
		DiagnosisCode:        req.DiagnosisCode,
		DiagnosisDescription: req.DiagnosisDescription,
		ProcedureCode:        req.ProcedureCode,
		ProcedureDescription: req.ProcedureDescription,
		CreatedBy:            userID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": record})
}

func (h *MedicalRecordHandler) CompleteEncounter(c *gin.Context) {
	tenantID := strToPgUUID(c.GetString("tenant_id"))
	encounterID := strToPgUUID(c.Param("id"))

	var req struct {
		ConsultationFee float64 `json:"consultation_fee"`
	}
	c.ShouldBindJSON(&req)
	if req.ConsultationFee <= 0 {
		req.ConsultationFee = 100000
	}

	if err := h.mrService.CompleteEncounter(c.Request.Context(), tenantID, encounterID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	encounter, err := h.mrService.GetEncounter(c.Request.Context(), tenantID, encounterID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "Encounter completed"})
		return
	}

	invoice, err := h.mrService.GenerateInvoice(c.Request.Context(), tenantID, encounter.ClinicID, encounterID, encounter.PatientID, req.ConsultationFee)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "Encounter completed, but invoice generation failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"encounter_id": c.Param("id"),
			"invoice":      invoice,
		},
	})
}

func (h *MedicalRecordHandler) GetEncounter(c *gin.Context) {
	tenantID := strToPgUUID(c.GetString("tenant_id"))
	encounterID := strToPgUUID(c.Param("id"))

	encounter, err := h.mrService.GetEncounter(c.Request.Context(), tenantID, encounterID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Encounter not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": encounter})
}
