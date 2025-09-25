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

type DemandService interface {
	CreateDemands(ctx context.Context, demands []models.Demand, tenantID, userID string) ([]models.Demand, error)
	UpdateDemands(ctx context.Context, demands []models.Demand, tenantID, userID string) ([]models.Demand, error)
	GetDemandByID(ctx context.Context, id, tenantID string) (*models.Demand, error)
	SearchDemands(ctx context.Context, params models.DemandSearchParams, tenantID string) ([]models.Demand, error)
	PatchDemand(ctx context.Context, id, tenantID, userID string, patch models.DemandPatch) (*models.Demand, error)
	FreezeDemand(ctx context.Context, id, tenantID, userID string) (*models.Demand, error)
	CancelDemand(ctx context.Context, id, tenantID, userID string, request models.CancelDemandRequest) (*models.Demand, error)
}

type demandService struct {
	repo       repository.DemandRepository
	bsRepo     repository.BusinessServiceRepository
	taxRepo    repository.TaxHeadRepository
	logger     *logger.Logger
}

func NewDemandService(
	repo repository.DemandRepository,
	bsRepo repository.BusinessServiceRepository,
	taxRepo repository.TaxHeadRepository,
	log *logger.Logger,
) DemandService {
	return &demandService{
		repo:       repo,
		bsRepo:     bsRepo,
		taxRepo:    taxRepo,
		logger:     log,
	}
}

func (s *demandService) CreateDemands(ctx context.Context, demands []models.Demand, tenantID, userID string) ([]models.Demand, error) {
	log := logger.FromContext(ctx)
	log.Info("Demand creation requested", "count", len(demands), "tenant_id", tenantID, "user_id", userID)

	if len(demands) == 0 {
		return nil, fmt.Errorf("at least one demand is required")
	}

	for i := range demands {
		if err := s.validateDemand(ctx, &demands[i], tenantID); err != nil {
			log.WithError(err).Error("Demand validation failed", "index", i)
			return nil, fmt.Errorf("validation failed for demand at index %d: %w", i, err)
		}

		demands[i].TenantID = tenantID
		demands[i].CreatedBy = userID
	}

	return s.repo.Create(ctx, demands)
}

func (s *demandService) UpdateDemands(ctx context.Context, demands []models.Demand, tenantID, userID string) ([]models.Demand, error) {
	log := logger.FromContext(ctx)
	log.Info("Demand update requested", "count", len(demands), "tenant_id", tenantID, "user_id", userID)

	if len(demands) == 0 {
		return nil, fmt.Errorf("at least one demand is required")
	}

	for i := range demands {
		if demands[i].ID.String() == "" {
			return nil, fmt.Errorf("demand at index %d is missing ID", i)
		}

		if err := s.validateDemand(ctx, &demands[i], tenantID); err != nil {
			log.WithError(err).Error("Demand validation failed", "index", i)
			return nil, fmt.Errorf("validation failed for demand at index %d: %w", i, err)
		}

		demands[i].TenantID = tenantID
		demands[i].LastModifiedBy = &userID
	}

	return s.repo.Update(ctx, demands)
}

func (s *demandService) GetDemandByID(ctx context.Context, id, tenantID string) (*models.Demand, error) {
	log := logger.FromContext(ctx)
	log.Info("Getting demand by ID", "id", id, "tenant_id", tenantID)

	demand, err := s.repo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if demand == nil {
		return nil, gorm.ErrRecordNotFound
	}

	return demand, nil
}

func (s *demandService) SearchDemands(ctx context.Context, params models.DemandSearchParams, tenantID string) ([]models.Demand, error) {
	log := logger.FromContext(ctx)
	log.Info("Searching demands", "params", params, "tenant_id", tenantID)

	if params.Limit <= 0 {
		params.Limit = 25
	}
	if params.Limit > 100 {
		params.Limit = 100
	}

	return s.repo.Search(ctx, params, tenantID)
}

func (s *demandService) PatchDemand(ctx context.Context, id, tenantID, userID string, patch models.DemandPatch) (*models.Demand, error) {
	log := logger.FromContext(ctx)
	log.Info("Patching demand", "id", id, "tenant_id", tenantID, "user_id", userID)

	if err := s.validateDemandPatch(ctx, &patch, tenantID); err != nil {
		log.WithError(err).Error("Demand patch validation failed")
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	return s.repo.Patch(ctx, id, tenantID, patch)
}

func (s *demandService) FreezeDemand(ctx context.Context, id, tenantID, userID string) (*models.Demand, error) {
	log := logger.FromContext(ctx)
	log.Info("Freezing demand", "id", id, "tenant_id", tenantID, "user_id", userID)

	return s.repo.Freeze(ctx, id, tenantID)
}

func (s *demandService) CancelDemand(ctx context.Context, id, tenantID, userID string, request models.CancelDemandRequest) (*models.Demand, error) {
	log := logger.FromContext(ctx)
	log.Info("Cancelling demand", "id", id, "tenant_id", tenantID, "user_id", userID)

	return s.repo.Cancel(ctx, id, tenantID, request)
}

func (s *demandService) validateDemand(ctx context.Context, demand *models.Demand, tenantID string) error {
	if demand.BusinessServiceCode == "" {
		return fmt.Errorf("businessServiceCode is required")
	}
	if len(demand.BusinessServiceCode) < 2 || len(demand.BusinessServiceCode) > 32 {
		return fmt.Errorf("businessServiceCode must be between 2 and 32 characters")
	}
	if demand.ConsumerCode == "" {
		return fmt.Errorf("consumerCode is required")
	}
	if len(demand.ConsumerCode) < 2 || len(demand.ConsumerCode) > 64 {
		return fmt.Errorf("consumerCode must be between 2 and 64 characters")
	}
	if demand.PeriodFrom.IsZero() {
		return fmt.Errorf("periodFrom is required")
	}
	if demand.PeriodTo.IsZero() {
		return fmt.Errorf("periodTo is required")
	}
	if demand.PeriodTo.Before(demand.PeriodFrom) {
		return fmt.Errorf("periodTo must be on or after periodFrom")
	}
	if len(demand.LineItems) == 0 {
		return fmt.Errorf("at least one line item is required")
	}
	if len(demand.LineItems) > 200 {
		return fmt.Errorf("maximum 200 line items allowed")
	}

	_, err := s.bsRepo.GetByCode(ctx, demand.BusinessServiceCode, tenantID)
	if err != nil {
		return fmt.Errorf("business service %s not found", demand.BusinessServiceCode)
	}

	taxHeadCodes := make(map[string]bool)
	for i, item := range demand.LineItems {
		if err := s.validateLineItem(&item, i); err != nil {
			return err
		}

		if taxHeadCodes[item.TaxHeadCode] {
			return fmt.Errorf("duplicate tax head code %s in line items", item.TaxHeadCode)
		}
		taxHeadCodes[item.TaxHeadCode] = true

		taxHead, err := s.taxRepo.GetByCode(ctx, item.TaxHeadCode, tenantID)
		if err != nil || taxHead == nil {
			return fmt.Errorf("tax head %s not found", item.TaxHeadCode)
		}
		if !taxHead.IsActive {
			return fmt.Errorf("tax head %s is not active", item.TaxHeadCode)
		}
	}

	return nil
}

func (s *demandService) validateLineItem(item *models.LineItem, index int) error {
	if item.TaxHeadCode == "" {
		return fmt.Errorf("line item at index %d: taxHeadCode is required", index)
	}
	if len(item.TaxHeadCode) < 2 || len(item.TaxHeadCode) > 64 {
		return fmt.Errorf("line item at index %d: taxHeadCode must be between 2 and 64 characters", index)
	}
	if item.Amount < -1000000000 || item.Amount > 1000000000 {
		return fmt.Errorf("line item at index %d: amount must be between -1000000000 and 1000000000", index)
	}
	if item.CollectionAmount < 0 || item.CollectionAmount > 1000000000 {
		return fmt.Errorf("line item at index %d: collectionAmount must be between 0 and 1000000000", index)
	}
	if item.Amount < 0 && item.CollectionAmount != 0 {
		return fmt.Errorf("line item at index %d: collectionAmount must be 0 for negative amounts", index)
	}
	if item.Amount >= 0 && item.CollectionAmount > item.Amount {
		return fmt.Errorf("line item at index %d: collectionAmount cannot exceed amount for positive amounts", index)
	}

	return nil
}

func (s *demandService) validateDemandPatch(ctx context.Context, patch *models.DemandPatch, tenantID string) error {
	if patch.ConsumerCode != nil && (len(*patch.ConsumerCode) < 2 || len(*patch.ConsumerCode) > 64) {
		return fmt.Errorf("consumerCode must be between 2 and 64 characters")
	}

	if patch.LineItems != nil {
		if len(patch.LineItems) == 0 {
			return fmt.Errorf("at least one line item is required")
		}
		if len(patch.LineItems) > 200 {
			return fmt.Errorf("maximum 200 line items allowed")
		}

		taxHeadCodes := make(map[string]bool)
		for i, item := range patch.LineItems {
			if err := s.validateLineItem(&item, i); err != nil {
				return err
			}

			if taxHeadCodes[item.TaxHeadCode] {
				return fmt.Errorf("duplicate tax head code %s in line items", item.TaxHeadCode)
			}
			taxHeadCodes[item.TaxHeadCode] = true

			taxHead, err := s.taxRepo.GetByCode(ctx, item.TaxHeadCode, tenantID)
			if err != nil || taxHead == nil {
				return fmt.Errorf("tax head %s not found", item.TaxHeadCode)
			}
			if !taxHead.IsActive {
				return fmt.Errorf("tax head %s is not active", item.TaxHeadCode)
			}
		}
	}

	return nil
}