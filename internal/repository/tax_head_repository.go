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

type TaxHeadRepository interface {
	Create(ctx context.Context, taxHead models.TaxHead) (*models.TaxHead, error)
	GetByCode(ctx context.Context, code, tenantID string) (*models.TaxHead, error)
	Search(ctx context.Context, filters TaxHeadFilters) ([]models.TaxHead, error)
	Update(ctx context.Context, code, tenantID string, taxHead models.TaxHead) (*models.TaxHead, error)
	Patch(ctx context.Context, code, tenantID string, patch models.TaxHeadPatch) (*models.TaxHead, error)
	Delete(ctx context.Context, code, tenantID string) error
}

type TaxHeadFilters struct {
	Code                *string
	Category            *models.TaxHeadCategory
	IsActive            *bool
	BusinessServiceCode *string
	TenantID            string
	Limit               int
	Offset              int
}

type taxHeadRepository struct {
	db     *database.DB
	logger *logger.Logger
}

func NewTaxHeadRepository(db *database.DB, log *logger.Logger) TaxHeadRepository {
	return &taxHeadRepository{
		db:     db,
		logger: log,
	}
}

func (r *taxHeadRepository) Create(ctx context.Context, taxHead models.TaxHead) (*models.TaxHead, error) {
	log := logger.FromContext(ctx)
	log.Info("Creating tax head", "code", taxHead.Code)

	taxHead.ID = uuid.New()
	taxHead.CreatedTime = time.Now()
	taxHead.Version = 1

	if err := r.db.WithContext(ctx).Create(&taxHead).Error; err != nil {
		log.WithError(err).Error("Failed to create tax head")
		return nil, err
	}

	log.Info("Successfully created tax head", "code", taxHead.Code)
	return &taxHead, nil
}

func (r *taxHeadRepository) GetByCode(ctx context.Context, code, tenantID string) (*models.TaxHead, error) {
	log := logger.FromContext(ctx)
	log.Info("Fetching tax head by code", "code", code, "tenant_id", tenantID)

	var taxHead models.TaxHead
	err := r.db.WithContext(ctx).
		Where("code = ? AND tenant_id = ?", code, tenantID).
		First(&taxHead).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Info("Tax head not found", "code", code)
			return nil, nil
		}
		log.WithError(err).Error("Failed to fetch tax head")
		return nil, err
	}

	log.Info("Successfully fetched tax head", "code", code)
	return &taxHead, nil
}

func (r *taxHeadRepository) Search(ctx context.Context, filters TaxHeadFilters) ([]models.TaxHead, error) {
	log := logger.FromContext(ctx)
	log.Info("Searching tax heads", "filters", filters)

	query := r.db.WithContext(ctx).Where("tenant_id = ?", filters.TenantID)

	if filters.Code != nil {
		query = query.Where("code = ?", *filters.Code)
	}
	if filters.Category != nil {
		query = query.Where("category = ?", *filters.Category)
	}
	if filters.IsActive != nil {
		query = query.Where("is_active = ?", *filters.IsActive)
	}
	if filters.BusinessServiceCode != nil {
		query = query.Where("business_service_code = ?", *filters.BusinessServiceCode)
	}

	var taxHeads []models.TaxHead
	err := query.Order("created_time DESC").
		Limit(filters.Limit).
		Offset(filters.Offset).
		Find(&taxHeads).Error

	if err != nil {
		log.WithError(err).Error("Failed to search tax heads")
		return nil, err
	}

	log.Info("Successfully searched tax heads", "count", len(taxHeads))
	return taxHeads, nil
}

func (r *taxHeadRepository) Update(ctx context.Context, code, tenantID string, taxHead models.TaxHead) (*models.TaxHead, error) {
	log := logger.FromContext(ctx)
	log.Info("Updating tax head", "code", code, "tenant_id", tenantID)

	existing, err := r.GetByCode(ctx, code, tenantID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, gorm.ErrRecordNotFound
	}

	taxHead.ID = existing.ID
	taxHead.TenantID = tenantID
	taxHead.CreatedBy = existing.CreatedBy
	taxHead.CreatedTime = existing.CreatedTime
	taxHead.Version = existing.Version + 1
	taxHead.LastModifiedTime = &[]time.Time{time.Now()}[0]

	if err := r.db.WithContext(ctx).Save(&taxHead).Error; err != nil {
		log.WithError(err).Error("Failed to update tax head")
		return nil, err
	}

	log.Info("Successfully updated tax head", "code", code)
	return &taxHead, nil
}

func (r *taxHeadRepository) Patch(ctx context.Context, code, tenantID string, patch models.TaxHeadPatch) (*models.TaxHead, error) {
	log := logger.FromContext(ctx)
	log.Info("Patching tax head", "code", code, "tenant_id", tenantID)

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
	if patch.BusinessServiceCode != nil {
		updates["business_service_code"] = *patch.BusinessServiceCode
	}
	if patch.Category != nil {
		updates["category"] = *patch.Category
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
		log.WithError(err).Error("Failed to patch tax head")
		return nil, err
	}

	return r.GetByCode(ctx, code, tenantID)
}

func (r *taxHeadRepository) Delete(ctx context.Context, code, tenantID string) error {
	log := logger.FromContext(ctx)
	log.Info("Soft deleting tax head", "code", code, "tenant_id", tenantID)

	result := r.db.WithContext(ctx).
		Model(&models.TaxHead{}).
		Where("code = ? AND tenant_id = ?", code, tenantID).
		Updates(map[string]interface{}{
			"is_active":           false,
			"last_modified_time": time.Now(),
			"version":            gorm.Expr("version + 1"),
		})

	if result.Error != nil {
		log.WithError(result.Error).Error("Failed to soft delete tax head")
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	log.Info("Successfully soft deleted tax head", "code", code)
	return nil
}