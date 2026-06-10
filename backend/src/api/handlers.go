package api

import (
	"food-label-backend/src/db"
	"food-label-backend/src/models"
	"food-label-backend/src/schemas"
	"food-label-backend/src/seed"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (h *Handler) ListLabelVersions(c *gin.Context) {
	var query schemas.PaginationQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	items, total, err := h.labelVersionSvc.List(&query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.PaginatedResponse{
		Success: true, Data: items, Total: total,
		Page: query.Page, PerPage: query.PageSize,
	})
}

func (h *Handler) CreateLabelVersion(c *gin.Context) {
	var req schemas.LabelVersionCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	item, err := h.labelVersionSvc.Create(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, schemas.APIResponse{Success: true, Data: item})
}

func (h *Handler) GetLabelVersion(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: "invalid id"})
		return
	}
	item, err := h.labelVersionSvc.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, schemas.APIResponse{Success: false, Error: "not found"})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Data: item})
}

func (h *Handler) UpdateLabelVersion(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: "invalid id"})
		return
	}
	var req schemas.LabelVersionUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	item, err := h.labelVersionSvc.Update(uint(id), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Data: item})
}

func (h *Handler) TransitionLabelVersionStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: "invalid id"})
		return
	}
	var req schemas.StatusTransition
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	item, err := h.labelVersionSvc.TransitionStatus(uint(id), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Data: item})
}

func (h *Handler) DeleteLabelVersion(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: "invalid id"})
		return
	}
	if err := h.labelVersionSvc.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Message: "deleted"})
}

func (h *Handler) ListReviewOpinions(c *gin.Context) {
	var query schemas.PaginationQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	items, total, err := h.reviewOpinionSvc.List(&query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.PaginatedResponse{
		Success: true, Data: items, Total: total,
		Page: query.Page, PerPage: query.PageSize,
	})
}

func (h *Handler) CreateReviewOpinion(c *gin.Context) {
	var req schemas.ReviewOpinionCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	item, err := h.reviewOpinionSvc.Create(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, schemas.APIResponse{Success: true, Data: item})
}

func (h *Handler) GetReviewOpinion(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: "invalid id"})
		return
	}
	item, err := h.reviewOpinionSvc.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, schemas.APIResponse{Success: false, Error: "not found"})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Data: item})
}

func (h *Handler) UpdateReviewOpinionStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: "invalid id"})
		return
	}
	var req schemas.ReviewOpinionStatusUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	item, err := h.reviewOpinionSvc.UpdateStatus(uint(id), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Data: item})
}

func (h *Handler) TransitionReviewOpinionStage(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: "invalid id"})
		return
	}
	var req struct {
		Stage string `json:"stage" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	item, err := h.reviewOpinionSvc.TransitionStage(uint(id), req.Stage)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Data: item})
}

func (h *Handler) ListExceptionEvents(c *gin.Context) {
	var query schemas.PaginationQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	items, total, err := h.exceptionEventSvc.List(&query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.PaginatedResponse{
		Success: true, Data: items, Total: total,
		Page: query.Page, PerPage: query.PageSize,
	})
}

func (h *Handler) CreateExceptionEvent(c *gin.Context) {
	var req schemas.ExceptionEventCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	item, err := h.exceptionEventSvc.Create(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, schemas.APIResponse{Success: true, Data: item})
}

func (h *Handler) GetExceptionEvent(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: "invalid id"})
		return
	}
	item, err := h.exceptionEventSvc.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, schemas.APIResponse{Success: false, Error: "not found"})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Data: item})
}

func (h *Handler) AssignExceptionEvent(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: "invalid id"})
		return
	}
	var req schemas.ExceptionEventAssign
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	item, err := h.exceptionEventSvc.Assign(uint(id), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Data: item})
}

func (h *Handler) CloseExceptionEvent(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: "invalid id"})
		return
	}
	var req schemas.ExceptionEventClose
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	item, err := h.exceptionEventSvc.Close(uint(id), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Data: item})
}

func (h *Handler) AddExceptionEventRemark(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: "invalid id"})
		return
	}
	var req struct {
		Remark string `json:"remark" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	item, err := h.exceptionEventSvc.AddRemark(uint(id), req.Remark)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Data: item})
}

func (h *Handler) CalculateRisk(c *gin.Context) {
	var req schemas.RiskCalculateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	result, err := h.riskCalcSvc.Calculate(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Data: result})
}

func (h *Handler) GetDashboardStats(c *gin.Context) {
	stats, err := h.statisticsSvc.GetDashboardStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Data: stats})
}

func (h *Handler) GetRejectionRateBreakdown(c *gin.Context) {
	_, breakdown, err := h.statisticsSvc.CalculateReviewReturnRate()
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Data: breakdown})
}

func (h *Handler) GetTimeline(c *gin.Context) {
	entityType := c.Param("entityType")
	entityID, err := strconv.ParseUint(c.Param("entityId"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: "invalid entity id"})
		return
	}
	events, err := h.statisticsSvc.GetTimeline(entityType, uint(entityID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Data: events})
}

func (h *Handler) GetReport(c *gin.Context) {
	report, err := h.statisticsSvc.GetReport()
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Data: report})
}

func (h *Handler) BatchRecalculate(c *gin.Context) {
	if err := h.statisticsSvc.BatchRecalculate(); err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Message: "batch recalculation completed"})
}

func (h *Handler) GetConfigs(c *gin.Context) {
	configs, err := h.statisticsSvc.GetConfigs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Data: configs})
}

func (h *Handler) UpdateConfig(c *gin.Context) {
	var req schemas.ConfigSettingCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	cfg, err := h.statisticsSvc.UpdateConfig(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Data: cfg})
}

func (h *Handler) SeedData(c *gin.Context) {
	database := db.GetDB()
	seed.Run(database)
	c.JSON(http.StatusOK, schemas.APIResponse{Success: true, Message: "seed data loaded"})
}

func createGenericEntity(db *gorm.DB, c *gin.Context, entity interface{}) {
	if err := db.Create(entity).Error; err != nil {
		c.JSON(http.StatusInternalServerError, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, schemas.APIResponse{Success: true, Data: entity})
}

func listGenericEntities(db *gorm.DB, c *gin.Context, entities interface{}, total *int64, model interface{}) {
	var query schemas.PaginationQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	q := db.Model(model)
	if query.Status != "" {
		q = q.Where("status = ?", query.Status)
	}
	q.Count(total)
	page := query.Page
	if page < 1 {
		page = 1
	}
	pageSize := query.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	q.Offset((page - 1) * pageSize).Limit(pageSize).Find(entities)
	c.JSON(http.StatusOK, schemas.PaginatedResponse{
		Success: true, Data: entities, Total: *total,
		Page: page, PerPage: pageSize,
	})
}

func createIngredientDeclaration(h *Handler, c *gin.Context) {
	var req schemas.IngredientDeclarationCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	item := &models.IngredientDeclaration{
		Code: req.Code, Name: req.Name, Status: defaultStr(req.Status, "draft"),
		Owner: req.Owner, Declaration: req.Declaration, Remark: req.Remark,
	}
	createGenericEntity(db.GetDB(), c, item)
}

func createNutritionFact(h *Handler, c *gin.Context) {
	var req schemas.NutritionFactCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	item := &models.NutritionFact{
		Code: req.Code, Name: req.Name, Status: defaultStr(req.Status, "draft"),
		Owner: req.Owner, NutritionData: models.JSONMap(req.NutritionData), Remark: req.Remark,
	}
	createGenericEntity(db.GetDB(), c, item)
}

func createPackageSpec(h *Handler, c *gin.Context) {
	var req schemas.PackageSpecCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	item := &models.PackageSpec{
		Code: req.Code, Name: req.Name, Status: defaultStr(req.Status, "draft"),
		Owner: req.Owner, MaterialCode: req.MaterialCode, Remark: req.Remark,
	}
	createGenericEntity(db.GetDB(), c, item)
}

func createApplicableProduct(h *Handler, c *gin.Context) {
	var req schemas.ApplicableProductCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	item := &models.ApplicableProduct{
		Code: req.Code, Name: req.Name, Status: defaultStr(req.Status, "active"),
		Owner: req.Owner, LabelRevision: req.LabelRevision, LabelVersionID: req.LabelVersionID, Remark: req.Remark,
	}
	createGenericEntity(db.GetDB(), c, item)
}

func createEffectiveDate(h *Handler, c *gin.Context) {
	var req schemas.EffectiveDateCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	item := &models.EffectiveDate{
		Code: req.Code, Name: req.Name, Status: defaultStr(req.Status, "planned"),
		Owner: req.Owner, Declaration: req.Declaration, EffectiveDate: req.EffectiveDate,
		LabelVersionID: req.LabelVersionID, Remark: req.Remark,
	}
	createGenericEntity(db.GetDB(), c, item)
}

func createProcessingRecord(h *Handler, c *gin.Context) {
	var req schemas.ProcessingRecordCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, schemas.APIResponse{Success: false, Error: err.Error()})
		return
	}
	item := &models.ProcessingRecord{
		Code: req.Code, Name: req.Name, Status: defaultStr(req.Status, "pending"),
		Owner: req.Owner, NutritionData: models.JSONMap(req.NutritionData),
		Action: req.Action, EntityType: req.EntityType, EntityID: req.EntityID, Remark: req.Remark,
	}
	createGenericEntity(db.GetDB(), c, item)
}

func defaultStr(val, def string) string {
	if val == "" {
		return def
	}
	return val
}
