package db

import (
	"fmt"

	"devbox/backend/internal/config"
	"devbox/backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB wraps the GORM database handle.
type DB struct {
	Conn *gorm.DB
}

// New initializes a PostgreSQL connection and auto-migrates models.
func New(cfg *config.Config) (*DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=UTC",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort,
	)

	logLevel := logger.Silent
	if cfg.Environment == "development" {
		logLevel = logger.Info
	}

	conn, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := conn.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)

	if err := migrate(conn); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return &DB{Conn: conn}, nil
}

func migrate(conn *gorm.DB) error {
	return conn.AutoMigrate(
		&models.User{},
		&models.Organization{},
		&models.Membership{},
		&models.Workspace{},
		&models.FileItem{},
		&models.FileVersion{},
		&models.Chunk{},
		&models.FileChunk{},
		&models.ShareLink{},
		&models.Comment{},
	)
}
