package repositories

import (
	"food-label-backend/src/models"
	"food-label-backend/src/schemas"
	"time"
	"gorm.io/gorm"
)

type ExceptionEventRepo struct {
	db *gorm.DB
}

func NewExceptionEventRepo(db *gorm.DB) *ExceptionEventRepo {
	return &ExceptionEventRepo{db: db}
}

func (r *ExceptionEventRepo) List(query *schemas.PaginationQuery) ([]models.ExceptionEvent, int64, error) {
	var items []models.ExceptionEvent
	var total int64
	q := r.db.Model(&models.ExceptionEvent{})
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

func (r *ExceptionEventRepo) GetByID(id uint) (*models.ExceptionEvent, error) {
	var item models.ExceptionEvent
	err := r.db.First(&item, id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ExceptionEventRepo) Create(item *models.ExceptionEvent) error {
	return r.db.Create(item).Error
}

func (r *ExceptionEventRepo) Update(item *models.ExceptionEvent) error {
	return r.db.Save(item).Error
}

func (r *ExceptionEventRepo) Delete(id uint) error {
	return r.db.Delete(&models.ExceptionEvent{}, id).Error
}

func (r *ExceptionEventRepo) CountByStatus(status string) (int64, error) {
	var count int64
	err := r.db.Model(&models.ExceptionEvent{}).Where("status = ?", status).Count(&count).Error
	return count, err
}

func (r *ExceptionEventRepo) FindStaleMisuse(thresholdDays int) ([]models.ExceptionEvent, error) {
	var items []models.ExceptionEvent
	cutoff := time.Now().AddDate(0, 0, -thresholdDays)
	err := r.db.Where("exception_type = ? AND status = ? AND created_at < ?", "old_version_misuse", "open", cutoff).Find(&items).Error
	return items, err
}

func (r *ExceptionEventRepo) CountByExceptionType(exceptionType string) (int64, error) {
	var count int64
	err := r.db.Model(&models.ExceptionEvent{}).Where("exception_type = ?", exceptionType).Count(&count).Error
	return count, err
}

func (r *ExceptionEventRepo) CountAll() (int64, error) {
	var count int64
	err := r.db.Model(&models.ExceptionEvent{}).Count(&count).Error
	return count, err
}
