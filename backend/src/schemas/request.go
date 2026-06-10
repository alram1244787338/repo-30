package schemas

import "time"

type LabelVersionCreate struct {
	Code          string `json:"code" binding:"required"`
	Name          string `json:"name" binding:"required"`
	Status        string `json:"status"`
	Owner         string `json:"owner" binding:"required"`
	LabelRevision string `json:"label_revision" binding:"required"`
	Remark        string `json:"remark"`
}

type LabelVersionUpdate struct {
	Name          string `json:"name"`
	Status        string `json:"status"`
	Owner         string `json:"owner"`
	LabelRevision string `json:"label_revision"`
	Remark        string `json:"remark"`
}

type IngredientDeclarationCreate struct {
	Code        string `json:"code" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Status      string `json:"status"`
	Owner       string `json:"owner" binding:"required"`
	Declaration string `json:"declaration" binding:"required"`
	Remark      string `json:"remark"`
}

type NutritionFactCreate struct {
	Code          string                 `json:"code" binding:"required"`
	Name          string                 `json:"name" binding:"required"`
	Status        string                 `json:"status"`
	Owner         string                 `json:"owner" binding:"required"`
	NutritionData map[string]interface{} `json:"nutrition_data"`
	Remark        string                 `json:"remark"`
}

type PackageSpecCreate struct {
	Code         string `json:"code" binding:"required"`
	Name         string `json:"name" binding:"required"`
	Status       string `json:"status"`
	Owner        string `json:"owner" binding:"required"`
	MaterialCode string `json:"material_code" binding:"required"`
	Remark       string `json:"remark"`
}

type ReviewOpinionCreate struct {
	Code           string `json:"code" binding:"required"`
	Name           string `json:"name" binding:"required"`
	Status         string `json:"status"`
	Owner          string `json:"owner" binding:"required"`
	EffectiveBatch string `json:"effective_batch" binding:"required"`
	LabelVersionID *uint  `json:"label_version_id"`
	Content        string `json:"content" binding:"required"`
	Stage          string `json:"stage"`
	AnomalyType    string `json:"anomaly_type"`
	Remark         string `json:"remark"`
}

type ReviewOpinionStatusUpdate struct {
	Status      string `json:"status" binding:"required"`
	AnomalyType string `json:"anomaly_type"`
}

type ApplicableProductCreate struct {
	Code           string `json:"code" binding:"required"`
	Name           string `json:"name" binding:"required"`
	Status         string `json:"status"`
	Owner          string `json:"owner" binding:"required"`
	LabelRevision  string `json:"label_revision" binding:"required"`
	LabelVersionID *uint  `json:"label_version_id"`
	Remark         string `json:"remark"`
}

type EffectiveDateCreate struct {
	Code          string    `json:"code" binding:"required"`
	Name          string    `json:"name" binding:"required"`
	Status        string    `json:"status"`
	Owner         string    `json:"owner" binding:"required"`
	Declaration   string    `json:"declaration" binding:"required"`
	EffectiveDate time.Time `json:"effective_date" binding:"required"`
	LabelVersionID *uint    `json:"label_version_id"`
	Remark        string    `json:"remark"`
}

type ProcessingRecordCreate struct {
	Code          string                 `json:"code" binding:"required"`
	Name          string                 `json:"name" binding:"required"`
	Status        string                 `json:"status"`
	Owner         string                 `json:"owner" binding:"required"`
	NutritionData map[string]interface{} `json:"nutrition_data"`
	Action        string                 `json:"action" binding:"required"`
	EntityType    string                 `json:"entity_type" binding:"required"`
	EntityID      uint                   `json:"entity_id" binding:"required"`
	Remark        string                 `json:"remark"`
}

type ExceptionEventCreate struct {
	Code           string `json:"code" binding:"required"`
	Name           string `json:"name" binding:"required"`
	Status         string `json:"status"`
	Owner          string `json:"owner" binding:"required"`
	MaterialCode   string `json:"material_code" binding:"required"`
	Priority       string `json:"priority"`
	ExceptionType  string `json:"exception_type" binding:"required"`
	Description    string `json:"description" binding:"required"`
	LabelVersionID *uint  `json:"label_version_id"`
	Assignee       string `json:"assignee"`
	Remark         string `json:"remark"`
}

type ExceptionEventClose struct {
	Assignee string `json:"assignee"`
	Remark   string `json:"remark"`
}

type ExceptionEventAssign struct {
	Assignee string `json:"assignee" binding:"required"`
}

type ConfigSettingCreate struct {
	Key         string                 `json:"key" binding:"required"`
	Value       map[string]interface{} `json:"value" binding:"required"`
	Category    string                 `json:"category"`
	Description string                 `json:"description"`
}

type StatusTransition struct {
	Status string `json:"status" binding:"required"`
	Remark string `json:"remark"`
}

type RiskCalculateRequest struct {
	LabelVersionID uint `json:"label_version_id" binding:"required"`
}

type PaginationQuery struct {
	Page     int    `form:"page" json:"page"`
	PageSize int    `form:"page_size" json:"page_size"`
	Status   string `form:"status" json:"status"`
	Owner    string `form:"owner" json:"owner"`
	Keyword  string `form:"keyword" json:"keyword"`
}
