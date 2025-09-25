package main

import (
	"net/http"
	"time"

	"billing-service/internal/middleware"
	"billing-service/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func main() {
	gin.SetMode(gin.DebugMode)
	router := gin.New()

	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.HeadersMiddleware())
	router.Use(middleware.ValidationMiddleware())
	router.Use(middleware.ErrorHandler())

	v1 := router.Group("/billing/v3")
	v1.Use(middleware.AuthMiddleware())
	v1.Use(middleware.TenantMiddleware())

	v1.POST("/business-services", createBusinessServicesMock)
	v1.GET("/business-services", searchBusinessServicesMock)
	v1.GET("/business-services/:code", getBusinessServiceByCodeMock)
	v1.PUT("/business-services/:code", updateBusinessServiceMock)
	v1.PATCH("/business-services/:code", patchBusinessServiceMock)
	v1.DELETE("/business-services/:code", deleteBusinessServiceMock)

	v1.POST("/tax-heads", createTaxHeadMock)
	v1.GET("/tax-heads", searchTaxHeadsMock)
	v1.GET("/tax-heads/:code", getTaxHeadByCodeMock)
	v1.PUT("/tax-heads/:code", updateTaxHeadMock)
	v1.PATCH("/tax-heads/:code", patchTaxHeadMock)
	v1.DELETE("/tax-heads/:code", deleteTaxHeadMock)

	v1.POST("/demands", createDemandsMock)
	v1.PUT("/demands", updateDemandsMock)
	v1.GET("/demands", searchDemandsMock)
	v1.GET("/demands/:id", getDemandByIDMock)
	v1.PATCH("/demands/:id", patchDemandMock)
	v1.POST("/demands/:id/freeze", freezeDemandMock)
	v1.POST("/demands/:id/cancel", cancelDemandMock)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"timestamp": time.Now().Format(time.RFC3339),
			"service":   "billing-service",
			"version":   "3.0.0",
		})
	})

	router.Run(":8080")
}

func createBusinessServicesMock(c *gin.Context) {
	var services []models.BusinessService
	if err := c.ShouldBindJSON(&services); err != nil {
		c.JSON(http.StatusBadRequest, []models.Error{
			{Code: "INVALID_JSON", Message: "Invalid JSON payload", Description: err.Error()},
		})
		return
	}

	for i := range services {
		services[i].BaseModel.ID = uuid.New()
		services[i].BaseModel.CreatedTime = time.Now()
		services[i].BaseModel.Version = 1
	}

	c.JSON(http.StatusCreated, services)
}

func searchBusinessServicesMock(c *gin.Context) {
	mockServices := []models.BusinessService{
		{
			Code:          "PT",
			Name:          "Property Tax",
			Module:        "PT",
			Currency:      "INR",
			EffectiveFrom: time.Now().AddDate(0, 0, -1),
			IsActive:      true,
		},
	}
	c.JSON(http.StatusOK, mockServices)
}

func getBusinessServiceByCodeMock(c *gin.Context) {
	code := c.Param("code")
	if code == "PT" {
		service := models.BusinessService{
			BaseModel: models.BaseModel{
				ID: uuid.New(),
			},
			Code:          "PT",
			Name:          "Property Tax",
			Module:        "PT",
			Currency:      "INR",
			EffectiveFrom: time.Now().AddDate(0, 0, -1),
			IsActive:      true,
		}
		c.JSON(http.StatusOK, service)
	} else {
		c.JSON(http.StatusNotFound, models.NotFound{Message: "Business service not found"})
	}
}

func updateBusinessServiceMock(c *gin.Context) {
	var service models.BusinessService
	if err := c.ShouldBindJSON(&service); err != nil {
		c.JSON(http.StatusBadRequest, []models.Error{
			{Code: "INVALID_JSON", Message: "Invalid JSON payload", Description: err.Error()},
		})
		return
	}
	service.ID = uuid.New()
	service.Version = 2
	c.JSON(http.StatusOK, service)
}

func patchBusinessServiceMock(c *gin.Context) {
	var patch models.BusinessServicePatch
	if err := c.ShouldBindJSON(&patch); err != nil {
		c.JSON(http.StatusBadRequest, []models.Error{
			{Code: "INVALID_JSON", Message: "Invalid JSON payload", Description: err.Error()},
		})
		return
	}

	service := models.BusinessService{
		BaseModel: models.BaseModel{
			ID:      uuid.New(),
			Version: 2,
		},
		Code:     c.Param("code"),
		Name:     "Updated Service",
		Module:   "PT",
		Currency: "INR",
		IsActive: true,
	}
	if patch.Name != nil {
		service.Name = *patch.Name
	}
	c.JSON(http.StatusOK, service)
}

func deleteBusinessServiceMock(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func createTaxHeadMock(c *gin.Context) {
	var taxHead models.TaxHead
	if err := c.ShouldBindJSON(&taxHead); err != nil {
		c.JSON(http.StatusBadRequest, []models.Error{
			{Code: "INVALID_JSON", Message: "Invalid JSON payload", Description: err.Error()},
		})
		return
	}

	taxHead.ID = uuid.New()
	taxHead.CreatedTime = time.Now()
	taxHead.Version = 1

	c.JSON(http.StatusCreated, taxHead)
}

func searchTaxHeadsMock(c *gin.Context) {
	mockTaxHeads := []models.TaxHead{
		{
			Code:          "PT_BASE",
			Name:          "Property Tax Base",
			EffectiveFrom: time.Now().AddDate(0, 0, -1),
			IsActive:      true,
		},
	}
	c.JSON(http.StatusOK, mockTaxHeads)
}

func getTaxHeadByCodeMock(c *gin.Context) {
	code := c.Param("code")
	if code == "PT_BASE" {
		taxHead := models.TaxHead{
			BaseModel: models.BaseModel{
				ID: uuid.New(),
			},
			Code:          "PT_BASE",
			Name:          "Property Tax Base",
			EffectiveFrom: time.Now().AddDate(0, 0, -1),
			IsActive:      true,
		}
		c.JSON(http.StatusOK, taxHead)
	} else {
		c.JSON(http.StatusNotFound, models.NotFound{Message: "Tax head not found"})
	}
}

func updateTaxHeadMock(c *gin.Context) {
	var taxHead models.TaxHead
	if err := c.ShouldBindJSON(&taxHead); err != nil {
		c.JSON(http.StatusBadRequest, []models.Error{
			{Code: "INVALID_JSON", Message: "Invalid JSON payload", Description: err.Error()},
		})
		return
	}
	taxHead.ID = uuid.New()
	taxHead.Version = 2
	c.JSON(http.StatusOK, taxHead)
}

func patchTaxHeadMock(c *gin.Context) {
	var patch models.TaxHeadPatch
	if err := c.ShouldBindJSON(&patch); err != nil {
		c.JSON(http.StatusBadRequest, []models.Error{
			{Code: "INVALID_JSON", Message: "Invalid JSON payload", Description: err.Error()},
		})
		return
	}

	taxHead := models.TaxHead{
		BaseModel: models.BaseModel{
			ID:      uuid.New(),
			Version: 2,
		},
		Code:     c.Param("code"),
		Name:     "Updated Tax Head",
		IsActive: true,
	}
	if patch.Name != nil {
		taxHead.Name = *patch.Name
	}
	c.JSON(http.StatusOK, taxHead)
}

func deleteTaxHeadMock(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func createDemandsMock(c *gin.Context) {
	var demands []models.Demand
	if err := c.ShouldBindJSON(&demands); err != nil {
		c.JSON(http.StatusBadRequest, []models.Error{
			{Code: "INVALID_JSON", Message: "Invalid JSON payload", Description: err.Error()},
		})
		return
	}

	for i := range demands {
		demands[i].ID = uuid.New()
		demands[i].CreatedTime = time.Now()
		demands[i].Version = 1
		for j := range demands[i].LineItems {
			demands[i].LineItems[j].ID = uuid.New()
		}
	}

	c.JSON(http.StatusCreated, demands)
}

func updateDemandsMock(c *gin.Context) {
	var demands []models.Demand
	if err := c.ShouldBindJSON(&demands); err != nil {
		c.JSON(http.StatusBadRequest, []models.Error{
			{Code: "INVALID_JSON", Message: "Invalid JSON payload", Description: err.Error()},
		})
		return
	}

	for i := range demands {
		demands[i].Version = 2
	}

	c.JSON(http.StatusOK, demands)
}

func searchDemandsMock(c *gin.Context) {
	mockDemands := []models.Demand{
		{
			BaseModel: models.BaseModel{
				ID: uuid.New(),
			},
			BusinessServiceCode: "PT",
			PeriodFrom:          time.Now().AddDate(0, 0, -30),
			PeriodTo:            time.Now(),
			ConsumerCode:        "PROP-001",
			Status:              models.DemandStatusActive,
			LineItems: []models.LineItem{
				{
					ID:          uuid.New(),
					TaxHeadCode: "PT_BASE",
					Amount:      5000.00,
				},
			},
		},
	}
	c.JSON(http.StatusOK, mockDemands)
}

func getDemandByIDMock(c *gin.Context) {
	id := c.Param("id")
	demand := models.Demand{
		BaseModel: models.BaseModel{
			ID: uuid.MustParse(id),
		},
		BusinessServiceCode: "PT",
		PeriodFrom:          time.Now().AddDate(0, 0, -30),
		PeriodTo:            time.Now(),
		ConsumerCode:        "PROP-001",
		Status:              models.DemandStatusActive,
		LineItems: []models.LineItem{
			{
				ID:          uuid.New(),
				TaxHeadCode: "PT_BASE",
				Amount:      5000.00,
			},
		},
	}
	c.JSON(http.StatusOK, demand)
}

func patchDemandMock(c *gin.Context) {
	var patch models.DemandPatch
	if err := c.ShouldBindJSON(&patch); err != nil {
		c.JSON(http.StatusBadRequest, []models.Error{
			{Code: "INVALID_JSON", Message: "Invalid JSON payload", Description: err.Error()},
		})
		return
	}

	demand := models.Demand{
		BaseModel: models.BaseModel{
			ID:      uuid.New(),
			Version: 2,
		},
		BusinessServiceCode: "PT",
		ConsumerCode:        "PROP-001-UPDATED",
		Status:              models.DemandStatusActive,
	}
	if patch.ConsumerCode != nil {
		demand.ConsumerCode = *patch.ConsumerCode
	}
	c.JSON(http.StatusOK, demand)
}

func freezeDemandMock(c *gin.Context) {
	demand := models.Demand{
		BaseModel: models.BaseModel{
			ID:      uuid.New(),
			Version: 2,
		},
		BusinessServiceCode: "PT",
		ConsumerCode:        "PROP-001",
		Status:              models.DemandStatusFrozen,
	}
	c.JSON(http.StatusOK, demand)
}

func cancelDemandMock(c *gin.Context) {
	var request models.CancelDemandRequest
	c.ShouldBindJSON(&request)

	demand := models.Demand{
		BaseModel: models.BaseModel{
			ID:      uuid.New(),
			Version: 2,
		},
		BusinessServiceCode: "PT",
		ConsumerCode:        "PROP-001",
		Status:              models.DemandStatusCancelled,
	}
	c.JSON(http.StatusOK, demand)
}