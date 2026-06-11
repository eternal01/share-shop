package db

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Config holds database connection settings and optional pool/log configuration.
type Config struct {
	Driver          string          `json:"driver" yaml:"driver"`
	DSN             string          `json:"dsn" yaml:"dsn"`
	MaxOpenConns    int             `json:"max_open_conns" yaml:"max_open_conns"`
	MaxIdleConns    int             `json:"max_idle_conns" yaml:"max_idle_conns"`
	ConnMaxLifetime time.Duration   `json:"conn_max_lifetime" yaml:"conn_max_lifetime"`
	LogLevel        logger.LogLevel `json:"log_level" yaml:"log_level"`
	LogLevelString  string          `json:"log_level_string" yaml:"log_level_string"`
}

// DefaultConfig returns a default database configuration for MySQL.
func DefaultConfig(dsn string) Config {
	return Config{
		Driver:          "mysql",
		DSN:             dsn,
		MaxOpenConns:    25,
		MaxIdleConns:    25,
		ConnMaxLifetime: time.Minute * 30,
		LogLevel:        logger.Silent,
	}
}

// parseLogLevel returns a gorm logger.LogLevel from a string label.
func parseLogLevel(level string) logger.LogLevel {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "info":
		return logger.Info
	case "warn", "warning":
		return logger.Warn
	case "error":
		return logger.Error
	case "silent", "none":
		return logger.Silent
	default:
		return logger.Silent
	}
}

// NewDB creates a gorm DB from the provided database configuration.
func NewDB(cfg Config) (*gorm.DB, error) {
	if cfg.Driver != "mysql" {
		return nil, fmt.Errorf("unsupported driver: %s", cfg.Driver)
	}

	if cfg.LogLevelString != "" {
		cfg.LogLevel = parseLogLevel(cfg.LogLevelString)
	}

	sqlDB, err := sql.Open(cfg.Driver, cfg.DSN)
	if err != nil {
		return nil, err
	}

	if cfg.ConnMaxLifetime > 0 {
		sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	}
	if cfg.MaxOpenConns > 0 {
		sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns > 0 {
		sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	}

	gdb, err := gorm.Open(mysql.New(mysql.Config{Conn: sqlDB}), &gorm.Config{
		Logger: logger.Default.LogMode(cfg.LogLevel),
	})
	if err != nil {
		return nil, err
	}

	return gdb, nil
}

// NewDBFromDSN creates a gorm DB with a default MySQL config.
func NewDBFromDSN(dsn string) (*gorm.DB, error) {
	return NewDB(DefaultConfig(dsn))
}
