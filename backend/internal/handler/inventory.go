package handler

import (
	"math/big"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/anomalyco/ai-native-rme/internal/repository"
)

type InventoryHandler struct {
	store *repository.Store
}

func NewInventoryHandler(store *repository.Store) *InventoryHandler {
	return &InventoryHandler{store: store}
}

func (h *InventoryHandler) List(c *gin.Context) {
	tenantID := strToPgUUID(c.GetString("tenant_id"))
	clinicID := strToPgUUID(c.GetString("clinic_id"))

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize

	items, err := h.store.ListInventory(c.Request.Context(), repository.ListInventoryParams{
		TenantID: tenantID,
		ClinicID: clinicID,
		Limit:    int32(pageSize),
		Offset:   int32(offset),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	total, err := h.store.CountInventory(c.Request.Context(), repository.CountInventoryParams{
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
			"items":       items,
			"page":        page,
			"page_size":   pageSize,
			"total_items": totalInt,
			"total_pages": totalPages,
		},
	})
}

func (h *InventoryHandler) Create(c *gin.Context) {
	tenantID := strToPgUUID(c.GetString("tenant_id"))
	clinicID := strToPgUUID(c.GetString("clinic_id"))

	var req struct {
		Name         string  `json:"name" binding:"required"`
		Category     string  `json:"category" binding:"required"`
		Stock        int32   `json:"stock"`
		Unit         string  `json:"unit" binding:"required"`
		BuyingPrice  float64 `json:"buying_price"`
		SellingPrice float64 `json:"selling_price"`
		ExpiryDate   string  `json:"expiry_date"`
		MinStock     int32   `json:"min_stock"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var expiryDate pgtype.Date
	if req.ExpiryDate != "" {
		_ = expiryDate.Scan(req.ExpiryDate)
	}

	var buyingPrice, sellingPrice pgtype.Numeric
	if req.BuyingPrice > 0 {
		buyingPrice.Int = new(big.Int)
		buyingPrice.Int.SetInt64(int64(req.BuyingPrice * 100))
		buyingPrice.Exp = -2
		buyingPrice.Valid = true
	}
	if req.SellingPrice > 0 {
		sellingPrice.Int = new(big.Int)
		sellingPrice.Int.SetInt64(int64(req.SellingPrice * 100))
		sellingPrice.Exp = -2
		sellingPrice.Valid = true
	}

	item, err := h.store.CreateInventory(c.Request.Context(), repository.CreateInventoryParams{
		TenantID:     tenantID,
		ClinicID:     clinicID,
		Name:         req.Name,
		Category:     req.Category,
		Stock:        req.Stock,
		Unit:         req.Unit,
		BuyingPrice:  buyingPrice,
		SellingPrice: sellingPrice,
		ExpiryDate:   expiryDate,
		MinStock:     req.MinStock,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "data": item})
}
