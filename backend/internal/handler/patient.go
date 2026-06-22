package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/anomalyco/ai-native-rme/internal/service"
)

type PatientHandler struct {
	patientService *service.PatientService
}

func NewPatientHandler(patientService *service.PatientService) *PatientHandler {
	return &PatientHandler{patientService: patientService}
}

func (h *PatientHandler) Create(c *gin.Context) {
	tenantID := strToPgUUID(c.GetString("tenant_id"))
	clinicID := strToPgUUID(c.GetString("clinic_id"))

	var req struct {
		NIK       string `json:"nik" binding:"required"`
		Name      string `json:"name" binding:"required"`
		BirthPlace string `json:"birth_place"`
		BirthDate string `json:"birth_date" binding:"required"`
		Gender    string `json:"gender" binding:"required"`
		Address   string `json:"address"`
		City      string `json:"city"`
		Province  string `json:"province"`
		Phone     string `json:"phone"`
		Email     string `json:"email"`
		BloodType string `json:"blood_type"`
		BPJSID    string `json:"bpjs_id"`
		Allergies string `json:"allergies"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	patient, err := h.patientService.Create(c.Request.Context(), service.CreatePatientInput{
		TenantID:   tenantID,
		ClinicID:   clinicID,
		NIK:        req.NIK,
		Name:       req.Name,
		BirthPlace: req.BirthPlace,
		BirthDate:  req.BirthDate,
		Gender:     req.Gender,
		Address:    req.Address,
		City:       req.City,
		Province:   req.Province,
		Phone:      req.Phone,
		Email:      req.Email,
		BloodType:  req.BloodType,
		BPJSID:     req.BPJSID,
		Allergies:  req.Allergies,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "data": patient})
}

func (h *PatientHandler) Search(c *gin.Context) {
	tenantID := strToPgUUID(c.GetString("tenant_id"))
	clinicID := strToPgUUID(c.GetString("clinic_id"))
	query := c.Query("q")

	patients, err := h.patientService.Search(c.Request.Context(), tenantID, clinicID, query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": patients})
}

func (h *PatientHandler) GetByID(c *gin.Context) {
	tenantID := strToPgUUID(c.GetString("tenant_id"))
	patientID := strToPgUUID(c.Param("id"))

	patient, err := h.patientService.GetByID(c.Request.Context(), tenantID, patientID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Patient not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": patient})
}
