package postgres

import (
	"database/sql"
	"fmt"
	"mikesereda/go-gin/internal/config"
	"mikesereda/go-gin/modules/logger"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
)

type Storage struct {
	Db *sql.DB
	logger *logger.Logger
}

func NewPostgres(config *config.Config, log *logger.Logger) *Storage {
	db, err := sql.Open("postgres", config.ParentDbUrl())
	if err != nil {
		log.Fatal("migrate failed:", err)
	}

	var exists bool
	checkQuery := `
		SELECT EXISTS(
		SELECT 1 FROM pg_database WHERE datname = $1
		);
	`
	err = db.QueryRow(checkQuery, config.DbName).Scan(&exists)
	if err != nil {
		log.Fatal("migrate failed:", err)
	}
   
	if !exists {
		log.Println("database not found, creating:", config.DbName)
		_, err = db.Exec(fmt.Sprintf(`CREATE DATABASE "%s"`, config.DbName))
		if err != nil {
			log.Fatal("migrate failed:", err)
		}
	}
   
	db, err = sql.Open("postgres", config.DatabaseURL())
	filename := "file://"+config.DbMigrationsPath
	m, err := migrate.New( filename, config.DatabaseURL())
	if err != nil {
		log.Fatal("migrate init failed:", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatal("migrate failed:", err)
	}

	log.Info("migrations applied", "NewPostgres")
   	if err != nil {
		log.Error(err.Error(), "NewPostgres")
	}

	log.Info("conn success", "NewPostgres")
	
	return &Storage{
		Db:db, logger: log,
	}
}