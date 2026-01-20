package main

import (
	"mikesereda/go-gin/internal/config"
	httpServer "mikesereda/go-gin/internal/http"
	"mikesereda/go-gin/internal/storage/postgres"
	"mikesereda/go-gin/modules/logger"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg)
	storage := postgres.NewPostgres(cfg, log)
	g := gin.Default()

	httpServer.SetupRouter(g, cfg, storage.Db, log)
	err := g.Run(":8080")
	if err != nil {
		log.Error(err.Error(), "main")
	}
	log.Info("Server started on :8080", "main")
}
