package services

import (
	"food-label-backend/src/models"
	"food-label-backend/src/repositories"
	"food-label-backend/src/schemas"
	"fmt"
)

type RiskCalculatorService struct {
	lvRepo    *repositories.LabelVersionRepo
	roRepo    *repositories.ReviewOpinionRepo
	eeRepo    *repositories.ExceptionEventRepo
	statsRepo *repositories.StatisticsRepo
}

func NewRiskCalculatorService(
	lvRepo *repositories.LabelVersionRepo,
	roRepo *repositories.ReviewOpinionRepo,
	eeRepo *repositories.ExceptionEventRepo,
	statsRepo *repositories.StatisticsRepo,
) *RiskCalculatorService {
	return &RiskCalculatorService{
		lvRepo:    lvRepo,
		roRepo:    roRepo,
		eeRepo:    eeRepo,
		statsRepo: statsRepo,
	}
}

func (s *RiskCalculatorService) Calculate(req *schemas.RiskCalculateRequest) (*schemas.RiskCalculateResult, error) {
	lv, err := s.lvRepo.GetByID(req.LabelVersionID)
	if err != nil {
		return nil, fmt.Errorf("label version not found: %w", err)
	}

	weights := s.getWeights()
	explanations := []schemas.RiskExplanation{}
	totalScore := 0.0

	statusScore := s.calculateStatusScore(lv.Status)
	explanations = append(explanations, schemas.RiskExplanation{
		Factor:   "标签版本状态",
		Score:    statusScore,
		Weight:   weights["status"],
		Weighted: statusScore * weights["status"],
		Detail:   fmt.Sprintf("当前状态 %s，风险分 %.1f", lv.Status, statusScore),
	})
	totalScore += statusScore * weights["status"]

	declScore := s.calculateDeclarationScore(req.LabelVersionID)
	explanations = append(explanations, schemas.RiskExplanation{
		Factor:   "配料声明完整性",
		Score:    declScore,
		Weight:   weights["declaration"],
		Weighted: declScore * weights["declaration"],
		Detail:   fmt.Sprintf("配料声明完整性风险分 %.1f", declScore),
	})
	totalScore += declScore * weights["declaration"]

	timelinessScore := s.calculateTimelinessScore(lv)
	explanations = append(explanations, schemas.RiskExplanation{
		Factor:   "比对标签版本准时情况",
		Score:    timelinessScore,
		Weight:   weights["timeliness"],
		Weighted: timelinessScore * weights["timeliness"],
		Detail:   fmt.Sprintf("版本替换准时风险分 %.1f", timelinessScore),
	})
	totalScore += timelinessScore * weights["timeliness"]

	exceptionScore := s.calculateExceptionScore(req.LabelVersionID)
	explanations = append(explanations, schemas.RiskExplanation{
		Factor:   "异常次数",
		Score:    exceptionScore,
		Weight:   weights["exception"],
		Weighted: exceptionScore * weights["exception"],
		Detail:   fmt.Sprintf("关联异常事件风险分 %.1f", exceptionScore),
	})
	totalScore += exceptionScore * weights["exception"]

	riskLevel := "low"
	if totalScore >= 70 {
		riskLevel = "high"
	} else if totalScore >= 40 {
		riskLevel = "medium"
	}

	return &schemas.RiskCalculateResult{
		LabelVersionID: req.LabelVersionID,
		RiskScore:      totalScore,
		RiskLevel:      riskLevel,
		Explanations:   explanations,
	}, nil
}

func (s *RiskCalculatorService) getWeights() map[string]float64 {
	weights := map[string]float64{
		"status":      0.25,
		"declaration": 0.25,
		"timeliness":  0.25,
		"exception":   0.25,
	}
	cfg, err := s.statsRepo.GetConfigValue("risk_weights")
	if err == nil {
		if w, ok := cfg.Value["status"]; ok {
			if v, ok := w.(float64); ok {
				weights["status"] = v
			}
		}
		if w, ok := cfg.Value["declaration"]; ok {
			if v, ok := w.(float64); ok {
				weights["declaration"] = v
			}
		}
		if w, ok := cfg.Value["timeliness"]; ok {
			if v, ok := w.(float64); ok {
				weights["timeliness"] = v
			}
		}
		if w, ok := cfg.Value["exception"]; ok {
			if v, ok := w.(float64); ok {
				weights["exception"] = v
			}
		}
	}
	return weights
}

func (s *RiskCalculatorService) calculateStatusScore(status string) float64 {
	scores := map[string]float64{
		"draft":        20,
		"under_review": 30,
		"approved":     15,
		"rejected":     80,
		"frozen":       10,
		"effective":    5,
		"replaced":     40,
		"archived":     0,
	}
	if score, ok := scores[status]; ok {
		return score
	}
	return 50
}

func (s *RiskCalculatorService) calculateDeclarationScore(labelVersionID uint) float64 {
	hasInconsistent, err := s.roRepo.HasInconsistentDeclarations(labelVersionID)
	if err != nil {
		return 50
	}
	if hasInconsistent {
		return 85
	}
	return 10
}

func (s *RiskCalculatorService) calculateTimelinessScore(lv *models.LabelVersion) float64 {
	if lv.Status == "replaced" {
		return 60
	}
	if lv.Status == "effective" {
		return 5
	}
	if lv.Status == "frozen" {
		return 15
	}
	return 30
}

func (s *RiskCalculatorService) calculateExceptionScore(labelVersionID uint) float64 {
	exceptionCount, err := s.eeRepo.CountByExceptionType("old_version_misuse")
	if err != nil {
		return 30
	}
	if exceptionCount > 5 {
		return 90
	}
	if exceptionCount > 2 {
		return 60
	}
	if exceptionCount > 0 {
		return 35
	}
	return 5
}
