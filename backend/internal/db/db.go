package db

import (
	calcServ "backend/internal/calculationService"
	"backend/internal/pgk/logger"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB
var log = logger.Get()

func InitDB(dsn string) *gorm.DB {
	var err error

	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{}) //PrepareStmt: true enabled by default
	if err != nil {
		log.Fatalf("Could not connect to database: %v", err)
	}

	if err := db.AutoMigrate(&calcServ.Calculation{}); err != nil {

		log.Fatalf("Could not migrate: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Could not connect to database: %v", err)
	}
	sqlDB.SetMaxIdleConns(100)
	sqlDB.SetMaxOpenConns(1000)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	return db
}
