package models

import "time"

type ReviewOpinion struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	Code           string    `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Name           string    `gorm:"size:200;not null" json:"name"`
	Status         string    `gorm:"size:50;not null;default:pending" json:"status"`
	Owner          string    `gorm:"size:100;not null" json:"owner"`
	EffectiveBatch string    `gorm:"size:50;not null" json:"effective_batch"`
	LabelVersionID *uint     `json:"label_version_id"`
	Content        string    `gorm:"type:text;not null" json:"content"`
	Stage          string    `gorm:"size:50;not null;default:collection" json:"stage"`
	AnomalyType    string    `gorm:"size:50;not null;default:normal" json:"anomaly_type"`
	CreatedAt      time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"not null;autoUpdateTime" json:"updated_at"`
	Remark         string    `gorm:"type:text" json:"remark"`
}
