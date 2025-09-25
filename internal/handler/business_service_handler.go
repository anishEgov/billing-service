package handler

import (
	"net/http"
	"strconv"
	"time"

	"billing-service/internal/models"
	"billing-service/internal/repository"
	"billing-service/internal/service"
	"billing-service/pkg/logger"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BusinessServiceHandler struct {
	service service.BusinessServiceService
	logger  *logger.Logger
}

func NewBusinessServiceHandler(svc service.BusinessServiceService, log *logger.Logger) *BusinessServiceHandler {
	return &BusinessServiceHandler{
		service: svc,
		logger:  log,
	}
}

func (h *BusinessServiceHandler) CreateBusinessServices(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	log.Info("Creating business services", "tenant_id", tenantID, "user_id", userID)

	var services []models.BusinessService
	if err := c.ShouldBindJSON(&services); err != nil {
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

	createdServices, err := h.service.CreateBusinessServices(c.Request.Context(), services, tenantID, userID)
	if err != nil {
		log.WithError(err).Error("Failed to create business services")
		c.JSON(http.StatusBadRequest, []models.Error{
			{
				Code:        "CREATION_FAILED",
				Message:     "Failed to create business services",
				Description: err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusCreated, createdServices)
}

func (h *BusinessServiceHandler) SearchBusinessServices(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	tenantID := c.GetString("tenant_id")

	filters := repository.BusinessServiceFilters{
		TenantID: tenantID,
		Limit:    25,
		Offset:   0,
	}

	if code := c.Query("code"); code != "" {
		filters.Code = &code
	}
	if module := c.Query("module"); module != "" {
		filters.Module = &module
	}
	if isActiveStr := c.Query("isActive"); isActiveStr != "" {
		if isActive, err := strconv.ParseBool(isActiveStr); err == nil {
			filters.IsActive = &isActive
		}
	}
	if effectiveOnStr := c.Query("effectiveOn"); effectiveOnStr != "" {
		if effectiveOn, err := time.Parse(time.RFC3339, effectiveOnStr); err == nil {
			filters.EffectiveOn = &effectiveOn
		}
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

	log.Info("Searching business services", "filters", filters)

	services, err := h.service.SearchBusinessServices(c.Request.Context(), filters)
	if err != nil {
		log.WithError(err).Error("Failed to search business services")
		c.JSON(http.StatusInternalServerError, models.Error{
			Code:        "SEARCH_FAILED",
			Message:     "Failed to search business services",
			Description: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, services)
}

func (h *BusinessServiceHandler) GetBusinessServiceByCode(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	code := c.Param("code")
	tenantID := c.GetString("tenant_id")

	log.Info("Getting business service by code", "code", code, "tenant_id", tenantID)

	service, err := h.service.GetBusinessServiceByCode(c.Request.Context(), code, tenantID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.NotFound{
				Message: "Business service not found",
			})
			return
		}
		log.WithError(err).Error("Failed to get business service")
		c.JSON(http.StatusInternalServerError, models.Error{
			Code:        "FETCH_FAILED",
			Message:     "Failed to fetch business service",
			Description: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, service)
}

func (h *BusinessServiceHandler) UpdateBusinessService(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	code := c.Param("code")
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	log.Info("Updating business service", "code", code, "tenant_id", tenantID, "user_id", userID)

	var service models.BusinessService
	if err := c.ShouldBindJSON(&service); err != nil {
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

	updatedService, err := h.service.UpdateBusinessService(c.Request.Context(), code, tenantID, userID, service)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.Error{
				Code:        "NOT_FOUND",
				Message:     "Business service not found",
				Description: err.Error(),
			})
			return
		}
		log.WithError(err).Error("Failed to update business service")
		c.JSON(http.StatusBadRequest, []models.Error{
			{
				Code:        "UPDATE_FAILED",
				Message:     "Failed to update business service",
				Description: err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, updatedService)
}

func (h *BusinessServiceHandler) PatchBusinessService(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	code := c.Param("code")
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	log.Info("Patching business service", "code", code, "tenant_id", tenantID, "user_id", userID)

	var patch models.BusinessServicePatch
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

	updatedService, err := h.service.PatchBusinessService(c.Request.Context(), code, tenantID, userID, patch)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.Error{
				Code:        "NOT_FOUND",
				Message:     "Business service not found",
				Description: err.Error(),
			})
			return
		}
		log.WithError(err).Error("Failed to patch business service")
		c.JSON(http.StatusBadRequest, []models.Error{
			{
				Code:        "PATCH_FAILED",
				Message:     "Failed to patch business service",
				Description: err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, updatedService)
}

func (h *BusinessServiceHandler) DeleteBusinessService(c *gin.Context) {
	log := logger.FromContext(c.Request.Context())
	code := c.Param("code")
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	log.Info("Deleting business service", "code", code, "tenant_id", tenantID, "user_id", userID)

	err := h.service.DeleteBusinessService(c.Request.Context(), code, tenantID, userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, models.Error{
				Code:        "NOT_FOUND",
				Message:     "Business service not found",
				Description: err.Error(),
			})
			return
		}
		log.WithError(err).Error("Failed to delete business service")
		c.JSON(http.StatusInternalServerError, models.Error{
			Code:        "DELETE_FAILED",
			Message:     "Failed to delete business service",
			Description: err.Error(),
		})
		return
	}

	c.Status(http.StatusNoContent)
}