package handlers

import (
	"mikesereda/go-gin/modules/logger"
	"mikesereda/go-gin/modules/subscriptions/usecase"
)

type subsHandler struct {
	subsUC *usecase.SubsUC
	log *logger.Logger
}
func NewSubsHandler(subsUC *usecase.SubsUC, log *logger.Logger) *subsHandler {
	return &subsHandler{
		subsUC: subsUC,
		log: log,
	}
}
