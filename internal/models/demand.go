package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type DemandStatus string

const (
	DemandStatusDraft     DemandStatus = "DRAFT"
	DemandStatusActive    DemandStatus = "ACTIVE"
	DemandStatusFrozen    DemandStatus = "FROZEN"
	DemandStatusCancelled DemandStatus = "CANCELLED"
)

type Demand struct {
	BaseModel
	BusinessServiceCode string         `json:"businessServiceCode" gorm:"column:business_service_code;not null" validate:"required,min=2,max=32"`
	PeriodFrom          time.Time      `json:"periodFrom" gorm:"column:period_from;type:date;not null" validate:"required"`
	PeriodTo            time.Time      `json:"periodTo" gorm:"column:period_to;type:date;not null" validate:"required"`
	ConsumerCode        string         `json:"consumerCode" gorm:"column:consumer_code;not null" validate:"required,min=2,max=64"`
	Payer               pq.StringArray `json:"payer" gorm:"column:payer;type:jsonb"`
	LineItems           []LineItem     `json:"lineItems" gorm:"foreignKey:DemandID;constraint:OnDelete:CASCADE" validate:"required,min=1,max=200,dive"`
	Status              DemandStatus   `json:"status" gorm:"column:status;default:ACTIVE"`
	Meta                MetaData       `json:"meta,omitempty" gorm:"column:meta;type:jsonb"`
}

type LineItem struct {
	ID               uuid.UUID `json:"id,omitempty" gorm:"type:uuid;primary_key;default:uuid_generate_v4()"`
	DemandID         uuid.UUID `json:"-" gorm:"column:demand_id;not null"`
	TaxHeadCode      string    `json:"taxHeadCode" gorm:"column:tax_head_code;not null" validate:"required,min=2,max=64"`
	Amount           float64   `json:"amount" gorm:"column:amount;not null" validate:"required,min=-1000000000,max=1000000000"`
	CollectionAmount float64   `json:"collectionAmount" gorm:"column:collection_amount;default:0" validate:"min=0,max=1000000000"`
	Metadata         MetaData  `json:"metadata,omitempty" gorm:"column:metadata;type:jsonb"`
	TenantID         string    `json:"-" gorm:"column:tenant_id;not null"`
	AuditDetail
}

type MetaData map[string]interface{}

func (m MetaData) Value() (driver.Value, error) {
	if len(m) == 0 {
		return nil, nil
	}
	return json.Marshal(m)
}

func (m *MetaData) Scan(value interface{}) error {
	if value == nil {
		*m = make(MetaData)
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}

	return json.Unmarshal(bytes, m)
}

type DemandPatch struct {
	ConsumerCode *string     `json:"consumerCode,omitempty" validate:"omitempty,min=2,max=64"`
	Payer        *MetaData   `json:"payer,omitempty"`
	LineItems    []LineItem  `json:"lineItems,omitempty" validate:"omitempty,min=1,dive"`
	Status       *DemandStatus `json:"status,omitempty"`
	Meta         *MetaData   `json:"meta,omitempty"`
}

type DemandSearchParams struct {
	BusinessServiceCode *string       `form:"businessServiceCode"`
	ConsumerCode        *string       `form:"consumerCode"`
	TaxPeriodCode       *string       `form:"taxPeriodCode"`
	Status              *DemandStatus `form:"status"`
	CreatedFrom         *time.Time    `form:"createdFrom"`
	CreatedTo           *time.Time    `form:"createdTo"`
	Limit               int           `form:"limit" validate:"min=1,max=100"`
	Offset              int           `form:"offset" validate:"min=0"`
}

type CancelDemandRequest struct {
	ReasonCode *string `json:"reasonCode,omitempty"`
	Note       *string `json:"note,omitempty"`
}

func (Demand) TableName() string {
	return "demands"
}

func (LineItem) TableName() string {
	return "line_items"
}