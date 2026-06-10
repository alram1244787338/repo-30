package seed

import (
	"food-label-backend/src/models"
	"fmt"
	"time"

	"gorm.io/gorm"
)

func Run(db *gorm.DB) {
	seedConfigSettings(db)
	seedLabelVersions(db)
	seedIngredientDeclarations(db)
	seedNutritionFacts(db)
	seedPackageSpecs(db)
	seedReviewOpinions(db)
	seedApplicableProducts(db)
	seedEffectiveDates(db)
	seedProcessingRecords(db)
	seedExceptionEvents(db)
	fmt.Println("All seed data inserted successfully")
}

func seedConfigSettings(db *gorm.DB) {
	configs := []models.ConfigSetting{
		{Key: "misuse_threshold_days", Value: models.JSONMap{"days": float64(7)}, Category: "threshold", Description: "旧版误用超期阈值（天）"},
		{Key: "risk_weights", Value: models.JSONMap{"status": 0.25, "declaration": 0.25, "timeliness": 0.25, "exception": 0.25}, Category: "scoring", Description: "风险评分权重配置"},
		{Key: "status_machine", Value: models.JSONMap{"initial": "draft", "transitions": map[string]interface{}{"draft": []string{"under_review", "archived"}, "under_review": []string{"approved", "rejected", "draft"}, "approved": []string{"frozen", "archived"}, "frozen": []string{"effective", "archived"}, "effective": []string{"replaced", "archived"}}}, Category: "state_machine", Description: "标签版本状态机配置"},
		{Key: "return_rate_categories", Value: models.JSONMap{"categories": []string{"normal", "anomaly", "timeout", "manual_adjustment"}}, Category: "statistics", Description: "审核退回率分类配置"},
		{Key: "nutrition_conflict_window", Value: models.JSONMap{"hours": float64(24)}, Category: "threshold", Description: "营养成分表资源占用冲突时间窗口（小时）"},
	}
	for _, cfg := range configs {
		db.Where("key = ?", cfg.Key).FirstOrCreate(&cfg)
	}
}

func seedLabelVersions(db *gorm.DB) {
	items := []models.LabelVersion{
		{Code: "LV-2025-001", Name: "纯牛奶标签V2.1", Status: "effective", Owner: "张法规", LabelRevision: "V2.1", Remark: "已生效版本"},
		{Code: "LV-2025-002", Name: "酸奶标签V3.0", Status: "frozen", Owner: "李品控", LabelRevision: "V3.0", Remark: "已冻结待生效"},
		{Code: "LV-2025-003", Name: "果汁标签V1.8", Status: "under_review", Owner: "王设计", LabelRevision: "V1.8", Remark: "审核中"},
		{Code: "LV-2025-004", Name: "饼干标签V2.5", Status: "draft", Owner: "张法规", LabelRevision: "V2.5", Remark: "草稿阶段"},
		{Code: "LV-2025-005", Name: "方便面标签V4.0", Status: "approved", Owner: "李品控", LabelRevision: "V4.0", Remark: "已批准"},
		{Code: "LV-2025-006", Name: "矿泉水标签V1.2", Status: "replaced", Owner: "王设计", LabelRevision: "V1.2", Remark: "已被替换"},
		{Code: "LV-2025-007", Name: "巧克力标签V2.0", Status: "rejected", Owner: "张法规", LabelRevision: "V2.0", Remark: "审核退回"},
		{Code: "LV-2025-008", Name: "薯片标签V3.1", Status: "effective", Owner: "李品控", LabelRevision: "V3.1", Remark: "已生效"},
	}
	for _, item := range items {
		db.Where("code = ?", item.Code).FirstOrCreate(&item)
	}
}

func seedIngredientDeclarations(db *gorm.DB) {
	items := []models.IngredientDeclaration{
		{Code: "ID-2025-001", Name: "纯牛奶配料声明", Status: "approved", Owner: "张法规", Declaration: "生牛乳", Remark: "单一配料"},
		{Code: "ID-2025-002", Name: "酸奶配料声明", Status: "approved", Owner: "李品控", Declaration: "生牛乳、白砂糖、嗜热链球菌、保加利亚乳杆菌", Remark: "含糖版本"},
		{Code: "ID-2025-003", Name: "果汁配料声明", Status: "draft", Owner: "王设计", Declaration: "水、浓缩橙汁、白砂糖、柠檬酸、维生素C", Remark: "待审核"},
		{Code: "ID-2025-004", Name: "饼干配料声明", Status: "under_review", Owner: "张法规", Declaration: "小麦粉、白砂糖、植物油、鸡蛋、食品添加剂（碳酸氢钠）", Remark: "含过敏原"},
		{Code: "ID-2025-005", Name: "方便面配料声明", Status: "approved", Owner: "李品控", Declaration: "面饼：小麦粉、棕榈油；调料包：食盐、味精、香辛料", Remark: "多包配料"},
		{Code: "ID-2025-006", Name: "矿泉水配料声明", Status: "archived", Owner: "王设计", Declaration: "天然矿泉水", Remark: "已归档"},
		{Code: "ID-2025-007", Name: "巧克力配料声明", Status: "rejected", Owner: "张法规", Declaration: "可可液块、白砂糖、可可脂、乳脂、磷脂", Remark: "配料声明不一致"},
	}
	for _, item := range items {
		db.Where("code = ?", item.Code).FirstOrCreate(&item)
	}
}

func seedNutritionFacts(db *gorm.DB) {
	items := []models.NutritionFact{
		{Code: "NF-2025-001", Name: "纯牛奶营养成分表", Status: "approved", Owner: "张法规", NutritionData: models.JSONMap{"energy": "261kJ", "protein": "3.3g", "fat": "3.6g", "carbohydrate": "5.0g", "sodium": "65mg"}, Remark: "每100ml"},
		{Code: "NF-2025-002", Name: "酸奶营养成分表", Status: "approved", Owner: "李品控", NutritionData: models.JSONMap{"energy": "301kJ", "protein": "2.8g", "fat": "2.7g", "carbohydrate": "10.0g", "sodium": "50mg"}, Remark: "每100g"},
		{Code: "NF-2025-003", Name: "果汁营养成分表", Status: "draft", Owner: "王设计", NutritionData: models.JSONMap{"energy": "180kJ", "protein": "0.5g", "fat": "0g", "carbohydrate": "10.5g", "sodium": "5mg"}, Remark: "每100ml"},
		{Code: "NF-2025-004", Name: "饼干营养成分表", Status: "under_review", Owner: "张法规", NutritionData: models.JSONMap{"energy": "2000kJ", "protein": "7.5g", "fat": "20.0g", "carbohydrate": "65.0g", "sodium": "450mg"}, Remark: "每100g"},
		{Code: "NF-2025-005", Name: "方便面营养成分表", Status: "approved", Owner: "李品控", NutritionData: models.JSONMap{"energy": "1900kJ", "protein": "9.0g", "fat": "18.0g", "carbohydrate": "58.0g", "sodium": "1800mg"}, Remark: "每100g"},
		{Code: "NF-2025-006", Name: "矿泉水营养成分表", Status: "archived", Owner: "王设计", NutritionData: models.JSONMap{"calcium": "4.0mg", "magnesium": "2.0mg", "potassium": "0.5mg", "sodium": "1.5mg"}, Remark: "已归档"},
	}
	for _, item := range items {
		db.Where("code = ?", item.Code).FirstOrCreate(&item)
	}
}

func seedPackageSpecs(db *gorm.DB) {
	items := []models.PackageSpec{
		{Code: "PS-2025-001", Name: "纯牛奶利乐包250ml", Status: "approved", Owner: "张法规", MaterialCode: "MAT-TB-250", Remark: "利乐砖"},
		{Code: "PS-2025-002", Name: "酸奶杯装200g", Status: "approved", Owner: "李品控", MaterialCode: "MAT-CP-200", Remark: "PP杯"},
		{Code: "PS-2025-003", Name: "果汁PET瓶500ml", Status: "draft", Owner: "王设计", MaterialCode: "MAT-PET-500", Remark: "PET瓶"},
		{Code: "PS-2025-004", Name: "饼干盒装180g", Status: "under_review", Owner: "张法规", MaterialCode: "MAT-BX-180", Remark: "纸盒内衬"},
		{Code: "PS-2025-005", Name: "方便面桶装110g", Status: "approved", Owner: "李品控", MaterialCode: "MAT-BKT-110", Remark: "纸桶"},
		{Code: "PS-2025-006", Name: "矿泉水PET瓶550ml", Status: "archived", Owner: "王设计", MaterialCode: "MAT-PET-550", Remark: "已归档"},
	}
	for _, item := range items {
		db.Where("code = ?", item.Code).FirstOrCreate(&item)
	}
}

func seedReviewOpinions(db *gorm.DB) {
	items := []models.ReviewOpinion{
		{Code: "RO-2025-001", Name: "纯牛奶标签审核意见", Status: "approved", Owner: "张法规", EffectiveBatch: "B2025-001", LabelVersionID: uintPtr(1), Content: "标签版次清晰，配料声明完整", Stage: "completed", AnomalyType: "normal", Remark: "正常通过"},
		{Code: "RO-2025-002", Name: "酸奶标签审核意见", Status: "pending", Owner: "李品控", EffectiveBatch: "B2025-002", LabelVersionID: uintPtr(2), Content: "营养成分表需更新钠含量", Stage: "initial_review", AnomalyType: "normal", Remark: "待修改"},
		{Code: "RO-2025-003", Name: "果汁标签审核意见", Status: "rejected", Owner: "王设计", EffectiveBatch: "B2025-003", LabelVersionID: uintPtr(3), Content: "配料声明与实际配方不一致", Stage: "collection", AnomalyType: "ingredient_inconsistent", Remark: "配料声明不一致"},
		{Code: "RO-2025-004", Name: "饼干标签审核意见", Status: "pending", Owner: "张法规", EffectiveBatch: "B2025-004", LabelVersionID: uintPtr(4), Content: "过敏原标识缺失", Stage: "collection", AnomalyType: "normal", Remark: "需补充过敏原"},
		{Code: "RO-2025-005", Name: "方便面标签审核意见", Status: "approved", Owner: "李品控", EffectiveBatch: "B2025-005", LabelVersionID: uintPtr(5), Content: "多包配料标注清晰", Stage: "completed", AnomalyType: "normal", Remark: "正常通过"},
		{Code: "RO-2025-006", Name: "矿泉水标签审核意见", Status: "rejected", Owner: "王设计", EffectiveBatch: "B2025-006", LabelVersionID: uintPtr(6), Content: "审核超时未提交", Stage: "collection", AnomalyType: "timeout", Remark: "超时"},
		{Code: "RO-2025-007", Name: "巧克力标签审核意见", Status: "rejected", Owner: "张法规", EffectiveBatch: "B2025-007", LabelVersionID: uintPtr(7), Content: "配料声明与包装不一致，需人工调整", Stage: "initial_review", AnomalyType: "manual_adjustment", Remark: "人工调整"},
		{Code: "RO-2025-008", Name: "薯片标签审核意见", Status: "approved", Owner: "李品控", EffectiveBatch: "B2025-008", LabelVersionID: uintPtr(8), Content: "标签版次更新完成", Stage: "completed", AnomalyType: "normal", Remark: "正常通过"},
	}
	for _, item := range items {
		db.Where("code = ?", item.Code).FirstOrCreate(&item)
	}
}

func seedApplicableProducts(db *gorm.DB) {
	items := []models.ApplicableProduct{
		{Code: "AP-2025-001", Name: "纯牛奶250ml", Status: "active", Owner: "张法规", LabelRevision: "V2.1", LabelVersionID: uintPtr(1), Remark: "主力产品"},
		{Code: "AP-2025-002", Name: "酸奶200g原味", Status: "active", Owner: "李品控", LabelRevision: "V3.0", LabelVersionID: uintPtr(2), Remark: "主力产品"},
		{Code: "AP-2025-003", Name: "果汁500ml橙味", Status: "active", Owner: "王设计", LabelRevision: "V1.8", LabelVersionID: uintPtr(3), Remark: "待更新"},
		{Code: "AP-2025-004", Name: "饼干180g原味", Status: "inactive", Owner: "张法规", LabelRevision: "V2.5", LabelVersionID: uintPtr(4), Remark: "暂停销售"},
		{Code: "AP-2025-005", Name: "方便面110g红烧", Status: "active", Owner: "李品控", LabelRevision: "V4.0", LabelVersionID: uintPtr(5), Remark: "主力产品"},
		{Code: "AP-2025-006", Name: "矿泉水550ml", Status: "inactive", Owner: "王设计", LabelRevision: "V1.2", LabelVersionID: uintPtr(6), Remark: "已下架"},
	}
	for _, item := range items {
		db.Where("code = ?", item.Code).FirstOrCreate(&item)
	}
}

func seedEffectiveDates(db *gorm.DB) {
	items := []models.EffectiveDate{
		{Code: "ED-2025-001", Name: "纯牛奶标签生效日期", Status: "effective", Owner: "张法规", Declaration: "生牛乳", EffectiveDate: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), LabelVersionID: uintPtr(1), Remark: "已生效"},
		{Code: "ED-2025-002", Name: "酸奶标签生效日期", Status: "planned", Owner: "李品控", Declaration: "生牛乳、白砂糖、乳酸菌", EffectiveDate: time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC), LabelVersionID: uintPtr(2), Remark: "计划生效"},
		{Code: "ED-2025-003", Name: "果汁标签生效日期", Status: "planned", Owner: "王设计", Declaration: "水、浓缩橙汁、白砂糖", EffectiveDate: time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC), LabelVersionID: uintPtr(3), Remark: "待审核后生效"},
		{Code: "ED-2025-004", Name: "饼干标签生效日期", Status: "conflict", Owner: "张法规", Declaration: "小麦粉、白砂糖、植物油", EffectiveDate: time.Date(2025, 6, 15, 0, 0, 0, 0, time.UTC), LabelVersionID: uintPtr(4), Remark: "生效日期冲突"},
		{Code: "ED-2025-005", Name: "方便面标签生效日期", Status: "effective", Owner: "李品控", Declaration: "小麦粉、棕榈油、食盐", EffectiveDate: time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC), LabelVersionID: uintPtr(5), Remark: "已生效"},
		{Code: "ED-2025-006", Name: "矿泉水标签生效日期", Status: "expired", Owner: "王设计", Declaration: "天然矿泉水", EffectiveDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), LabelVersionID: uintPtr(6), Remark: "已过期"},
	}
	for _, item := range items {
		db.Where("code = ?", item.Code).FirstOrCreate(&item)
	}
}

func seedProcessingRecords(db *gorm.DB) {
	items := []models.ProcessingRecord{
		{Code: "PR-2025-001", Name: "纯牛奶标签创建", Status: "completed", Owner: "张法规", NutritionData: models.JSONMap{}, Action: "create", EntityType: "label_version", EntityID: 1, Remark: "初始创建"},
		{Code: "PR-2025-002", Name: "纯牛奶标签审核", Status: "completed", Owner: "李品控", NutritionData: models.JSONMap{}, Action: "review", EntityType: "label_version", EntityID: 1, Remark: "审核通过"},
		{Code: "PR-2025-003", Name: "纯牛奶标签冻结", Status: "completed", Owner: "张法规", NutritionData: models.JSONMap{}, Action: "freeze", EntityType: "label_version", EntityID: 1, Remark: "冻结生效"},
		{Code: "PR-2025-004", Name: "酸奶标签创建", Status: "completed", Owner: "李品控", NutritionData: models.JSONMap{}, Action: "create", EntityType: "label_version", EntityID: 2, Remark: "初始创建"},
		{Code: "PR-2025-005", Name: "酸奶标签审核", Status: "pending", Owner: "王设计", NutritionData: models.JSONMap{}, Action: "review", EntityType: "label_version", EntityID: 2, Remark: "审核中"},
		{Code: "PR-2025-006", Name: "果汁标签异常处理", Status: "in_progress", Owner: "张法规", NutritionData: models.JSONMap{"energy": "180kJ"}, Action: "exception_handle", EntityType: "exception_event", EntityID: 3, Remark: "处理配料声明不一致"},
		{Code: "PR-2025-007", Name: "饼干标签复核", Status: "pending", Owner: "李品控", NutritionData: models.JSONMap{"protein": "7.5g"}, Action: "recheck", EntityType: "label_version", EntityID: 4, Remark: "营养成分复核"},
	}
	for _, item := range items {
		db.Where("code = ?", item.Code).FirstOrCreate(&item)
	}
}

func seedExceptionEvents(db *gorm.DB) {
	items := []models.ExceptionEvent{
		{Code: "EE-2025-001", Name: "矿泉水旧版标签误用", Status: "open", Owner: "张法规", MaterialCode: "MAT-PET-550", Priority: "high", ExceptionType: "old_version_misuse", Description: "已替换版本V1.2的包材仍在生产线上使用，超过7天未处理", LabelVersionID: uintPtr(6), Assignee: "", Remark: "紧急"},
		{Code: "EE-2025-002", Name: "巧克力配料声明不一致", Status: "assigned", Owner: "李品控", MaterialCode: "MAT-BX-200", Priority: "high", ExceptionType: "ingredient_inconsistent", Description: "包装配料声明与实际配方不一致，可可脂含量标注有误", LabelVersionID: uintPtr(7), Assignee: "王设计", Remark: "已分派"},
		{Code: "EE-2025-003", Name: "饼干生效日期冲突", Status: "open", Owner: "王设计", MaterialCode: "MAT-BX-180", Priority: "medium", ExceptionType: "effective_date_conflict", Description: "饼干标签V2.5生效日期与现有版本V2.0生效日期重叠", LabelVersionID: uintPtr(4), Assignee: "", Remark: "待处理"},
		{Code: "EE-2025-004", Name: "果汁配料声明超时未审核", Status: "closed", Owner: "张法规", MaterialCode: "MAT-PET-500", Priority: "low", ExceptionType: "review_timeout", Description: "果汁标签V1.8审核意见超时5天未提交", LabelVersionID: uintPtr(3), Assignee: "李品控", Remark: "已关闭"},
		{Code: "EE-2025-005", Name: "方便面包材编码错误", Status: "open", Owner: "李品控", MaterialCode: "MAT-BKT-110", Priority: "medium", ExceptionType: "material_code_error", Description: "方便面桶装包材编码与标签版本不匹配", LabelVersionID: uintPtr(5), Assignee: "", Remark: "待确认"},
		{Code: "EE-2025-006", Name: "薯片旧版标签误用", Status: "open", Owner: "张法规", MaterialCode: "MAT-BG-150", Priority: "high", ExceptionType: "old_version_misuse", Description: "薯片旧版V2.8标签仍在使用，已超过阈值天数", LabelVersionID: uintPtr(8), Assignee: "", Remark: "高优先级"},
		{Code: "EE-2025-007", Name: "纯牛奶营养成分表冲突", Status: "assigned", Owner: "王设计", MaterialCode: "MAT-TB-250", Priority: "medium", ExceptionType: "nutrition_conflict", Description: "同一营养成分表在同一时间窗口内被两个标签版本占用", LabelVersionID: uintPtr(1), Assignee: "李品控", Remark: "需协调"},
		{Code: "EE-2025-008", Name: "酸奶标签版次错乱", Status: "closed", Owner: "李品控", MaterialCode: "MAT-CP-200", Priority: "low", ExceptionType: "revision_error", Description: "酸奶标签版次V3.0与V2.9内容相同，疑似版次跳号", LabelVersionID: uintPtr(2), Assignee: "张法规", Remark: "已复盘关闭"},
	}
	for _, item := range items {
		db.Where("code = ?", item.Code).FirstOrCreate(&item)
	}
}

func uintPtr(v uint) *uint {
	return &v
}
