package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"billing-service/internal/config"
	"billing-service/internal/handler"
	"billing-service/internal/middleware"
	"billing-service/internal/models"
	"billing-service/internal/repository"
	"billing-service/internal/service"
	"billing-service/pkg/database"
	"billing-service/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type BusinessServiceTestSuite struct {
	suite.Suite
	db      *database.DB
	router  *gin.Engine
	handler *handler.BusinessServiceHandler
}

func (suite *BusinessServiceTestSuite) SetupSuite() {
	gin.SetMode(gin.TestMode)

	cfg := &config.DatabaseConfig{
		Host:         "localhost",
		Port:         "5432",
		User:         "billing_user",
		Password:     "billing_pass",
		DBName:       "billing_test_db",
		SSLMode:      "disable",
		MaxOpenConns: 5,
		MaxIdleConns: 2,
		MaxLifetime:  300,
	}

	var err error
	suite.db, err = database.NewPostgresDB(cfg)
	if err != nil {
		suite.T().Skip("Database not available, skipping integration tests")
		return
	}

	err = suite.db.AutoMigrate()
	suite.Require().NoError(err)

	log := logger.New(logger.LevelInfo)
	repo := repository.NewBusinessServiceRepository(suite.db, log)
	svc := service.NewBusinessServiceService(repo, log)
	suite.handler = handler.NewBusinessServiceHandler(svc, log)

	suite.router = gin.New()
	suite.router.Use(middleware.HeadersMiddleware())
	suite.router.Use(middleware.AuthMiddleware())
	suite.router.Use(middleware.TenantMiddleware())

	v1 := suite.router.Group("/billing/v3")
	v1.POST("/business-services", suite.handler.CreateBusinessServices)
	v1.GET("/business-services", suite.handler.SearchBusinessServices)
	v1.GET("/business-services/:code", suite.handler.GetBusinessServiceByCode)
	v1.PUT("/business-services/:code", suite.handler.UpdateBusinessService)
	v1.PATCH("/business-services/:code", suite.handler.PatchBusinessService)
	v1.DELETE("/business-services/:code", suite.handler.DeleteBusinessService)
}

func (suite *BusinessServiceTestSuite) TearDownSuite() {
	if suite.db != nil {
		suite.db.Close()
	}
}

func (suite *BusinessServiceTestSuite) SetupTest() {
	if suite.db != nil {
		suite.db.Exec("TRUNCATE TABLE business_services CASCADE")
	}
}

func (suite *BusinessServiceTestSuite) TestCreateBusinessServices() {
	services := []models.BusinessService{
		{
			Code:          "PT",
			Name:          "Property Tax",
			Module:        "PT",
			Currency:      "INR",
			EffectiveFrom: time.Now(),
			IsActive:      true,
		},
		{
			Code:          "TL",
			Name:          "Trade License",
			Module:        "TL",
			Currency:      "INR",
			EffectiveFrom: time.Now(),
			IsActive:      true,
		},
	}

	body, _ := json.Marshal(services)
	req := httptest.NewRequest("POST", "/billing/v3/business-services", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("X-Tenant-ID", "test-tenant")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusCreated, w.Code)

	var response []models.BusinessService
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), response, 2)
	assert.Equal(suite.T(), "PT", response[0].Code)
	assert.Equal(suite.T(), "TL", response[1].Code)
}

func (suite *BusinessServiceTestSuite) TestGetBusinessServiceByCode() {
	service := models.BusinessService{
		Code:          "PT",
		Name:          "Property Tax",
		Module:        "PT",
		Currency:      "INR",
		EffectiveFrom: time.Now(),
		IsActive:      true,
	}

	suite.createTestBusinessService(service)

	req := httptest.NewRequest("GET", "/billing/v3/business-services/PT", nil)
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("X-Tenant-ID", "test-tenant")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response models.BusinessService
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "PT", response.Code)
	assert.Equal(suite.T(), "Property Tax", response.Name)
}

func (suite *BusinessServiceTestSuite) TestGetBusinessServiceByCode_NotFound() {
	req := httptest.NewRequest("GET", "/billing/v3/business-services/NONEXISTENT", nil)
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("X-Tenant-ID", "test-tenant")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusNotFound, w.Code)
}

func (suite *BusinessServiceTestSuite) TestSearchBusinessServices() {
	services := []models.BusinessService{
		{
			Code:          "PT",
			Name:          "Property Tax",
			Module:        "PT",
			Currency:      "INR",
			EffectiveFrom: time.Now(),
			IsActive:      true,
		},
		{
			Code:          "TL",
			Name:          "Trade License",
			Module:        "TL",
			Currency:      "INR",
			EffectiveFrom: time.Now(),
			IsActive:      false,
		},
	}

	for _, service := range services {
		suite.createTestBusinessService(service)
	}

	req := httptest.NewRequest("GET", "/billing/v3/business-services?isActive=true", nil)
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("X-Tenant-ID", "test-tenant")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response []models.BusinessService
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), response, 1)
	assert.Equal(suite.T(), "PT", response[0].Code)
}

func (suite *BusinessServiceTestSuite) TestUpdateBusinessService() {
	original := models.BusinessService{
		Code:          "PT",
		Name:          "Property Tax",
		Module:        "PT",
		Currency:      "INR",
		EffectiveFrom: time.Now(),
		IsActive:      true,
	}

	suite.createTestBusinessService(original)

	updated := original
	updated.Name = "Updated Property Tax"
	updated.IsActive = false

	body, _ := json.Marshal(updated)
	req := httptest.NewRequest("PUT", "/billing/v3/business-services/PT", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("X-Tenant-ID", "test-tenant")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response models.BusinessService
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Updated Property Tax", response.Name)
	assert.False(suite.T(), response.IsActive)
}

func (suite *BusinessServiceTestSuite) TestPatchBusinessService() {
	original := models.BusinessService{
		Code:          "PT",
		Name:          "Property Tax",
		Module:        "PT",
		Currency:      "INR",
		EffectiveFrom: time.Now(),
		IsActive:      true,
	}

	suite.createTestBusinessService(original)

	patch := models.BusinessServicePatch{
		Name:     &[]string{"Patched Property Tax"}[0],
		IsActive: &[]bool{false}[0],
	}

	body, _ := json.Marshal(patch)
	req := httptest.NewRequest("PATCH", "/billing/v3/business-services/PT", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("X-Tenant-ID", "test-tenant")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response models.BusinessService
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Patched Property Tax", response.Name)
	assert.False(suite.T(), response.IsActive)
}

func (suite *BusinessServiceTestSuite) TestDeleteBusinessService() {
	service := models.BusinessService{
		Code:          "PT",
		Name:          "Property Tax",
		Module:        "PT",
		Currency:      "INR",
		EffectiveFrom: time.Now(),
		IsActive:      true,
	}

	suite.createTestBusinessService(service)

	req := httptest.NewRequest("DELETE", "/billing/v3/business-services/PT", nil)
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("X-Tenant-ID", "test-tenant")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusNoContent, w.Code)

	getReq := httptest.NewRequest("GET", "/billing/v3/business-services/PT", nil)
	getReq.Header.Set("Authorization", "Bearer test-token")
	getReq.Header.Set("X-Tenant-ID", "test-tenant")

	getW := httptest.NewRecorder()
	suite.router.ServeHTTP(getW, getReq)

	var response models.BusinessService
	json.Unmarshal(getW.Body.Bytes(), &response)
	assert.False(suite.T(), response.IsActive)
}

func (suite *BusinessServiceTestSuite) createTestBusinessService(service models.BusinessService) {
	body, _ := json.Marshal([]models.BusinessService{service})
	req := httptest.NewRequest("POST", "/billing/v3/business-services", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("X-Tenant-ID", "test-tenant")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)
	suite.Require().Equal(http.StatusCreated, w.Code)
}

func TestBusinessServiceTestSuite(t *testing.T) {
	suite.Run(t, new(BusinessServiceTestSuite))
}