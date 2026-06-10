package repositories

import (
	"food-label-backend/src/models"
	"food-label-backend/src/schemas"
	"gorm.io/gorm"
)

type ReviewOpinionRepo struct {
	db *gorm.DB
}

func NewReviewOpinionRepo(db *gorm.DB) *ReviewOpinionRepo {
	return &ReviewOpinionRepo{db: db}
}

func (r *ReviewOpinionRepo) List(query *schemas.PaginationQuery) ([]models.ReviewOpinion, int64, error) {
	var items []models.ReviewOpinion
	var total int64
	q := r.db.Model(&models.ReviewOpinion{})
	if query.Status != "" {
		q = q.Where("status = ?", query.Status)
	}
	if query.Owner != "" {
		q = q.Where("owner = ?", query.Owner)
	}
	if query.Keyword != "" {
		q = q.Where("name LIKE ? OR code LIKE ?", "%"+query.Keyword+"%", "%"+query.Keyword+"%")
	}
	q.Count(&total)
	paginated, _, _ := Paginate(r.db, query)
	err := q.Scopes(func(d *gorm.DB) *gorm.DB { return paginated }).Find(&items).Error
	return items, total, err
}

func (r *ReviewOpinionRepo) GetByID(id uint) (*models.ReviewOpinion, error) {
	var item models.ReviewOpinion
	err := r.db.First(&item, id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ReviewOpinionRepo) Create(item *models.ReviewOpinion) error {
	return r.db.Create(item).Error
}

func (r *ReviewOpinionRepo) Update(item *models.ReviewOpinion) error {
	return r.db.Save(item).Error
}

func (r *ReviewOpinionRepo) Delete(id uint) error {
	return r.db.Delete(&models.ReviewOpinion{}, id).Error
}

func (r *ReviewOpinionRepo) CountByStatus(status string) (int64, error) {
	var count int64
	err := r.db.Model(&models.ReviewOpinion{}).Where("status = ?", status).Count(&count).Error
	return count, err
}

func (r *ReviewOpinionRepo) CountByAnomalyType(anomalyType string) (int64, error) {
	var count int64
	err := r.db.Model(&models.ReviewOpinion{}).Where("anomaly_type = ?", anomalyType).Count(&count).Error
	return count, err
}

func (r *ReviewOpinionRepo) HasInconsistentDeclarations(labelVersionID uint) (bool, error) {
	var count int64
	err := r.db.Model(&models.ReviewOpinion{}).
		Where("label_version_id = ? AND anomaly_type = ?", labelVersionID, "ingredient_inconsistent").
		Count(&count).Error
	return count > 0, err
}

func (r *ReviewOpinionRepo) CountAll() (int64, error) {
	var count int64
	err := r.db.Model(&models.ReviewOpinion{}).Count(&count).Error
	return count, err
}
