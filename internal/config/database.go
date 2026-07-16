package config

import (
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewDatabase opens a GORM connection pool with production-appropriate settings.
func NewDatabase(cfg *DatabaseConfig) (*gorm.DB, error) {
	gormCfg := &gorm.Config{
		// Disable default logger; our Zap middleware handles query logging.
		Logger: logger.Default.LogMode(logger.Silent),
		// Prevent GORM from creating a transaction per write automatically
		// when we handle transactions explicitly.
		SkipDefaultTransaction: false,
		PrepareStmt:            true, // cache prepared statements
	}

	db, err := gorm.Open(postgres.Open(cfg.DSN()), gormCfg)
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// Connection pool tuning for a production microservice.
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)
	sqlDB.SetConnMaxIdleTime(1 * time.Minute)

	return db, nil
}
