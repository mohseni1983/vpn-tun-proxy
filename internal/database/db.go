package database

import (
	"fmt"
	"time"

	"github.com/alimohseni/vpn-tun-proxy/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB represents the database connection
type DB struct {
	*gorm.DB
}

// New creates a new database connection
func New(cfg *config.DatabaseConfig) (*DB, error) {
	var dialector gorm.Dialector
	
	switch cfg.Type {
	case "sqlite":
		dialector = sqlite.Open(cfg.Path)
	case "postgres":
		dialector = postgres.Open(cfg.DSN)
	default:
		return nil, fmt.Errorf("unsupported database type: %s", cfg.Type)
	}
	
	// Configure GORM
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	}
	
	if cfg.LogMode {
		gormConfig.Logger = logger.Default.LogMode(logger.Info)
	}
	
	// Open database connection
	db, err := gorm.Open(dialector, gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	
	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}
	
	if cfg.MaxConns > 0 {
		sqlDB.SetMaxOpenConns(cfg.MaxConns)
		sqlDB.SetMaxIdleConns(cfg.MaxConns / 2)
	}
	sqlDB.SetConnMaxLifetime(time.Hour)
	
	return &DB{db}, nil
}

// AutoMigrate runs database migrations
func (db *DB) AutoMigrate() error {
	return db.DB.AutoMigrate(
		&User{},
		&Session{},
		&TrafficLog{},
		&AdminUser{},
		&SystemConfig{},
		&Statistics{},
	)
}

// Close closes the database connection
func (db *DB) Close() error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// HealthCheck performs a database health check
func (db *DB) HealthCheck() error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}

// CleanupOldLogs removes traffic logs older than specified days
func (db *DB) CleanupOldLogs(days int) error {
	cutoff := time.Now().AddDate(0, 0, -days)
	return db.Where("timestamp < ?", cutoff).Delete(&TrafficLog{}).Error
}

// CleanupOldSessions removes old disconnected sessions
func (db *DB) CleanupOldSessions(days int) error {
	cutoff := time.Now().AddDate(0, 0, -days)
	return db.Where("disconnected_at IS NOT NULL AND disconnected_at < ?", cutoff).
		Delete(&Session{}).Error
}

// GetActiveSessionCount returns the number of active sessions
func (db *DB) GetActiveSessionCount() (int64, error) {
	var count int64
	err := db.Model(&Session{}).Where("disconnected_at IS NULL").Count(&count).Error
	return count, err
}

// GetTotalTrafficToday returns total traffic for today
func (db *DB) GetTotalTrafficToday() (int64, error) {
	today := time.Now().Truncate(24 * time.Hour)
	var total int64
	err := db.Model(&TrafficLog{}).
		Where("timestamp >= ?", today).
		Select("COALESCE(SUM(bytes), 0)").
		Scan(&total).Error
	return total, err
}

