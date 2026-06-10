package models

import "time"

type ProcessingRecord struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Code         string    `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Name         string    `gorm:"size:200;not null" json:"name"`
	Status       string    `gorm:"size:50;not null;default:pending" json:"status"`
	Owner        string    `gorm:"size:100;not null" json:"owner"`
	NutritionData JSONMap  `gorm:"type:jsonb;not null;default:'{}'" json:"nutrition_data"`
	Action       string    `gorm:"size:100;not null" json:"action"`
	EntityType   string    `gorm:"size:50;not null" json:"entity_type"`
	EntityID     uint      `gorm:"not null" json:"entity_id"`
	CreatedAt    time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"not null;autoUpdateTime" json:"updated_at"`
	Remark       string    `gorm:"type:text" json:"remark"`
}
