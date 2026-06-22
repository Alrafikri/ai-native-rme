package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/anomalyco/ai-native-rme/internal/repository"
)

type BillingHandler struct {
	store *repository.Store
}

func NewBillingHandler(store *repository.Store) *BillingHandler {
	return &BillingHandler{store: store}
}

func (h *BillingHandler) List(c *gin.Context) {
	tenantID := strToPgUUID(c.GetString("tenant_id"))
	clinicID := strToPgUUID(c.GetString("clinic_id"))

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	invoices, err := h.store.ListInvoices(c.Request.Context(), repository.ListInvoicesParams{
		TenantID: tenantID,
		ClinicID: clinicID,
		Limit:    int32(pageSize),
		Offset:   int32(offset),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	total, err := h.store.CountInvoices(c.Request.Context(), repository.CountInvoicesParams{
		TenantID: tenantID,
		ClinicID: clinicID,
	})
	if err != nil {
		total = 0
	}

	totalInt := int(total)
	totalPages := (totalInt + pageSize - 1) / pageSize

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"items":       invoices,
			"page":        page,
			"page_size":   pageSize,
			"total_items": totalInt,
			"total_pages": totalPages,
		},
	})
}

func (h *BillingHandler) GetByID(c *gin.Context) {
	tenantID := strToPgUUID(c.GetString("tenant_id"))
	invoiceID := strToPgUUID(c.Param("id"))

	invoice, err := h.store.GetInvoiceByID(c.Request.Context(), repository.GetInvoiceByIDParams{
		ID:       invoiceID,
		TenantID: tenantID,
	})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Invoice not found"})
		return
	}

	items, err := h.store.ListInvoiceItems(c.Request.Context(), invoiceID)
	if err != nil {
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"invoice": invoice,
			"items":   items,
		},
	})
}

func (h *BillingHandler) Pay(c *gin.Context) {
	tenantID := strToPgUUID(c.GetString("tenant_id"))
	invoiceID := strToPgUUID(c.Param("id"))

	var req struct {
		PaymentMethod string `json:"payment_method" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payment_method required (tunai/transfer/qris/bpjs/asuransi)"})
		return
	}

	invoice, err := h.store.UpdateInvoicePayment(c.Request.Context(), repository.UpdateInvoicePaymentParams{
		ID:            invoiceID,
		TenantID:      tenantID,
		PaymentMethod: pgtype.Text{String: req.PaymentMethod, Valid: true},
		Status:        "paid",
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": invoice})
}
