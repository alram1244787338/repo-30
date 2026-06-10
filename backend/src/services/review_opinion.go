package services

import (
	"food-label-backend/src/models"
	"food-label-backend/src/repositories"
	"food-label-backend/src/schemas"
	"fmt"
)

type ReviewOpinionService struct {
	repo *repositories.ReviewOpinionRepo
}

func NewReviewOpinionService(repo *repositories.ReviewOpinionRepo) *ReviewOpinionService {
	return &ReviewOpinionService{repo: repo}
}

func (s *ReviewOpinionService) List(query *schemas.PaginationQuery) ([]models.ReviewOpinion, int64, error) {
	return s.repo.List(query)
}

func (s *ReviewOpinionService) GetByID(id uint) (*models.ReviewOpinion, error) {
	return s.repo.GetByID(id)
}

func (s *ReviewOpinionService) Create(req *schemas.ReviewOpinionCreate) (*models.ReviewOpinion, error) {
	item := &models.ReviewOpinion{
		Code:           req.Code,
		Name:           req.Name,
		Status:         defaultStr(req.Status, "pending"),
		Owner:          req.Owner,
		EffectiveBatch: req.EffectiveBatch,
		LabelVersionID: req.LabelVersionID,
		Content:        req.Content,
		Stage:          defaultStr(req.Stage, "collection"),
		AnomalyType:    defaultStr(req.AnomalyType, "normal"),
		Remark:         req.Remark,
	}
	if err := s.repo.Create(item); err != nil {
		return nil, fmt.Errorf("create review opinion failed: %w", err)
	}
	return item, nil
}

func (s *ReviewOpinionService) UpdateStatus(id uint, req *schemas.ReviewOpinionStatusUpdate) (*models.ReviewOpinion, error) {
	item, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Status == "closed" {
		if item.Stage != "final_review" {
			return nil, fmt.Errorf("business rule: review opinion cannot be closed before final review stage, current stage: %s", item.Stage)
		}
		if item.AnomalyType == "ingredient_inconsistent" {
			return nil, fmt.Errorf("business rule: review opinion with ingredient inconsistency must generate a review task before closing")
		}
	}

	item.Status = req.Status
	if req.AnomalyType != "" {
		item.AnomalyType = req.AnomalyType
	}
	if err := s.repo.Update(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *ReviewOpinionService) TransitionStage(id uint, stage string) (*models.ReviewOpinion, error) {
	item, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	validStages := map[string]bool{
		"collection":   true,
		"initial_review": true,
		"final_review": true,
		"completed":    true,
	}
	if !validStages[stage] {
		return nil, fmt.Errorf("invalid stage: %s", stage)
	}
	item.Stage = stage
	if err := s.repo.Update(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *ReviewOpinionService) HasInconsistentDeclarations(labelVersionID uint) (bool, error) {
	return s.repo.HasInconsistentDeclarations(labelVersionID)
}
