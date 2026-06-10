package models

import "time"

type PackageSpec struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Code         string    `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Name         string    `gorm:"size:200;not null" json:"name"`
	Status       string    `gorm:"size:50;not null;default:draft" json:"status"`
	Owner        string    `gorm:"size:100;not null" json:"owner"`
	MaterialCode string    `gorm:"size:100;not null" json:"material_code"`
	CreatedAt    time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"not null;autoUpdateTime" json:"updated_at"`
	Remark       string    `gorm:"type:text" json:"remark"`
}
