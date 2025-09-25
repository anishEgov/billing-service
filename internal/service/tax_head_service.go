package service

import (
	"context"
	"fmt"

	"billing-service/internal/models"
	"billing-service/internal/repository"
	"billing-service/pkg/logger"

	"gorm.io/gorm"
)

type TaxHeadService interface {
	CreateTaxHead(ctx context.Context, taxHead models.TaxHead, tenantID, userID string) (*models.TaxHead, error)
	GetTaxHeadByCode(ctx context.Context, code, tenantID string) (*models.TaxHead, error)
	SearchTaxHeads(ctx context.Context, filters repository.TaxHeadFilters) ([]models.TaxHead, error)
	UpdateTaxHead(ctx context.Context, code, tenantID, userID string, taxHead models.TaxHead) (*models.TaxHead, error)
	PatchTaxHead(ctx context.Context, code, tenantID, userID string, patch models.TaxHeadPatch) (*models.TaxHead, error)
	DeleteTaxHead(ctx context.Context, code, tenantID, userID string) error
}

type taxHeadService struct {
	repo   repository.TaxHeadRepository
	bsRepo repository.BusinessServiceRepository
	logger *logger.Logger
}

func NewTaxHeadService(repo repository.TaxHeadRepository, bsRepo repository.BusinessServiceRepository, log *logger.Logger) TaxHeadService {
	return &taxHeadService{
		repo:   repo,
		bsRepo: bsRepo,
		logger: log,
	}
}

func (s *taxHeadService) CreateTaxHead(ctx context.Context, taxHead models.TaxHead, tenantID, userID string) (*models.TaxHead, error) {
	log := logger.FromContext(ctx)
	log.Info("Tax head creation requested", "code", taxHead.Code, "tenant_id", tenantID, "user_id", userID)

	if err := s.validateTaxHead(&taxHead, tenantID); err != nil {
		log.WithError(err).Error("Tax head validation failed")
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	existing, err := s.repo.GetByCode(ctx, taxHead.Code, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing tax head: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("tax head with code %s already exists", taxHead.Code)
	}

	taxHead.TenantID = tenantID
	taxHead.CreatedBy = userID

	return s.repo.Create(ctx, taxHead)
}

func (s *taxHeadService) GetTaxHeadByCode(ctx context.Context, code, tenantID string) (*models.TaxHead, error) {
	log := logger.FromContext(ctx)
	log.Info("Getting tax head by code", "code", code, "tenant_id", tenantID)

	taxHead, err := s.repo.GetByCode(ctx, code, tenantID)
	if err != nil {
		return nil, err
	}
	if taxHead == nil {
		return nil, gorm.ErrRecordNotFound
	}

	return taxHead, nil
}

func (s *taxHeadService) SearchTaxHeads(ctx context.Context, filters repository.TaxHeadFilters) ([]models.TaxHead, error) {
	log := logger.FromContext(ctx)
	log.Info("Searching tax heads", "filters", filters)

	if filters.Limit <= 0 {
		filters.Limit = 25
	}
	if filters.Limit > 100 {
		filters.Limit = 100
	}

	return s.repo.Search(ctx, filters)
}

func (s *taxHeadService) UpdateTaxHead(ctx context.Context, code, tenantID, userID string, taxHead models.TaxHead) (*models.TaxHead, error) {
	log := logger.FromContext(ctx)
	log.Info("Updating tax head", "code", code, "tenant_id", tenantID, "user_id", userID)

	if taxHead.Code != code {
		return nil, fmt.Errorf("code in path (%s) does not match code in body (%s)", code, taxHead.Code)
	}

	if err := s.validateTaxHead(&taxHead, tenantID); err != nil {
		log.WithError(err).Error("Tax head validation failed")
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	taxHead.LastModifiedBy = &userID
	return s.repo.Update(ctx, code, tenantID, taxHead)
}

func (s *taxHeadService) PatchTaxHead(ctx context.Context, code, tenantID, userID string, patch models.TaxHeadPatch) (*models.TaxHead, error) {
	log := logger.FromContext(ctx)
	log.Info("Patching tax head", "code", code, "tenant_id", tenantID, "user_id", userID)

	if err := s.validateTaxHeadPatch(&patch, tenantID); err != nil {
		log.WithError(err).Error("Tax head patch validation failed")
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	return s.repo.Patch(ctx, code, tenantID, patch)
}

func (s *taxHeadService) DeleteTaxHead(ctx context.Context, code, tenantID, userID string) error {
	log := logger.FromContext(ctx)
	log.Info("Deleting tax head", "code", code, "tenant_id", tenantID, "user_id", userID)

	return s.repo.Delete(ctx, code, tenantID)
}

func (s *taxHeadService) validateTaxHead(taxHead *models.TaxHead, tenantID string) error {
	if taxHead.Code == "" {
		return fmt.Errorf("code is required")
	}
	if len(taxHead.Code) < 2 || len(taxHead.Code) > 64 {
		return fmt.Errorf("code must be between 2 and 64 characters")
	}
	if taxHead.Name == "" {
		return fmt.Errorf("name is required")
	}
	if len(taxHead.Name) < 2 || len(taxHead.Name) > 128 {
		return fmt.Errorf("name must be between 2 and 128 characters")
	}
	if taxHead.EffectiveFrom.IsZero() {
		return fmt.Errorf("effectiveFrom is required")
	}
	if taxHead.EffectiveTo != nil && taxHead.EffectiveTo.Before(taxHead.EffectiveFrom) {
		return fmt.Errorf("effectiveTo must be after effectiveFrom")
	}

	if taxHead.BusinessServiceCode != nil {
		ctx := context.Background()
		_, err := s.bsRepo.GetByCode(ctx, *taxHead.BusinessServiceCode, tenantID)
		if err != nil {
			return fmt.Errorf("business service %s not found", *taxHead.BusinessServiceCode)
		}
	}

	return nil
}

func (s *taxHeadService) validateTaxHeadPatch(patch *models.TaxHeadPatch, tenantID string) error {
	if patch.Name != nil && (len(*patch.Name) < 2 || len(*patch.Name) > 128) {
		return fmt.Errorf("name must be between 2 and 128 characters")
	}
	if patch.EffectiveFrom != nil && patch.EffectiveTo != nil && patch.EffectiveTo.Before(*patch.EffectiveFrom) {
		return fmt.Errorf("effectiveTo must be after effectiveFrom")
	}

	if patch.BusinessServiceCode != nil {
		ctx := context.Background()
		_, err := s.bsRepo.GetByCode(ctx, *patch.BusinessServiceCode, tenantID)
		if err != nil {
			return fmt.Errorf("business service %s not found", *patch.BusinessServiceCode)
		}
	}

	return nil
}