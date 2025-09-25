package handler

import (
	"net/http"
	"strconv"
	"time"

	"billing-service/internal/models"
	"billing-service/internal/service"
	"billing-service/pkg/logger"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DemandHandler struct {
	service service.DemandService
	logger  *logger.Logger
}

func NewDemandHandler(svc service.DemandService, log *logger.Logger) *DemandHandler {
	return &DemandHandler{
		service: svc,
		logger:  log,
	}
}

func (h *DemandHandler) CreateDemands(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	log.Info("Creating demands", "tenant_id", tenantID, "user_id", userID)

	var demands []models.Demand
	if err := c.ShouldBindJSON(&demands); err != nil {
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

	createdDemands, err := h.service.CreateDemands(c.Request.Context(), demands, tenantID, userID)
	if err != nil {
		log.WithError(err).Error("Failed to create demands")
		c.JSON(http.StatusBadRequest, []models.Error{
			{
				Code:        "CREATION_FAILED",
				Message:     "Failed to create demands",
				Description: err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusCreated, createdDemands)
}

func (h *DemandHandler) UpdateDemands(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	log.Info("Updating demands", "tenant_id", tenantID, "user_id", userID)

	var demands []models.Demand
	if err := c.ShouldBindJSON(&demands); err != nil {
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

	updatedDemands, err := h.service.UpdateDemands(c.Request.Context(), demands, tenantID, userID)
	if err != nil {
		log.WithError(err).Error("Failed to update demands")
		c.JSON(http.StatusBadRequest, []models.Error{
			{
				Code:        "UPDATE_FAILED",
				Message:     "Failed to update demands",
				Description: err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, updatedDemands)
}

func (h *DemandHandler) SearchDemands(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	tenantID := c.GetString("tenant_id")

	params := models.DemandSearchParams{
		Limit:  25,
		Offset: 0,
	}

	if businessServiceCode := c.Query("businessServiceCode"); businessServiceCode != "" {
		params.BusinessServiceCode = &businessServiceCode
	}
	if consumerCode := c.Query("consumerCode"); consumerCode != "" {
		params.ConsumerCode = &consumerCode
	}
	if taxPeriodCode := c.Query("taxPeriodCode"); taxPeriodCode != "" {
		params.TaxPeriodCode = &taxPeriodCode
	}
	if statusStr := c.Query("status"); statusStr != "" {
		status := models.DemandStatus(statusStr)
		params.Status = &status
	}
	if createdFromStr := c.Query("createdFrom"); createdFromStr != "" {
		if createdFrom, err := time.Parse(time.RFC3339, createdFromStr); err == nil {
			params.CreatedFrom = &createdFrom
		}
	}
	if createdToStr := c.Query("createdTo"); createdToStr != "" {
		if createdTo, err := time.Parse(time.RFC3339, createdToStr); err == nil {
			params.CreatedTo = &createdTo
		}
	}
	if limitStr := c.Query("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 && limit <= 100 {
			params.Limit = limit
		}
	}
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil && offset >= 0 {
			params.Offset = offset
		}
	}

	log.Info("Searching demands", "params", params)

	demands, err := h.service.SearchDemands(c.Request.Context(), params, tenantID)
	if err != nil {
		log.WithError(err).Error("Failed to search demands")
		c.JSON(http.StatusInternalServerError, models.Error{
			Code:        "SEARCH_FAILED",
			Message:     "Failed to search demands",
			Description: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, demands)
}

func (h *DemandHandler) GetDemandByID(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	id := c.Param("id")
	tenantID := c.GetString("tenant_id")

	log.Info("Getting demand by ID", "id", id, "tenant_id", tenantID)

	demand, err := h.service.GetDemandByID(c.Request.Context(), id, tenantID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.NotFound{
				Message: "Demand not found",
			})
			return
		}
		log.WithError(err).Error("Failed to get demand")
		c.JSON(http.StatusInternalServerError, models.Error{
			Code:        "FETCH_FAILED",
			Message:     "Failed to fetch demand",
			Description: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, demand)
}

func (h *DemandHandler) PatchDemand(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	id := c.Param("id")
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	log.Info("Patching demand", "id", id, "tenant_id", tenantID, "user_id", userID)

	var patch models.DemandPatch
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

	updatedDemand, err := h.service.PatchDemand(c.Request.Context(), id, tenantID, userID, patch)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.Error{
				Code:        "NOT_FOUND",
				Message:     "Demand not found",
				Description: err.Error(),
			})
			return
		}
		log.WithError(err).Error("Failed to patch demand")
		c.JSON(http.StatusBadRequest, []models.Error{
			{
				Code:        "PATCH_FAILED",
				Message:     "Failed to patch demand",
				Description: err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, updatedDemand)
}

func (h *DemandHandler) FreezeDemand(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	id := c.Param("id")
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	log.Info("Freezing demand", "id", id, "tenant_id", tenantID, "user_id", userID)

	frozenDemand, err := h.service.FreezeDemand(c.Request.Context(), id, tenantID, userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.Error{
				Code:        "NOT_FOUND",
				Message:     "Demand not found",
				Description: err.Error(),
			})
			return
		}
		log.WithError(err).Error("Failed to freeze demand")
		c.JSON(http.StatusConflict, models.Error{
			Code:        "FREEZE_FAILED",
			Message:     "Failed to freeze demand",
			Description: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, frozenDemand)
}

func (h *DemandHandler) CancelDemand(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	id := c.Param("id")
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	log.Info("Cancelling demand", "id", id, "tenant_id", tenantID, "user_id", userID)

	var request models.CancelDemandRequest
	if err := c.ShouldBindJSON(&request); err != nil {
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

	cancelledDemand, err := h.service.CancelDemand(c.Request.Context(), id, tenantID, userID, request)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.Error{
				Code:        "NOT_FOUND",
				Message:     "Demand not found",
				Description: err.Error(),
			})
			return
		}
		log.WithError(err).Error("Failed to cancel demand")
		c.JSON(http.StatusUnprocessableEntity, models.Error{
			Code:        "CANCEL_FAILED",
			Message:     "Failed to cancel demand",
			Description: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, cancelledDemand)
}