package repository

import (
	"database/sql"
	"mikesereda/go-gin/modules/logger"
)

type SubsRepo struct {
	db *sql.DB
	log logger.Logger
}

func NewSubsRepo(db *sql.DB, logger *logger.Logger) *SubsRepo {
	return &SubsRepo{db: db, log: *logger}
}