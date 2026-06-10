package repositories

import (
	"food-label-backend/src/models"
	"gorm.io/gorm"
)

type StatisticsRepo struct {
	db *gorm.DB
}

func NewStatisticsRepo(db *gorm.DB) *StatisticsRepo {
	return &StatisticsRepo{db: db}
}

func (r *StatisticsRepo) CountLabelVersionsByStatus() (map[string]int64, error) {
	type result struct {
		Status string
		Count  int64
	}
	var results []result
	err := r.db.Model(&models.LabelVersion{}).Select("status, count(*) as count").Group("status").Find(&results).Error
	if err != nil {
		return nil, err
	}
	m := make(map[string]int64)
	for _, r := range results {
		m[r.Status] = r.Count
	}
	return m, nil
}

func (r *StatisticsRepo) CountReviewOpinionsByAnomalyType() (map[string]int64, error) {
	type result struct {
		AnomalyType string
		Count       int64
	}
	var results []result
	err := r.db.Model(&models.ReviewOpinion{}).Select("anomaly_type, count(*) as count").Group("anomaly_type").Find(&results).Error
	if err != nil {
		return nil, err
	}
	m := make(map[string]int64)
	for _, r := range results {
		m[r.AnomalyType] = r.Count
	}
	return m, nil
}

func (r *StatisticsRepo) CountExceptionEventsByType() (map[string]int64, error) {
	type result struct {
		ExceptionType string
		Count         int64
	}
	var results []result
	err := r.db.Model(&models.ExceptionEvent{}).Select("exception_type, count(*) as count").Group("exception_type").Find(&results).Error
	if err != nil {
		return nil, err
	}
	m := make(map[string]int64)
	for _, r := range results {
		m[r.ExceptionType] = r.Count
	}
	return m, nil
}

func (r *StatisticsRepo) CountApplicableProducts() (int64, error) {
	var count int64
	err := r.db.Model(&models.ApplicableProduct{}).Count(&count).Error
	return count, err
}

func (r *StatisticsRepo) CountApplicableProductsByStatus(status string) (int64, error) {
	var count int64
	err := r.db.Model(&models.ApplicableProduct{}).Where("status = ?", status).Count(&count).Error
	return count, err
}

func (r *StatisticsRepo) GetProcessingRecordsByEntity(entityType string, entityID uint) ([]models.ProcessingRecord, error) {
	var records []models.ProcessingRecord
	err := r.db.Where("entity_type = ? AND entity_id = ?", entityType, entityID).Order("created_at DESC").Find(&records).Error
	return records, err
}

func (r *StatisticsRepo) GetConfigValue(key string) (*models.ConfigSetting, error) {
	var cfg models.ConfigSetting
	err := r.db.Where("key = ?", key).First(&cfg).Error
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (r *StatisticsRepo) GetAllConfigs() ([]models.ConfigSetting, error) {
	var configs []models.ConfigSetting
	err := r.db.Find(&configs).Error
	return configs, err
}

func (r *StatisticsRepo) CreateOrUpdateConfig(cfg *models.ConfigSetting) error {
	var existing models.ConfigSetting
	err := r.db.Where("key = ?", cfg.Key).First(&existing).Error
	if err == gorm.ErrRecordNotFound {
		return r.db.Create(cfg).Error
	}
	existing.Value = cfg.Value
	existing.Category = cfg.Category
	existing.Description = cfg.Description
	return r.db.Save(&existing).Error
}

func (r *StatisticsRepo) CountIngredientDeclarations() (int64, error) {
	var count int64
	err := r.db.Model(&models.IngredientDeclaration{}).Count(&count).Error
	return count, err
}

func (r *StatisticsRepo) CountIngredientDeclarationsByStatus(status string) (int64, error) {
	var count int64
	err := r.db.Model(&models.IngredientDeclaration{}).Where("status = ?", status).Count(&count).Error
	return count, err
}
