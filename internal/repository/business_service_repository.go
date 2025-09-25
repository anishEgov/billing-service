package repository

import (
	"context"
	"time"

	"billing-service/internal/models"
	"billing-service/pkg/database"
	"billing-service/pkg/logger"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BusinessServiceRepository interface {
	Create(ctx context.Context, services []models.BusinessService) ([]models.BusinessService, error)
	GetByCode(ctx context.Context, code, tenantID string) (*models.BusinessService, error)
	Search(ctx context.Context, filters BusinessServiceFilters) ([]models.BusinessService, error)
	Update(ctx context.Context, code, tenantID string, service models.BusinessService) (*models.BusinessService, error)
	Patch(ctx context.Context, code, tenantID string, patch models.BusinessServicePatch) (*models.BusinessService, error)
	Delete(ctx context.Context, code, tenantID string) error
}

type BusinessServiceFilters struct {
	Code        *string
	Module      *string
	IsActive    *bool
	EffectiveOn *time.Time
	TenantID    string
	Limit       int
	Offset      int
}

type businessServiceRepository struct {
	db     *database.DB
	logger *logger.Logger
}

func NewBusinessServiceRepository(db *database.DB, log *logger.Logger) BusinessServiceRepository {
	return &businessServiceRepository{
		db:     db,
		logger: log,
	}
}

func (r *businessServiceRepository) Create(ctx context.Context, services []models.BusinessService) ([]models.BusinessService, error) {
	log := logger.FromContext(ctx)
	log.Info("Creating business services", "count", len(services))

	for i := range services {
		services[i].ID = uuid.New()
		services[i].CreatedTime = time.Now()
		services[i].Version = 1
	}

	if err := r.db.WithContext(ctx).Create(&services).Error; err != nil {
		log.WithError(err).Error("Failed to create business services")
		return nil, err
	}

	log.Info("Successfully created business services", "count", len(services))
	return services, nil
}

func (r *businessServiceRepository) GetByCode(ctx context.Context, code, tenantID string) (*models.BusinessService, error) {
	log := logger.FromContext(ctx)
	log.Info("Fetching business service by code", "code", code, "tenant_id", tenantID)

	var service models.BusinessService
	err := r.db.WithContext(ctx).
		Where("code = ? AND tenant_id = ?", code, tenantID).
		First(&service).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Info("Business service not found", "code", code)
			return nil, nil
		}
		log.WithError(err).Error("Failed to fetch business service")
		return nil, err
	}

	log.Info("Successfully fetched business service", "code", code)
	return &service, nil
}

func (r *businessServiceRepository) Search(ctx context.Context, filters BusinessServiceFilters) ([]models.BusinessService, error) {
	log := logger.FromContext(ctx)
	log.Info("Searching business services", "filters", filters)

	query := r.db.WithContext(ctx).Where("tenant_id = ?", filters.TenantID)

	if filters.Code != nil {
		query = query.Where("code = ?", *filters.Code)
	}
	if filters.Module != nil {
		query = query.Where("module = ?", *filters.Module)
	}
	if filters.IsActive != nil {
		query = query.Where("is_active = ?", *filters.IsActive)
	}
	if filters.EffectiveOn != nil {
		query = query.Where("effective_from <= ? AND (effective_to IS NULL OR effective_to > ?)",
			*filters.EffectiveOn, *filters.EffectiveOn)
	}

	var services []models.BusinessService
	err := query.Order("created_time DESC").
		Limit(filters.Limit).
		Offset(filters.Offset).
		Find(&services).Error

	if err != nil {
		log.WithError(err).Error("Failed to search business services")
		return nil, err
	}

	log.Info("Successfully searched business services", "count", len(services))
	return services, nil
}

func (r *businessServiceRepository) Update(ctx context.Context, code, tenantID string, service models.BusinessService) (*models.BusinessService, error) {
	log := logger.FromContext(ctx)
	log.Info("Updating business service", "code", code, "tenant_id", tenantID)

	existing, err := r.GetByCode(ctx, code, tenantID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, gorm.ErrRecordNotFound
	}

	service.ID = existing.ID
	service.TenantID = tenantID
	service.CreatedBy = existing.CreatedBy
	service.CreatedTime = existing.CreatedTime
	service.Version = existing.Version + 1
	service.LastModifiedTime = &[]time.Time{time.Now()}[0]

	if err := r.db.WithContext(ctx).Save(&service).Error; err != nil {
		log.WithError(err).Error("Failed to update business service")
		return nil, err
	}

	log.Info("Successfully updated business service", "code", code)
	return &service, nil
}

func (r *businessServiceRepository) Patch(ctx context.Context, code, tenantID string, patch models.BusinessServicePatch) (*models.BusinessService, error) {
	log := logger.FromContext(ctx)
	log.Info("Patching business service", "code", code, "tenant_id", tenantID)

	existing, err := r.GetByCode(ctx, code, tenantID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, gorm.ErrRecordNotFound
	}

	updates := make(map[string]interface{})
	if patch.Name != nil {
		updates["name"] = *patch.Name
	}
	if patch.CollectionMode != nil {
		updates["collection_mode"] = *patch.CollectionMode
	}
	if patch.AllowedPaymentModes != nil {
		updates["allowed_payment_modes"] = *patch.AllowedPaymentModes
	}
	if patch.BillExpiryDays != nil {
		updates["bill_expiry_days"] = *patch.BillExpiryDays
	}
	if patch.MinPayableAmount != nil {
		updates["min_payable_amount"] = *patch.MinPayableAmount
	}
	if patch.RoundingRuleCode != nil {
		updates["rounding_rule_code"] = *patch.RoundingRuleCode
	}
	if patch.EffectiveFrom != nil {
		updates["effective_from"] = *patch.EffectiveFrom
	}
	if patch.EffectiveTo != nil {
		updates["effective_to"] = *patch.EffectiveTo
	}
	if patch.IsActive != nil {
		updates["is_active"] = *patch.IsActive
	}

	updates["version"] = existing.Version + 1
	updates["last_modified_time"] = time.Now()

	if err := r.db.WithContext(ctx).
		Model(existing).
		Where("code = ? AND tenant_id = ?", code, tenantID).
		Updates(updates).Error; err != nil {
		log.WithError(err).Error("Failed to patch business service")
		return nil, err
	}

	return r.GetByCode(ctx, code, tenantID)
}

func (r *businessServiceRepository) Delete(ctx context.Context, code, tenantID string) error {
	log := logger.FromContext(ctx)
	log.Info("Soft deleting business service", "code", code, "tenant_id", tenantID)

	result := r.db.WithContext(ctx).
		Model(&models.BusinessService{}).
		Where("code = ? AND tenant_id = ?", code, tenantID).
		Updates(map[string]interface{}{
			"is_active":           false,
			"last_modified_time": time.Now(),
			"version":            gorm.Expr("version + 1"),
		})

	if result.Error != nil {
		log.WithError(result.Error).Error("Failed to soft delete business service")
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	log.Info("Successfully soft deleted business service", "code", code)
	return nil
}