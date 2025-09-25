package repository

import (
	"context"
	"fmt"
	"time"

	"billing-service/internal/models"
	"billing-service/pkg/database"
	"billing-service/pkg/logger"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DemandRepository interface {
	Create(ctx context.Context, demands []models.Demand) ([]models.Demand, error)
	Update(ctx context.Context, demands []models.Demand) ([]models.Demand, error)
	GetByID(ctx context.Context, id, tenantID string) (*models.Demand, error)
	Search(ctx context.Context, params models.DemandSearchParams, tenantID string) ([]models.Demand, error)
	Patch(ctx context.Context, id, tenantID string, patch models.DemandPatch) (*models.Demand, error)
	Freeze(ctx context.Context, id, tenantID string) (*models.Demand, error)
	Cancel(ctx context.Context, id, tenantID string, request models.CancelDemandRequest) (*models.Demand, error)
}

type demandRepository struct {
	db     *database.DB
	logger *logger.Logger
}

func NewDemandRepository(db *database.DB, log *logger.Logger) DemandRepository {
	return &demandRepository{
		db:     db,
		logger: log,
	}
}

func (r *demandRepository) Create(ctx context.Context, demands []models.Demand) ([]models.Demand, error) {
	log := logger.FromContext(ctx)
	log.Info("Creating demands", "count", len(demands))

	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for i := range demands {
		demands[i].ID = uuid.New()
		demands[i].CreatedTime = time.Now()
		demands[i].Version = 1

		if err := tx.Create(&demands[i]).Error; err != nil {
			tx.Rollback()
			log.WithError(err).Error("Failed to create demand")
			return nil, err
		}

		for j := range demands[i].LineItems {
			demands[i].LineItems[j].ID = uuid.New()
			demands[i].LineItems[j].DemandID = demands[i].ID
			demands[i].LineItems[j].TenantID = demands[i].TenantID
			demands[i].LineItems[j].CreatedBy = demands[i].CreatedBy
			demands[i].LineItems[j].CreatedTime = demands[i].CreatedTime

			if err := tx.Create(&demands[i].LineItems[j]).Error; err != nil {
				tx.Rollback()
				log.WithError(err).Error("Failed to create line item")
				return nil, err
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		log.WithError(err).Error("Failed to commit demand creation transaction")
		return nil, err
	}

	log.Info("Successfully created demands", "count", len(demands))
	return demands, nil
}

func (r *demandRepository) Update(ctx context.Context, demands []models.Demand) ([]models.Demand, error) {
	log := logger.FromContext(ctx)
	log.Info("Updating demands", "count", len(demands))

	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for i := range demands {
		existing := &models.Demand{}
		if err := tx.Where("id = ? AND tenant_id = ?", demands[i].ID, demands[i].TenantID).
			First(existing).Error; err != nil {
			tx.Rollback()
			log.WithError(err).Error("Failed to find existing demand")
			return nil, err
		}

		if existing.Status == models.DemandStatusFrozen || existing.Status == models.DemandStatusCancelled {
			tx.Rollback()
			return nil, fmt.Errorf("demand %s is not editable (status: %s)", demands[i].ID, existing.Status)
		}

		demands[i].CreatedBy = existing.CreatedBy
		demands[i].CreatedTime = existing.CreatedTime
		demands[i].Version = existing.Version + 1
		demands[i].LastModifiedTime = &[]time.Time{time.Now()}[0]

		if err := tx.Delete(&models.LineItem{}, "demand_id = ?", demands[i].ID).Error; err != nil {
			tx.Rollback()
			log.WithError(err).Error("Failed to delete existing line items")
			return nil, err
		}

		if err := tx.Save(&demands[i]).Error; err != nil {
			tx.Rollback()
			log.WithError(err).Error("Failed to update demand")
			return nil, err
		}

		for j := range demands[i].LineItems {
			demands[i].LineItems[j].ID = uuid.New()
			demands[i].LineItems[j].DemandID = demands[i].ID
			demands[i].LineItems[j].TenantID = demands[i].TenantID
			demands[i].LineItems[j].CreatedBy = demands[i].CreatedBy
			demands[i].LineItems[j].CreatedTime = *demands[i].LastModifiedTime

			if err := tx.Create(&demands[i].LineItems[j]).Error; err != nil {
				tx.Rollback()
				log.WithError(err).Error("Failed to create updated line item")
				return nil, err
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		log.WithError(err).Error("Failed to commit demand update transaction")
		return nil, err
	}

	log.Info("Successfully updated demands", "count", len(demands))
	return demands, nil
}

func (r *demandRepository) GetByID(ctx context.Context, id, tenantID string) (*models.Demand, error) {
	log := logger.FromContext(ctx)
	log.Info("Fetching demand by ID", "id", id, "tenant_id", tenantID)

	var demand models.Demand
	err := r.db.WithContext(ctx).
		Preload("LineItems").
		Where("id = ? AND tenant_id = ?", id, tenantID).
		First(&demand).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Info("Demand not found", "id", id)
			return nil, nil
		}
		log.WithError(err).Error("Failed to fetch demand")
		return nil, err
	}

	log.Info("Successfully fetched demand", "id", id)
	return &demand, nil
}

func (r *demandRepository) Search(ctx context.Context, params models.DemandSearchParams, tenantID string) ([]models.Demand, error) {
	log := logger.FromContext(ctx)
	log.Info("Searching demands", "params", params)

	query := r.db.WithContext(ctx).Preload("LineItems").Where("tenant_id = ?", tenantID)

	if params.BusinessServiceCode != nil {
		query = query.Where("business_service_code = ?", *params.BusinessServiceCode)
	}
	if params.ConsumerCode != nil {
		query = query.Where("consumer_code = ?", *params.ConsumerCode)
	}
	if params.Status != nil {
		query = query.Where("status = ?", *params.Status)
	}
	if params.CreatedFrom != nil {
		query = query.Where("created_time >= ?", *params.CreatedFrom)
	}
	if params.CreatedTo != nil {
		query = query.Where("created_time <= ?", *params.CreatedTo)
	}

	var demands []models.Demand
	err := query.Order("created_time DESC").
		Limit(params.Limit).
		Offset(params.Offset).
		Find(&demands).Error

	if err != nil {
		log.WithError(err).Error("Failed to search demands")
		return nil, err
	}

	log.Info("Successfully searched demands", "count", len(demands))
	return demands, nil
}

func (r *demandRepository) Patch(ctx context.Context, id, tenantID string, patch models.DemandPatch) (*models.Demand, error) {
	log := logger.FromContext(ctx)
	log.Info("Patching demand", "id", id, "tenant_id", tenantID)

	existing, err := r.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, gorm.ErrRecordNotFound
	}

	if existing.Status == models.DemandStatusFrozen || existing.Status == models.DemandStatusCancelled {
		return nil, fmt.Errorf("demand %s is not editable (status: %s)", id, existing.Status)
	}

	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	updates := make(map[string]interface{})
	if patch.ConsumerCode != nil {
		updates["consumer_code"] = *patch.ConsumerCode
	}
	if patch.Payer != nil {
		updates["payer"] = *patch.Payer
	}
	if patch.Status != nil {
		updates["status"] = *patch.Status
	}
	if patch.Meta != nil {
		updates["meta"] = *patch.Meta
	}

	updates["version"] = existing.Version + 1
	updates["last_modified_time"] = time.Now()

	if err := tx.Model(existing).Where("id = ? AND tenant_id = ?", id, tenantID).Updates(updates).Error; err != nil {
		tx.Rollback()
		log.WithError(err).Error("Failed to patch demand")
		return nil, err
	}

	if patch.LineItems != nil {
		if err := tx.Delete(&models.LineItem{}, "demand_id = ?", id).Error; err != nil {
			tx.Rollback()
			log.WithError(err).Error("Failed to delete existing line items")
			return nil, err
		}

		for i := range patch.LineItems {
			patch.LineItems[i].ID = uuid.New()
			patch.LineItems[i].DemandID = existing.ID
			patch.LineItems[i].TenantID = tenantID
			patch.LineItems[i].CreatedBy = existing.CreatedBy
			patch.LineItems[i].CreatedTime = time.Now()

			if err := tx.Create(&patch.LineItems[i]).Error; err != nil {
				tx.Rollback()
				log.WithError(err).Error("Failed to create patched line item")
				return nil, err
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		log.WithError(err).Error("Failed to commit demand patch transaction")
		return nil, err
	}

	return r.GetByID(ctx, id, tenantID)
}

func (r *demandRepository) Freeze(ctx context.Context, id, tenantID string) (*models.Demand, error) {
	log := logger.FromContext(ctx)
	log.Info("Freezing demand", "id", id, "tenant_id", tenantID)

	existing, err := r.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, gorm.ErrRecordNotFound
	}

	if existing.Status != models.DemandStatusActive {
		return nil, fmt.Errorf("demand %s cannot be frozen from status %s", id, existing.Status)
	}

	result := r.db.WithContext(ctx).
		Model(&models.Demand{}).
		Where("id = ? AND tenant_id = ?", id, tenantID).
		Updates(map[string]interface{}{
			"status":              models.DemandStatusFrozen,
			"last_modified_time": time.Now(),
			"version":            gorm.Expr("version + 1"),
		})

	if result.Error != nil {
		log.WithError(result.Error).Error("Failed to freeze demand")
		return nil, result.Error
	}

	log.Info("Successfully frozen demand", "id", id)
	return r.GetByID(ctx, id, tenantID)
}

func (r *demandRepository) Cancel(ctx context.Context, id, tenantID string, request models.CancelDemandRequest) (*models.Demand, error) {
	log := logger.FromContext(ctx)
	log.Info("Cancelling demand", "id", id, "tenant_id", tenantID)

	existing, err := r.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, gorm.ErrRecordNotFound
	}

	updates := map[string]interface{}{
		"status":              models.DemandStatusCancelled,
		"last_modified_time": time.Now(),
		"version":            gorm.Expr("version + 1"),
	}

	if request.ReasonCode != nil || request.Note != nil {
		meta := existing.Meta
		if meta == nil {
			meta = make(models.MetaData)
		}
		if request.ReasonCode != nil {
			meta["cancellation_reason_code"] = *request.ReasonCode
		}
		if request.Note != nil {
			meta["cancellation_note"] = *request.Note
		}
		updates["meta"] = meta
	}

	result := r.db.WithContext(ctx).
		Model(&models.Demand{}).
		Where("id = ? AND tenant_id = ?", id, tenantID).
		Updates(updates)

	if result.Error != nil {
		log.WithError(result.Error).Error("Failed to cancel demand")
		return nil, result.Error
	}

	log.Info("Successfully cancelled demand", "id", id)
	return r.GetByID(ctx, id, tenantID)
}