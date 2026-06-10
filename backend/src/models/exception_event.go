package models

import "time"

type ExceptionEvent struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	Code           string    `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Name           string    `gorm:"size:200;not null" json:"name"`
	Status         string    `gorm:"size:50;not null;default:open" json:"status"`
	Owner          string    `gorm:"size:100;not null" json:"owner"`
	MaterialCode   string    `gorm:"size:100;not null" json:"material_code"`
	Priority       string    `gorm:"size:50;not null;default:medium" json:"priority"`
	ExceptionType  string    `gorm:"size:50;not null" json:"exception_type"`
	Description    string    `gorm:"type:text;not null" json:"description"`
	LabelVersionID *uint     `json:"label_version_id"`
	Assignee       string    `gorm:"size:100" json:"assignee"`
	ClosedAt       *time.Time `json:"closed_at"`
	CreatedAt      time.Time  `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"not null;autoUpdateTime" json:"updated_at"`
	Remark         string     `gorm:"type:text" json:"remark"`
}
