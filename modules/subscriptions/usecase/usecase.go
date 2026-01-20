package usecase

import (
	"mikesereda/go-gin/modules/logger"
	"mikesereda/go-gin/modules/subscriptions/repository"
)

type SubsUC struct {
	subsRepo *repository.SubsRepo
	log *logger.Logger
}

func NewSubsUC(repo *repository.SubsRepo, log *logger.Logger) *SubsUC {
	return &SubsUC{subsRepo: repo, log: log}
}