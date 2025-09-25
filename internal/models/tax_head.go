package models

import "time"

type TaxHeadCategory string

const (
	TaxHeadCategoryTax      TaxHeadCategory = "TAX"
	TaxHeadCategoryCess     TaxHeadCategory = "CESS"
	TaxHeadCategoryPenalty  TaxHeadCategory = "PENALTY"
	TaxHeadCategoryInterest TaxHeadCategory = "INTEREST"
	TaxHeadCategoryRebate   TaxHeadCategory = "REBATE"
	TaxHeadCategoryRounding TaxHeadCategory = "ROUNDING"
	TaxHeadCategoryOther    TaxHeadCategory = "OTHER"
)

type TaxHead struct {
	BaseModel
	Code                string           `json:"code" gorm:"column:code;unique;not null" validate:"required,min=2,max=64"`
	Name                string           `json:"name" gorm:"column:name;not null" validate:"required,min=2,max=128"`
	BusinessServiceCode *string          `json:"businessServiceCode,omitempty" gorm:"column:business_service_code"`
	Category            *TaxHeadCategory `json:"category,omitempty" gorm:"column:category;default:TAX"`
	EffectiveFrom       time.Time        `json:"effectiveFrom" gorm:"column:effective_from;not null" validate:"required"`
	EffectiveTo         *time.Time       `json:"effectiveTo,omitempty" gorm:"column:effective_to"`
	IsActive            bool             `json:"isActive" gorm:"column:is_active;default:true"`
}

type TaxHeadPatch struct {
	Name                *string          `json:"name,omitempty" validate:"omitempty,min=2,max=128"`
	BusinessServiceCode *string          `json:"businessServiceCode,omitempty"`
	Category            *TaxHeadCategory `json:"category,omitempty"`
	EffectiveFrom       *time.Time       `json:"effectiveFrom,omitempty"`
	EffectiveTo         *time.Time       `json:"effectiveTo,omitempty"`
	IsActive            *bool            `json:"isActive,omitempty"`
}

func (TaxHead) TableName() string {
	return "tax_heads"
}