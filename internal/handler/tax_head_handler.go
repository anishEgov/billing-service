package handler

import (
	"net/http"
	"strconv"

	"billing-service/internal/models"
	"billing-service/internal/repository"
	"billing-service/internal/service"
	"billing-service/pkg/logger"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TaxHeadHandler struct {
	service service.TaxHeadService
	logger  *logger.Logger
}

func NewTaxHeadHandler(svc service.TaxHeadService, log *logger.Logger) *TaxHeadHandler {
	return &TaxHeadHandler{
		service: svc,
		logger:  log,
	}
}

func (h *TaxHeadHandler) CreateTaxHead(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	log.Info("Creating tax head", "tenant_id", tenantID, "user_id", userID)

	var taxHead models.TaxHead
	if err := c.ShouldBindJSON(&taxHead); err != nil {
		log.WithError(err).Error("Failed to bind JSON")
		c.JSON(http.StatusBadRequest, []models.Error{
			{
				Code:        "INVALID_JSON",
				Message:     "Invalid JSON payload",
				Description: err.Error(),
			},
		})
		return
	}

	createdTaxHead, err := h.service.CreateTaxHead(c.Request.Context(), taxHead, tenantID, userID)
	if err != nil {
		log.WithError(err).Error("Failed to create tax head")
		c.JSON(http.StatusBadRequest, []models.Error{
			{
				Code:        "CREATION_FAILED",
				Message:     "Failed to create tax head",
				Description: err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusCreated, createdTaxHead)
}

func (h *TaxHeadHandler) SearchTaxHeads(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	tenantID := c.GetString("tenant_id")

	filters := repository.TaxHeadFilters{
		TenantID: tenantID,
		Limit:    25,
		Offset:   0,
	}

	if code := c.Query("code"); code != "" {
		filters.Code = &code
	}
	if categoryStr := c.Query("category"); categoryStr != "" {
		category := models.TaxHeadCategory(categoryStr)
		filters.Category = &category
	}
	if isActiveStr := c.Query("isActive"); isActiveStr != "" {
		if isActive, err := strconv.ParseBool(isActiveStr); err == nil {
			filters.IsActive = &isActive
		}
	}
	if businessServiceCode := c.Query("businessServiceCode"); businessServiceCode != "" {
		filters.BusinessServiceCode = &businessServiceCode
	}
	if limitStr := c.Query("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 && limit <= 100 {
			filters.Limit = limit
		}
	}
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil && offset >= 0 {
			filters.Offset = offset
		}
	}

	log.Info("Searching tax heads", "filters", filters)

	taxHeads, err := h.service.SearchTaxHeads(c.Request.Context(), filters)
	if err != nil {
		log.WithError(err).Error("Failed to search tax heads")
		c.JSON(http.StatusInternalServerError, models.Error{
			Code:        "SEARCH_FAILED",
			Message:     "Failed to search tax heads",
			Description: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, taxHeads)
}

func (h *TaxHeadHandler) GetTaxHeadByCode(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	code := c.Param("code")
	tenantID := c.GetString("tenant_id")

	log.Info("Getting tax head by code", "code", code, "tenant_id", tenantID)

	taxHead, err := h.service.GetTaxHeadByCode(c.Request.Context(), code, tenantID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.NotFound{
				Message: "Tax head not found",
			})
			return
		}
		log.WithError(err).Error("Failed to get tax head")
		c.JSON(http.StatusInternalServerError, models.Error{
			Code:        "FETCH_FAILED",
			Message:     "Failed to fetch tax head",
			Description: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, taxHead)
}

func (h *TaxHeadHandler) UpdateTaxHead(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	code := c.Param("code")
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	log.Info("Updating tax head", "code", code, "tenant_id", tenantID, "user_id", userID)

	var taxHead models.TaxHead
	if err := c.ShouldBindJSON(&taxHead); err != nil {
		log.WithError(err).Error("Failed to bind JSON")
		c.JSON(http.StatusBadRequest, []models.Error{
			{
				Code:        "INVALID_JSON",
				Message:     "Invalid JSON payload",
				Description: err.Error(),
			},
		})
		return
	}

	updatedTaxHead, err := h.service.UpdateTaxHead(c.Request.Context(), code, tenantID, userID, taxHead)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.Error{
				Code:        "NOT_FOUND",
				Message:     "Tax head not found",
				Description: err.Error(),
			})
			return
		}
		log.WithError(err).Error("Failed to update tax head")
		c.JSON(http.StatusBadRequest, []models.Error{
			{
				Code:        "UPDATE_FAILED",
				Message:     "Failed to update tax head",
				Description: err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, updatedTaxHead)
}

func (h *TaxHeadHandler) PatchTaxHead(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	code := c.Param("code")
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	log.Info("Patching tax head", "code", code, "tenant_id", tenantID, "user_id", userID)

	var patch models.TaxHeadPatch
	if err := c.ShouldBindJSON(&patch); err != nil {
		log.WithError(err).Error("Failed to bind JSON")
		c.JSON(http.StatusBadRequest, []models.Error{
			{
				Code:        "INVALID_JSON",
				Message:     "Invalid JSON payload",
				Description: err.Error(),
			},
		})
		return
	}

	updatedTaxHead, err := h.service.PatchTaxHead(c.Request.Context(), code, tenantID, userID, patch)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.Error{
				Code:        "NOT_FOUND",
				Message:     "Tax head not found",
				Description: err.Error(),
			})
			return
		}
		log.WithError(err).Error("Failed to patch tax head")
		c.JSON(http.StatusBadRequest, []models.Error{
			{
				Code:        "PATCH_FAILED",
				Message:     "Failed to patch tax head",
				Description: err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, updatedTaxHead)
}

func (h *TaxHeadHandler) DeleteTaxHead(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	code := c.Param("code")
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	log.Info("Deleting tax head", "code", code, "tenant_id", tenantID, "user_id", userID)

	err := h.service.DeleteTaxHead(c.Request.Context(), code, tenantID, userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.Error{
				Code:        "NOT_FOUND",
				Message:     "Tax head not found",
				Description: err.Error(),
			})
			return
		}
		log.WithError(err).Error("Failed to delete tax head")
		c.JSON(http.StatusInternalServerError, models.Error{
			Code:        "DELETE_FAILED",
			Message:     "Failed to delete tax head",
			Description: err.Error(),
		})
		return
	}

	c.Status(http.StatusNoContent)
}