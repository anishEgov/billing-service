package service

import (
	"context"
	"fmt"
	"time"

	"billing-service/internal/models"
	"billing-service/internal/repository"
	"billing-service/pkg/logger"

	"gorm.io/gorm"
)

type BusinessServiceService interface {
	CreateBusinessServices(ctx context.Context, services []models.BusinessService, tenantID, userID string) ([]models.BusinessService, error)
	GetBusinessServiceByCode(ctx context.Context, code, tenantID string) (*models.BusinessService, error)
	SearchBusinessServices(ctx context.Context, filters repository.BusinessServiceFilters) ([]models.BusinessService, error)
	UpdateBusinessService(ctx context.Context, code, tenantID, userID string, service models.BusinessService) (*models.BusinessService, error)
	PatchBusinessService(ctx context.Context, code, tenantID, userID string, patch models.BusinessServicePatch) (*models.BusinessService, error)
	DeleteBusinessService(ctx context.Context, code, tenantID, userID string) error
}

type businessServiceService struct {
	repo   repository.BusinessServiceRepository
	logger *logger.Logger
}

func NewBusinessServiceService(repo repository.BusinessServiceRepository, log *logger.Logger) BusinessServiceService {
	return &businessServiceService{
		repo:   repo,
		logger: log,
	}
}

func (s *businessServiceService) CreateBusinessServices(ctx context.Context, services []models.BusinessService, tenantID, userID string) ([]models.BusinessService, error) {
	log := logger.FromContext(ctx)
	log.Info("Business service creation requested", "count", len(services), "tenant_id", tenantID, "user_id", userID)

	if len(services) == 0 {
		return nil, fmt.Errorf("at least one business service is required")
	}

	for i := range services {
		if err := s.validateBusinessService(&services[i]); err != nil {
			log.WithError(err).Error("Business service validation failed", "index", i)
			return nil, fmt.Errorf("validation failed for service at index %d: %w", i, err)
		}

		existing, err := s.repo.GetByCode(ctx, services[i].Code, tenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to check existing service: %w", err)
		}
		if existing != nil {
			return nil, fmt.Errorf("business service with code %s already exists", services[i].Code)
		}

		services[i].TenantID = tenantID
		services[i].CreatedBy = userID
	}

	return s.repo.Create(ctx, services)
}

func (s *businessServiceService) GetBusinessServiceByCode(ctx context.Context, code, tenantID string) (*models.BusinessService, error) {
	log := logger.FromContext(ctx)
	log.Info("Getting business service by code", "code", code, "tenant_id", tenantID)

	service, err := s.repo.GetByCode(ctx, code, tenantID)
	if err != nil {
		return nil, err
	}
	if service == nil {
		return nil, gorm.ErrRecordNotFound
	}

	return service, nil
}

func (s *businessServiceService) SearchBusinessServices(ctx context.Context, filters repository.BusinessServiceFilters) ([]models.BusinessService, error) {
	log := logger.FromContext(ctx)
	log.Info("Searching business services", "filters", filters)

	if filters.Limit <= 0 {
		filters.Limit = 25
	}
	if filters.Limit > 100 {
		filters.Limit = 100
	}

	return s.repo.Search(ctx, filters)
}

func (s *businessServiceService) UpdateBusinessService(ctx context.Context, code, tenantID, userID string, service models.BusinessService) (*models.BusinessService, error) {
	log := logger.FromContext(ctx)
	log.Info("Updating business service", "code", code, "tenant_id", tenantID, "user_id", userID)

	if service.Code != code {
		return nil, fmt.Errorf("code in path (%s) does not match code in body (%s)", code, service.Code)
	}

	if err := s.validateBusinessService(&service); err != nil {
		log.WithError(err).Error("Business service validation failed")
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	service.LastModifiedBy = &userID
	return s.repo.Update(ctx, code, tenantID, service)
}

func (s *businessServiceService) PatchBusinessService(ctx context.Context, code, tenantID, userID string, patch models.BusinessServicePatch) (*models.BusinessService, error) {
	log := logger.FromContext(ctx)
	log.Info("Patching business service", "code", code, "tenant_id", tenantID, "user_id", userID)

	if err := s.validateBusinessServicePatch(&patch); err != nil {
		log.WithError(err).Error("Business service patch validation failed")
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	return s.repo.Patch(ctx, code, tenantID, patch)
}

func (s *businessServiceService) DeleteBusinessService(ctx context.Context, code, tenantID, userID string) error {
	log := logger.FromContext(ctx)
	log.Info("Deleting business service", "code", code, "tenant_id", tenantID, "user_id", userID)

	return s.repo.Delete(ctx, code, tenantID)
}

func (s *businessServiceService) validateBusinessService(service *models.BusinessService) error {
	if service.Code == "" {
		return fmt.Errorf("code is required")
	}
	if len(service.Code) < 2 || len(service.Code) > 32 {
		return fmt.Errorf("code must be between 2 and 32 characters")
	}
	if service.Name == "" {
		return fmt.Errorf("name is required")
	}
	if len(service.Name) < 2 || len(service.Name) > 128 {
		return fmt.Errorf("name must be between 2 and 128 characters")
	}
	if service.Module == "" {
		return fmt.Errorf("module is required")
	}
	if service.Currency == "" {
		return fmt.Errorf("currency is required")
	}
	if len(service.Currency) != 3 {
		return fmt.Errorf("currency must be 3 characters")
	}
	if service.EffectiveFrom.IsZero() {
		return fmt.Errorf("effectiveFrom is required")
	}
	if service.EffectiveTo != nil && service.EffectiveTo.Before(service.EffectiveFrom) {
		return fmt.Errorf("effectiveTo must be after effectiveFrom")
	}
	if service.MinPayableAmount != nil && *service.MinPayableAmount < 0 {
		return fmt.Errorf("minPayableAmount must be non-negative")
	}
	if service.BillExpiryDays != nil && *service.BillExpiryDays < 0 {
		return fmt.Errorf("billExpiryDays must be non-negative")
	}

	return nil
}

func (s *businessServiceService) validateBusinessServicePatch(patch *models.BusinessServicePatch) error {
	if patch.Name != nil && (len(*patch.Name) < 2 || len(*patch.Name) > 128) {
		return fmt.Errorf("name must be between 2 and 128 characters")
	}
	if patch.MinPayableAmount != nil && *patch.MinPayableAmount < 0 {
		return fmt.Errorf("minPayableAmount must be non-negative")
	}
	if patch.BillExpiryDays != nil && *patch.BillExpiryDays < 0 {
		return fmt.Errorf("billExpiryDays must be non-negative")
	}
	if patch.EffectiveFrom != nil && patch.EffectiveTo != nil && patch.EffectiveTo.Before(*patch.EffectiveFrom) {
		return fmt.Errorf("effectiveTo must be after effectiveFrom")
	}

	return nil
}