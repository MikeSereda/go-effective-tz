package http

import (
	"database/sql"
	"mikesereda/go-gin/internal/config"
	"mikesereda/go-gin/modules/logger"
	subsHttp "mikesereda/go-gin/modules/subscriptions/http"

	"github.com/gin-gonic/gin"
)

func SetupRouter(g *gin.Engine ,appConfig *config.Config, db *sql.DB, log *logger.Logger) {
	// gin.SetMode(gin.ReleaseMode)
	subsHttp.RegisterSubsEndpoints(g, db, log)
}
