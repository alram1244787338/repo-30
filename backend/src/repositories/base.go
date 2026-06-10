package repositories

import (
	"food-label-backend/src/schemas"
	"gorm.io/gorm"
)

func Paginate(db *gorm.DB, query *schemas.PaginationQuery) (*gorm.DB, int, int) {
	page := query.Page
	if page < 1 {
		page = 1
	}
	pageSize := query.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize
	return db.Offset(offset).Limit(pageSize), page, pageSize
}
