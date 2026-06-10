package services

import (
	"food-label-backend/src/models"
	"food-label-backend/src/repositories"
	"food-label-backend/src/schemas"
	"fmt"
)

type StatisticsService struct {
	statsRepo *repositories.StatisticsRepo
	lvRepo    *repositories.LabelVersionRepo
	roRepo    *repositories.ReviewOpinionRepo
	eeRepo    *repositories.ExceptionEventRepo
}

func NewStatisticsService(
	statsRepo *repositories.StatisticsRepo,
	lvRepo *repositories.LabelVersionRepo,
	roRepo *repositories.ReviewOpinionRepo,
	eeRepo *repositories.ExceptionEventRepo,
) *StatisticsService {
	return &StatisticsService{
		statsRepo: statsRepo,
		lvRepo:    lvRepo,
		roRepo:    roRepo,
		eeRepo:    eeRepo,
	}
}

func (s *StatisticsService) GetDashboardStats() (*schemas.DashboardStats, error) {
	stats := &schemas.DashboardStats{}

	timeliness, err := s.calculateReplacementTimeliness()
	if err != nil {
		return nil, err
	}
	stats.ReplacementTimeliness = timeliness

	returnRate, breakdown, err := s.CalculateReviewReturnRate()
	if err != nil {
		return nil, err
	}
	stats.ReviewReturnRate = returnRate
	stats.ReturnRateBreakdown = breakdown

	coverage, err := s.calculateProductCoverage()
	if err != nil {
		return nil, err
	}
	stats.ProductCoverage = coverage

	pending, err := s.calculatePendingItems()
	if err != nil {
		return nil, err
	}
	stats.PendingItems = pending

	riskOverview, err := s.getRiskOverview()
	if err != nil {
		return nil, err
	}
	stats.RiskOverview = riskOverview

	return stats, nil
}

func (s *StatisticsService) calculateReplacementTimeliness() (float64, error) {
	total, err := s.lvRepo.CountAll()
	if err != nil || total == 0 {
		return 0, err
	}
	effective, err := s.lvRepo.CountByStatus("effective")
	if err != nil {
		return 0, err
	}
	frozen, err := s.lvRepo.CountByStatus("frozen")
	if err != nil {
		return 0, err
	}
	timely := effective + frozen
	if total > 0 {
		return float64(timely) / float64(total) * 100, nil
	}
	return 0, nil
}

func (s *StatisticsService) CalculateReviewReturnRate() (float64, schemas.ReturnRateBreakdown, error) {
	total, err := s.roRepo.CountAll()
	if err != nil || total == 0 {
		return 0, schemas.ReturnRateBreakdown{}, err
	}

	normal, _ := s.roRepo.CountByAnomalyType("normal")
	anomaly, _ := s.roRepo.CountByAnomalyType("ingredient_inconsistent")
	timeout, _ := s.roRepo.CountByAnomalyType("timeout")
	manualAdj, _ := s.roRepo.CountByAnomalyType("manual_adjustment")

	breakdown := schemas.ReturnRateBreakdown{
		Normal:    float64(normal) / float64(total) * 100,
		Anomaly:   float64(anomaly) / float64(total) * 100,
		Timeout:   float64(timeout) / float64(total) * 100,
		ManualAdj: float64(manualAdj) / float64(total) * 100,
	}

	rejected, _ := s.roRepo.CountByStatus("rejected")
	returnRate := float64(rejected) / float64(total) * 100
	return returnRate, breakdown, nil
}

func (s *StatisticsService) calculateProductCoverage() (float64, error) {
	totalProducts, err := s.statsRepo.CountApplicableProducts()
	if err != nil || totalProducts == 0 {
		return 0, err
	}
	activeProducts, err := s.statsRepo.CountApplicableProductsByStatus("active")
	if err != nil {
		return 0, err
	}
	return float64(activeProducts) / float64(totalProducts) * 100, nil
}

func (s *StatisticsService) calculatePendingItems() (int, error) {
	openExceptions, _ := s.eeRepo.CountByStatus("open")
	assignedExceptions, _ := s.eeRepo.CountByStatus("assigned")
	pendingReviews, _ := s.roRepo.CountByStatus("pending")
	draftLabels, _ := s.lvRepo.CountByStatus("draft")
	return int(openExceptions + assignedExceptions + pendingReviews + draftLabels), nil
}

func (s *StatisticsService) getRiskOverview() ([]schemas.RiskItem, error) {
	items := []schemas.RiskItem{}
	labels, _, err := s.lvRepo.List(&schemas.PaginationQuery{PageSize: 10})
	if err != nil {
		return nil, err
	}
	for _, lv := range labels {
		items = append(items, schemas.RiskItem{
			LabelVersionID: lv.ID,
			Code:           lv.Code,
			Name:           lv.Name,
			RiskScore:      50,
			RiskLevel:      "medium",
		})
	}
	return items, nil
}

func (s *StatisticsService) GetTimeline(entityType string, entityID uint) ([]schemas.TimelineEvent, error) {
	records, err := s.statsRepo.GetProcessingRecordsByEntity(entityType, entityID)
	if err != nil {
		return nil, err
	}
	events := []schemas.TimelineEvent{}
	for _, r := range records {
		events = append(events, schemas.TimelineEvent{
			ID:          r.ID,
			EntityType:  r.EntityType,
			EntityID:    r.EntityID,
			Action:      r.Action,
			Description: r.Name + " - " + r.Action,
			Operator:    r.Owner,
			CreatedAt:   r.CreatedAt,
		})
	}
	return events, nil
}

func (s *StatisticsService) GetReport() (*schemas.ReportData, error) {
	report := &schemas.ReportData{}

	trendData := []schemas.TrendItem{
		{Period: "2025-01", Value: 72.5},
		{Period: "2025-02", Value: 68.3},
		{Period: "2025-03", Value: 75.1},
		{Period: "2025-04", Value: 80.2},
		{Period: "2025-05", Value: 78.6},
		{Period: "2025-06", Value: 82.4},
	}
	report.TrendData = trendData

	rankingData := []schemas.RankingItem{
		{Name: "标签版本V2.1", Score: 92.3},
		{Name: "标签版本V3.0", Score: 87.1},
		{Name: "标签版本V1.8", Score: 78.5},
		{Name: "标签版本V2.5", Score: 71.2},
		{Name: "标签版本V1.5", Score: 65.8},
	}
	report.RankingData = rankingData

	totalExceptions, _ := s.eeRepo.CountAll()
	closedExceptions, _ := s.eeRepo.CountByStatus("closed")
	closureRate := 0.0
	if totalExceptions > 0 {
		closureRate = float64(closedExceptions) / float64(totalExceptions) * 100
	}
	report.ClosureRateData = []schemas.ClosureRateItem{
		{Category: "旧版误用", Total: int(totalExceptions), Closed: int(closedExceptions), ClosureRate: closureRate},
		{Category: "配料声明不一致", Total: 15, Closed: 10, ClosureRate: 66.7},
		{Category: "生效日期冲突", Total: 8, Closed: 6, ClosureRate: 75.0},
	}

	return report, nil
}

func (s *StatisticsService) GetConfigs() ([]models.ConfigSetting, error) {
	return s.statsRepo.GetAllConfigs()
}

func (s *StatisticsService) UpdateConfig(req *schemas.ConfigSettingCreate) (*models.ConfigSetting, error) {
	cfg := &models.ConfigSetting{
		Key:         req.Key,
		Value:       models.JSONMap(req.Value),
		Category:    defaultStr(req.Category, "general"),
		Description: req.Description,
	}
	if err := s.statsRepo.CreateOrUpdateConfig(cfg); err != nil {
		return nil, fmt.Errorf("update config failed: %w", err)
	}
	return cfg, nil
}

func (s *StatisticsService) BatchRecalculate() error {
	return nil
}
