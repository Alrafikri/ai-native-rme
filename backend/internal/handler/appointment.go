package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/anomalyco/ai-native-rme/internal/repository"
	"github.com/anomalyco/ai-native-rme/internal/service"
)

type AppointmentHandler struct {
	appointmentService *service.AppointmentService
	store              *repository.Store
}

func NewAppointmentHandler(appointmentService *service.AppointmentService, store *repository.Store) *AppointmentHandler {
	return &AppointmentHandler{appointmentService: appointmentService, store: store}
}

func (h *AppointmentHandler) Create(c *gin.Context) {
	tenantID := strToPgUUID(c.GetString("tenant_id"))
	clinicID := strToPgUUID(c.GetString("clinic_id"))

	var req struct {
		PatientID       string `json:"patient_id" binding:"required"`
		DoctorID        string `json:"doctor_id" binding:"required"`
		AppointmentTime string `json:"appointment_time" binding:"required"`
		Complaint       string `json:"complaint"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	apptTime, err := time.Parse(time.RFC3339, req.AppointmentTime)
	if err != nil {
		apptTime, err = time.Parse("2006-01-02T15:04", req.AppointmentTime)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid appointment_time format (use RFC3339 or YYYY-MM-DDTHH:MM)"})
			return
		}
	}

	appointment, err := h.appointmentService.Create(c.Request.Context(), service.CreateAppointmentInput{
		TenantID:        tenantID,
		ClinicID:        clinicID,
		PatientID:       strToPgUUID(req.PatientID),
		DoctorID:        strToPgUUID(req.DoctorID),
		AppointmentTime: apptTime,
		Complaint:       req.Complaint,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "data": appointment})
}

func (h *AppointmentHandler) ListByDate(c *gin.Context) {
	tenantID := strToPgUUID(c.GetString("tenant_id"))
	clinicID := strToPgUUID(c.GetString("clinic_id"))

	dateStr := c.Query("date")
	if dateStr == "" {
		dateStr = time.Now().Format("2006-01-02")
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format (use YYYY-MM-DD)"})
		return
	}

	appointments, err := h.appointmentService.ListByDate(c.Request.Context(), tenantID, clinicID, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": appointments})
}

func (h *AppointmentHandler) ListDoctors(c *gin.Context) {
	tenantID := strToPgUUID(c.GetString("tenant_id"))
	clinicID := strToPgUUID(c.GetString("clinic_id"))

	doctors, err := h.store.ListDoctors(c.Request.Context(), repository.ListDoctorsParams{
		TenantID: tenantID,
		ClinicID: clinicID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": doctors})
}

func (h *AppointmentHandler) UpdateStatus(c *gin.Context) {
	tenantID := strToPgUUID(c.GetString("tenant_id"))
	appointmentID := strToPgUUID(c.Param("id"))

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	appointment, err := h.appointmentService.UpdateStatus(c.Request.Context(), tenantID, appointmentID, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": appointment})
}
