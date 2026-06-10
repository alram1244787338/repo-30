package services

import (
	"food-label-backend/src/models"
	"food-label-backend/src/repositories"
	"food-label-backend/src/schemas"
	"fmt"
	"time"
)

type ExceptionEventService struct {
	repo       *repositories.ExceptionEventRepo
	statsRepo  *repositories.StatisticsRepo
}

func NewExceptionEventService(repo *repositories.ExceptionEventRepo, statsRepo *repositories.StatisticsRepo) *ExceptionEventService {
	return &ExceptionEventService{repo: repo, statsRepo: statsRepo}
}

func (s *ExceptionEventService) List(query *schemas.PaginationQuery) ([]models.ExceptionEvent, int64, error) {
	return s.repo.List(query)
}

func (s *ExceptionEventService) GetByID(id uint) (*models.ExceptionEvent, error) {
	return s.repo.GetByID(id)
}

func (s *ExceptionEventService) Create(req *schemas.ExceptionEventCreate) (*models.ExceptionEvent, error) {
	item := &models.ExceptionEvent{
		Code:           req.Code,
		Name:           req.Name,
		Status:         defaultStr(req.Status, "open"),
		Owner:          req.Owner,
		MaterialCode:   req.MaterialCode,
		Priority:       defaultStr(req.Priority, "medium"),
		ExceptionType:  req.ExceptionType,
		Description:    req.Description,
		LabelVersionID: req.LabelVersionID,
		Assignee:       req.Assignee,
		Remark:         req.Remark,
	}
	if err := s.repo.Create(item); err != nil {
		return nil, fmt.Errorf("create exception event failed: %w", err)
	}
	return item, nil
}

func (s *ExceptionEventService) Close(id uint, req *schemas.ExceptionEventClose) (*models.ExceptionEvent, error) {
	item, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if item.ExceptionType == "old_version_misuse" && item.Priority == "high" {
		thresholdCfg, cfgErr := s.statsRepo.GetConfigValue("misuse_threshold_days")
		if cfgErr == nil {
			thresholdDays := 7
			if val, ok := thresholdCfg.Value["days"]; ok {
				if d, ok := val.(float64); ok {
					thresholdDays = int(d)
				}
			}
			daysSinceCreation := time.Since(item.CreatedAt).Hours() / 24
			if daysSinceCreation > float64(thresholdDays) && item.Status == "open" {
				return nil, fmt.Errorf("business rule: high priority old version misuse exception cannot be directly archived after exceeding threshold (%d days), must be reviewed first", thresholdDays)
			}
		}
	}

	now := time.Now()
	item.Status = "closed"
	item.ClosedAt = &now
	if req.Assignee != "" {
		item.Assignee = req.Assignee
	}
	if req.Remark != "" {
		item.Remark = req.Remark
	}
	if err := s.repo.Update(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *ExceptionEventService) Assign(id uint, req *schemas.ExceptionEventAssign) (*models.ExceptionEvent, error) {
	item, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	item.Assignee = req.Assignee
	item.Status = "assigned"
	if err := s.repo.Update(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *ExceptionEventService) AddRemark(id uint, remark string) (*models.ExceptionEvent, error) {
	item, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	item.Remark = remark
	if err := s.repo.Update(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *ExceptionEventService) CheckStaleMisuse() ([]models.ExceptionEvent, error) {
	thresholdDays := 7
	thresholdCfg, cfgErr := s.statsRepo.GetConfigValue("misuse_threshold_days")
	if cfgErr == nil {
		if val, ok := thresholdCfg.Value["days"]; ok {
			if d, ok := val.(float64); ok {
				thresholdDays = int(d)
			}
		}
	}
	return s.repo.FindStaleMisuse(thresholdDays)
}
