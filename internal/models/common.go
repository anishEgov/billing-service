package models

import (
	"time"

	"github.com/google/uuid"
)

type AuditDetail struct {
	CreatedBy        string     `json:"createdBy" gorm:"column:created_by"`
	CreatedTime      time.Time  `json:"createdTime" gorm:"column:created_time"`
	LastModifiedBy   *string    `json:"lastModifiedBy,omitempty" gorm:"column:last_modified_by"`
	LastModifiedTime *time.Time `json:"lastModifiedTime,omitempty" gorm:"column:last_modified_time"`
}

type BaseModel struct {
	ID       uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:uuid_generate_v4()"`
	TenantID string    `json:"-" gorm:"column:tenant_id;not null"`
	Version  int       `json:"version,omitempty" gorm:"column:version;default:1"`
	AuditDetail
}

type Error struct {
	Code        string `json:"code"`
	Message     string `json:"message"`
	Description string `json:"description,omitempty"`
	Params      []Param `json:"params,omitempty"`
}

type Param struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type NotFound struct {
	Message string `json:"message"`
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type BulkResponse struct {
	Success  []interface{} `json:"success"`
	Failures []BulkFailure `json:"failures"`
}

type BulkFailure struct {
	Index  int     `json:"index"`
	Errors []Error `json:"errors"`
}