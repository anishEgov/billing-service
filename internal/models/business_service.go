package models

import (
	"time"

	"github.com/lib/pq"
)

type CollectionMode string

const (
	CollectionModeOnline  CollectionMode = "ONLINE"
	CollectionModeOffline CollectionMode = "OFFLINE"
	CollectionModeBoth    CollectionMode = "BOTH"
)

type PaymentMode string

const (
	PaymentModeUPI        PaymentMode = "UPI"
	PaymentModeCard       PaymentMode = "CARD"
	PaymentModeNetbanking PaymentMode = "NETBANKING"
	PaymentModeCash       PaymentMode = "CASH"
	PaymentModeCheque     PaymentMode = "CHEQUE"
	PaymentModeDD         PaymentMode = "DD"
	PaymentModeWallet     PaymentMode = "WALLET"
)

type BusinessService struct {
	BaseModel
	Code                   string          `json:"code" gorm:"column:code;unique;not null" validate:"required,min=2,max=32"`
	Name                   string          `json:"name" gorm:"column:name;not null" validate:"required,min=2,max=128"`
	Module                 string          `json:"module" gorm:"column:module;not null" validate:"required"`
	CollectionMode         CollectionMode  `json:"collectionMode" gorm:"column:collection_mode;default:BOTH"`
	AllowedPaymentModes    pq.StringArray  `json:"allowedPaymentModes" gorm:"column:allowed_payment_modes;type:text[]"`
	BillExpiryDays         *int            `json:"billExpiryDays,omitempty" gorm:"column:bill_expiry_days;default:30"`
	PartialPaymentAllowed  bool            `json:"partialPaymentAllowed" gorm:"column:partial_payment_allowed;default:false"`
	MinPayableAmount       *float64        `json:"minPayableAmount,omitempty" gorm:"column:min_payable_amount;default:0"`
	Currency               string          `json:"currency" gorm:"column:currency;default:INR" validate:"required,len=3"`
	RoundingRuleCode       *string         `json:"roundingRuleCode,omitempty" gorm:"column:rounding_rule_code"`
	EffectiveFrom          time.Time       `json:"effectiveFrom" gorm:"column:effective_from;not null" validate:"required"`
	EffectiveTo            *time.Time      `json:"effectiveTo,omitempty" gorm:"column:effective_to"`
	IsActive               bool            `json:"isActive" gorm:"column:is_active;default:true"`
}

type BusinessServicePatch struct {
	Name                   *string         `json:"name,omitempty" validate:"omitempty,min=2,max=128"`
	CollectionMode         *CollectionMode `json:"collectionMode,omitempty"`
	AllowedPaymentModes    *pq.StringArray `json:"allowedPaymentModes,omitempty"`
	BillExpiryDays         *int            `json:"billExpiryDays,omitempty" validate:"omitempty,min=0"`
	MinPayableAmount       *float64        `json:"minPayableAmount,omitempty" validate:"omitempty,min=0"`
	RoundingRuleCode       *string         `json:"roundingRuleCode,omitempty"`
	EffectiveFrom          *time.Time      `json:"effectiveFrom,omitempty"`
	EffectiveTo            *time.Time      `json:"effectiveTo,omitempty"`
	IsActive               *bool           `json:"isActive,omitempty"`
}

func (BusinessService) TableName() string {
	return "business_services"
}