package repositories

import (
	"food-label-backend/src/models"
	"food-label-backend/src/schemas"
	"gorm.io/gorm"
)

type LabelVersionRepo struct {
	db *gorm.DB
}

func NewLabelVersionRepo(db *gorm.DB) *LabelVersionRepo {
	return &LabelVersionRepo{db: db}
}

func (r *LabelVersionRepo) List(query *schemas.PaginationQuery) ([]models.LabelVersion, int64, error) {
	var items []models.LabelVersion
	var total int64
	q := r.db.Model(&models.LabelVersion{})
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

func (r *LabelVersionRepo) GetByID(id uint) (*models.LabelVersion, error) {
	var item models.LabelVersion
	err := r.db.First(&item, id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *LabelVersionRepo) Create(item *models.LabelVersion) error {
	return r.db.Create(item).Error
}

func (r *LabelVersionRepo) Update(item *models.LabelVersion) error {
	return r.db.Save(item).Error
}

func (r *LabelVersionRepo) Delete(id uint) error {
	return r.db.Delete(&models.LabelVersion{}, id).Error
}

func (r *LabelVersionRepo) CountByStatus(status string) (int64, error) {
	var count int64
	err := r.db.Model(&models.LabelVersion{}).Where("status = ?", status).Count(&count).Error
	return count, err
}

func (r *LabelVersionRepo) CountAll() (int64, error) {
	var count int64
	err := r.db.Model(&models.LabelVersion{}).Count(&count).Error
	return count, err
}
