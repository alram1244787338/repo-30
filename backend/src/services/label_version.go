package services

import (
	"food-label-backend/src/models"
	"food-label-backend/src/repositories"
	"food-label-backend/src/schemas"
	"fmt"
)

type LabelVersionService struct {
	repo *repositories.LabelVersionRepo
}

func NewLabelVersionService(repo *repositories.LabelVersionRepo) *LabelVersionService {
	return &LabelVersionService{repo: repo}
}

func (s *LabelVersionService) List(query *schemas.PaginationQuery) ([]models.LabelVersion, int64, error) {
	return s.repo.List(query)
}

func (s *LabelVersionService) GetByID(id uint) (*models.LabelVersion, error) {
	return s.repo.GetByID(id)
}

func (s *LabelVersionService) Create(req *schemas.LabelVersionCreate) (*models.LabelVersion, error) {
	item := &models.LabelVersion{
		Code:          req.Code,
		Name:          req.Name,
		Status:        defaultStr(req.Status, "draft"),
		Owner:         req.Owner,
		LabelRevision: req.LabelRevision,
		Remark:        req.Remark,
	}
	if err := s.repo.Create(item); err != nil {
		return nil, fmt.Errorf("create label version failed: %w", err)
	}
	return item, nil
}

func (s *LabelVersionService) Update(id uint, req *schemas.LabelVersionUpdate) (*models.LabelVersion, error) {
	item, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if req.Name != "" {
		item.Name = req.Name
	}
	if req.Status != "" {
		item.Status = req.Status
	}
	if req.Owner != "" {
		item.Owner = req.Owner
	}
	if req.LabelRevision != "" {
		item.LabelRevision = req.LabelRevision
	}
	if req.Remark != "" {
		item.Remark = req.Remark
	}
	if err := s.repo.Update(item); err != nil {
		return nil, fmt.Errorf("update label version failed: %w", err)
	}
	return item, nil
}

func (s *LabelVersionService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *LabelVersionService) TransitionStatus(id uint, req *schemas.StatusTransition) (*models.LabelVersion, error) {
	item, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if !isValidTransition(item.Status, req.Status) {
		return nil, fmt.Errorf("invalid status transition from %s to %s", item.Status, req.Status)
	}
	item.Status = req.Status
	if err := s.repo.Update(item); err != nil {
		return nil, err
	}
	return item, nil
}

func isValidTransition(from, to string) bool {
	transitions := map[string][]string{
		"draft":     {"under_review", "archived"},
		"under_review": {"approved", "rejected", "draft"},
		"approved":  {"frozen", "archived"},
		"rejected":  {"draft", "archived"},
		"frozen":    {"effective", "archived"},
		"effective": {"replaced", "archived"},
		"replaced":  {"archived"},
		"archived":  {},
	}
	allowed, ok := transitions[from]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == to {
			return true
		}
	}
	return false
}

func defaultStr(val, def string) string {
	if val == "" {
		return def
	}
	return val
}
