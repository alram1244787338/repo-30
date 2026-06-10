package api

import (
	"food-label-backend/src/db"
	"food-label-backend/src/repositories"
	"food-label-backend/src/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	labelVersionSvc *services.LabelVersionService
	reviewOpinionSvc *services.ReviewOpinionService
	exceptionEventSvc *services.ExceptionEventService
	riskCalcSvc *services.RiskCalculatorService
	statisticsSvc *services.StatisticsService
}

func NewHandler() *Handler {
	database := db.GetDB()
	lvRepo := repositories.NewLabelVersionRepo(database)
	roRepo := repositories.NewReviewOpinionRepo(database)
	eeRepo := repositories.NewExceptionEventRepo(database)
	statsRepo := repositories.NewStatisticsRepo(database)

	return &Handler{
		labelVersionSvc:  services.NewLabelVersionService(lvRepo),
		reviewOpinionSvc: services.NewReviewOpinionService(roRepo),
		exceptionEventSvc: services.NewExceptionEventService(eeRepo, statsRepo),
		riskCalcSvc:      services.NewRiskCalculatorService(lvRepo, roRepo, eeRepo, statsRepo),
		statisticsSvc:    services.NewStatisticsService(statsRepo, lvRepo, roRepo, eeRepo),
	}
}

func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.Use(corsMiddleware())

	h := NewHandler()

	api := r.Group("/api/v1")
	{
		api.GET("/label-versions", h.ListLabelVersions)
		api.POST("/label-versions", h.CreateLabelVersion)
		api.GET("/label-versions/:id", h.GetLabelVersion)
		api.PUT("/label-versions/:id", h.UpdateLabelVersion)
		api.PUT("/label-versions/:id/status", h.TransitionLabelVersionStatus)
		api.DELETE("/label-versions/:id", h.DeleteLabelVersion)

		api.GET("/review-opinions", h.ListReviewOpinions)
		api.POST("/review-opinions", h.CreateReviewOpinion)
		api.GET("/review-opinions/:id", h.GetReviewOpinion)
		api.PUT("/review-opinions/:id/status", h.UpdateReviewOpinionStatus)
		api.PUT("/review-opinions/:id/stage", h.TransitionReviewOpinionStage)

		api.GET("/exception-events", h.ListExceptionEvents)
		api.POST("/exception-events", h.CreateExceptionEvent)
		api.GET("/exception-events/:id", h.GetExceptionEvent)
		api.PUT("/exception-events/:id/assign", h.AssignExceptionEvent)
		api.PUT("/exception-events/:id/close", h.CloseExceptionEvent)
		api.PUT("/exception-events/:id/remark", h.AddExceptionEventRemark)

		api.POST("/risk/calculate", h.CalculateRisk)

		api.GET("/statistics/dashboard", h.GetDashboardStats)
		api.GET("/statistics/rejection-rate", h.GetRejectionRateBreakdown)
		api.GET("/statistics/timeline/:entityType/:entityId", h.GetTimeline)
		api.GET("/statistics/report", h.GetReport)
		api.POST("/statistics/batch-recalculate", h.BatchRecalculate)

		api.GET("/configs", h.GetConfigs)
		api.POST("/configs", h.UpdateConfig)

		api.POST("/seed", h.SeedData)
	}

	return r
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
