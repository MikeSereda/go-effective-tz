package http

import (
	"database/sql"
	"mikesereda/go-gin/modules/logger"
	"mikesereda/go-gin/modules/subscriptions/http/handlers"
	"mikesereda/go-gin/modules/subscriptions/repository"
	"mikesereda/go-gin/modules/subscriptions/usecase"

	"github.com/gin-gonic/gin"
)

func RegisterSubsEndpoints(ginEngine *gin.Engine, db *sql.DB, log *logger.Logger) {
	repo := repository.NewSubsRepo(db, log)
	useCase := usecase.NewSubsUC(repo, log)
	subsHandler := handlers.NewSubsHandler(useCase, log)
	
	api := ginEngine.Group("/subscriptions")
	api.GET("", subsHandler.GetSubs)
	api.GET("/sub", subsHandler.GetSubByPK)
	api.POST("", subsHandler.PostSub)
	api.PATCH("", subsHandler.PatchSub)
	api.DELETE("", subsHandler.DeleteSub)
	api.GET("/totalCost", subsHandler.GetSubsTotalCost)
}	