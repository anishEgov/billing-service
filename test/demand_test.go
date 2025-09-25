package test

import (
	"bytes"
	"encoding/json"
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

type DemandTestSuite struct {
	suite.Suite
	db      *database.DB
	router  *gin.Engine
	handler *handler.DemandHandler
}

func (suite *DemandTestSuite) SetupSuite() {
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
	bsRepo := repository.NewBusinessServiceRepository(suite.db, log)
	taxRepo := repository.NewTaxHeadRepository(suite.db, log)
	demandRepo := repository.NewDemandRepository(suite.db, log)

	bsService := service.NewBusinessServiceService(bsRepo, log)
	taxService := service.NewTaxHeadService(taxRepo, bsRepo, log)
	demandService := service.NewDemandService(demandRepo, bsRepo, taxRepo, log)

	suite.handler = handler.NewDemandHandler(demandService, log)

	suite.router = gin.New()
	suite.router.Use(middleware.HeadersMiddleware())
	suite.router.Use(middleware.AuthMiddleware())
	suite.router.Use(middleware.TenantMiddleware())

	v1 := suite.router.Group("/billing/v3")
	v1.POST("/demands", suite.handler.CreateDemands)
	v1.PUT("/demands", suite.handler.UpdateDemands)
	v1.GET("/demands", suite.handler.SearchDemands)
	v1.GET("/demands/:id", suite.handler.GetDemandByID)
	v1.PATCH("/demands/:id", suite.handler.PatchDemand)
	v1.POST("/demands/:id:freeze", suite.handler.FreezeDemand)
	v1.POST("/demands/:id:cancel", suite.handler.CancelDemand)

	bsHandler := handler.NewBusinessServiceHandler(bsService, log)
	taxHandler := handler.NewTaxHeadHandler(taxService, log)
	v1.POST("/business-services", bsHandler.CreateBusinessServices)
	v1.POST("/tax-heads", taxHandler.CreateTaxHead)
}

func (suite *DemandTestSuite) TearDownSuite() {
	if suite.db != nil {
		suite.db.Close()
	}
}

func (suite *DemandTestSuite) SetupTest() {
	if suite.db != nil {
		suite.db.Exec("TRUNCATE TABLE line_items CASCADE")
		suite.db.Exec("TRUNCATE TABLE demands CASCADE")
		suite.db.Exec("TRUNCATE TABLE tax_heads CASCADE")
		suite.db.Exec("TRUNCATE TABLE business_services CASCADE")
	}

	suite.setupTestData()
}

func (suite *DemandTestSuite) setupTestData() {
	businessService := models.BusinessService{
		Code:          "PT",
		Name:          "Property Tax",
		Module:        "PT",
		Currency:      "INR",
		EffectiveFrom: time.Now().AddDate(0, 0, -1),
		IsActive:      true,
	}

	body, _ := json.Marshal([]models.BusinessService{businessService})
	req := httptest.NewRequest("POST", "/billing/v3/business-services", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("X-Tenant-ID", "test-tenant")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)
	suite.Require().Equal(http.StatusCreated, w.Code)

	taxHead := models.TaxHead{
		Code:                "PT_BASE",
		Name:                "Property Tax Base",
		BusinessServiceCode: &businessService.Code,
		EffectiveFrom:       time.Now().AddDate(0, 0, -1),
		IsActive:            true,
	}

	body, _ = json.Marshal(taxHead)
	req = httptest.NewRequest("POST", "/billing/v3/tax-heads", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("X-Tenant-ID", "test-tenant")

	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)
	suite.Require().Equal(http.StatusCreated, w.Code)
}

func (suite *DemandTestSuite) TestCreateDemands() {
	demands := []models.Demand{
		{
			BusinessServiceCode: "PT",
			PeriodFrom:          time.Now().AddDate(0, 0, -30),
			PeriodTo:            time.Now(),
			ConsumerCode:        "PROP-001",
			LineItems: []models.LineItem{
				{
					TaxHeadCode: "PT_BASE",
					Amount:      5000.00,
				},
			},
			Status: models.DemandStatusActive,
		},
	}

	body, _ := json.Marshal(demands)
	req := httptest.NewRequest("POST", "/billing/v3/demands", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("X-Tenant-ID", "test-tenant")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusCreated, w.Code)

	var response []models.Demand
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), response, 1)
	assert.Equal(suite.T(), "PT", response[0].BusinessServiceCode)
	assert.Equal(suite.T(), "PROP-001", response[0].ConsumerCode)
	assert.Len(suite.T(), response[0].LineItems, 1)
}

func (suite *DemandTestSuite) TestSearchDemands() {
	demands := []models.Demand{
		{
			BusinessServiceCode: "PT",
			PeriodFrom:          time.Now().AddDate(0, 0, -30),
			PeriodTo:            time.Now(),
			ConsumerCode:        "PROP-001",
			LineItems: []models.LineItem{
				{
					TaxHeadCode: "PT_BASE",
					Amount:      5000.00,
				},
			},
			Status: models.DemandStatusActive,
		},
		{
			BusinessServiceCode: "PT",
			PeriodFrom:          time.Now().AddDate(0, 0, -60),
			PeriodTo:            time.Now().AddDate(0, 0, -30),
			ConsumerCode:        "PROP-002",
			LineItems: []models.LineItem{
				{
					TaxHeadCode: "PT_BASE",
					Amount:      3000.00,
				},
			},
			Status: models.DemandStatusDraft,
		},
	}

	suite.createTestDemands(demands)

	req := httptest.NewRequest("GET", "/billing/v3/demands?status=ACTIVE", nil)
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("X-Tenant-ID", "test-tenant")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response []models.Demand
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), response, 1)
	assert.Equal(suite.T(), models.DemandStatusActive, response[0].Status)
}

func (suite *DemandTestSuite) TestGetDemandByID() {
	demands := []models.Demand{
		{
			BusinessServiceCode: "PT",
			PeriodFrom:          time.Now().AddDate(0, 0, -30),
			PeriodTo:            time.Now(),
			ConsumerCode:        "PROP-001",
			LineItems: []models.LineItem{
				{
					TaxHeadCode: "PT_BASE",
					Amount:      5000.00,
				},
			},
			Status: models.DemandStatusActive,
		},
	}

	createdDemands := suite.createTestDemands(demands)
	demandID := createdDemands[0].ID.String()

	req := httptest.NewRequest("GET", "/billing/v3/demands/"+demandID, nil)
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("X-Tenant-ID", "test-tenant")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response models.Demand
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), demandID, response.ID.String())
	assert.Equal(suite.T(), "PROP-001", response.ConsumerCode)
}

func (suite *DemandTestSuite) TestPatchDemand() {
	demands := []models.Demand{
		{
			BusinessServiceCode: "PT",
			PeriodFrom:          time.Now().AddDate(0, 0, -30),
			PeriodTo:            time.Now(),
			ConsumerCode:        "PROP-001",
			LineItems: []models.LineItem{
				{
					TaxHeadCode: "PT_BASE",
					Amount:      5000.00,
				},
			},
			Status: models.DemandStatusActive,
		},
	}

	createdDemands := suite.createTestDemands(demands)
	demandID := createdDemands[0].ID.String()

	patch := models.DemandPatch{
		ConsumerCode: &[]string{"PROP-001-UPDATED"}[0],
		LineItems: []models.LineItem{
			{
				TaxHeadCode: "PT_BASE",
				Amount:      6000.00,
			},
		},
	}

	body, _ := json.Marshal(patch)
	req := httptest.NewRequest("PATCH", "/billing/v3/demands/"+demandID, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("X-Tenant-ID", "test-tenant")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response models.Demand
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "PROP-001-UPDATED", response.ConsumerCode)
	assert.Equal(suite.T(), 6000.00, response.LineItems[0].Amount)
}

func (suite *DemandTestSuite) TestFreezeDemand() {
	demands := []models.Demand{
		{
			BusinessServiceCode: "PT",
			PeriodFrom:          time.Now().AddDate(0, 0, -30),
			PeriodTo:            time.Now(),
			ConsumerCode:        "PROP-001",
			LineItems: []models.LineItem{
				{
					TaxHeadCode: "PT_BASE",
					Amount:      5000.00,
				},
			},
			Status: models.DemandStatusActive,
		},
	}

	createdDemands := suite.createTestDemands(demands)
	demandID := createdDemands[0].ID.String()

	req := httptest.NewRequest("POST", "/billing/v3/demands/"+demandID+":freeze", nil)
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("X-Tenant-ID", "test-tenant")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response models.Demand
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), models.DemandStatusFrozen, response.Status)
}

func (suite *DemandTestSuite) TestCancelDemand() {
	demands := []models.Demand{
		{
			BusinessServiceCode: "PT",
			PeriodFrom:          time.Now().AddDate(0, 0, -30),
			PeriodTo:            time.Now(),
			ConsumerCode:        "PROP-001",
			LineItems: []models.LineItem{
				{
					TaxHeadCode: "PT_BASE",
					Amount:      5000.00,
				},
			},
			Status: models.DemandStatusActive,
		},
	}

	createdDemands := suite.createTestDemands(demands)
	demandID := createdDemands[0].ID.String()

	cancelRequest := models.CancelDemandRequest{
		ReasonCode: &[]string{"WRONG_ASSESSMENT"}[0],
		Note:       &[]string{"Assessment was incorrect"}[0],
	}

	body, _ := json.Marshal(cancelRequest)
	req := httptest.NewRequest("POST", "/billing/v3/demands/"+demandID+":cancel", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("X-Tenant-ID", "test-tenant")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response models.Demand
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), models.DemandStatusCancelled, response.Status)
}

func (suite *DemandTestSuite) createTestDemands(demands []models.Demand) []models.Demand {
	body, _ := json.Marshal(demands)
	req := httptest.NewRequest("POST", "/billing/v3/demands", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-token")
	req.Header.Set("X-Tenant-ID", "test-tenant")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)
	suite.Require().Equal(http.StatusCreated, w.Code)

	var response []models.Demand
	err := json.Unmarshal(w.Body.Bytes(), &response)
	suite.Require().NoError(err)
	return response
}

func TestDemandTestSuite(t *testing.T) {
	suite.Run(t, new(DemandTestSuite))
}