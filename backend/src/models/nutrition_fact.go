package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type JSONMap map[string]interface{}

func (j JSONMap) Value() (driver.Value, error) {
	return json.Marshal(j)
}

func (j *JSONMap) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

type NutritionFact struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Code          string    `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Name          string    `gorm:"size:200;not null" json:"name"`
	Status        string    `gorm:"size:50;not null;default:draft" json:"status"`
	Owner         string    `gorm:"size:100;not null" json:"owner"`
	NutritionData JSONMap   `gorm:"type:jsonb;not null;default:'{}'" json:"nutrition_data"`
	CreatedAt     time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"not null;autoUpdateTime" json:"updated_at"`
	Remark        string    `gorm:"type:text" json:"remark"`
}
