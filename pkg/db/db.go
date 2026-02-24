package db

import (
	"context"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	defaultMaxIdleConns    = 10
	defaultMaxOpenConns    = 25
	defaultConnMaxLifetime = 30 * time.Minute
	defaultConnMaxIdleTime = 5 * time.Minute
	defaultTimeout         = 5 * time.Second
	defaultPingTimeout     = 3 * time.Second
)

type Config struct {
	URL             string
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifeTime time.Duration
	LogLevel        logger.LogLevel
}

func (c *Config) maxIdleConns() int {
	if c.MaxIdleConns == 0 {
		return defaultMaxIdleConns
	}
	return c.MaxIdleConns
}

func (c *Config) maxOpenConns() int {
	if c.MaxOpenConns == 0 {
		return defaultMaxOpenConns
	}
	return c.MaxOpenConns
}

func (c *Config) connMaxLifetime() time.Duration {
	if c.ConnMaxLifeTime == 0 {
		return defaultConnMaxLifetime
	}
	return c.ConnMaxLifeTime
}

func (c *Config) logLevel() logger.LogLevel {
	if c.LogLevel == 0 {
		return logger.Info
	}
	return c.LogLevel
}

func NewDB(cfg *Config) (*gorm.DB, error) {
	if cfg.URL == "" {
		return nil, fmt.Errorf("database URL is required")
	}

	conn, err := gorm.Open(postgres.Open(cfg.URL), &gorm.Config{
		Logger:                 logger.Default.LogMode(cfg.logLevel()),
		SkipDefaultTransaction: true,
		PrepareStmt:            true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	sqlDB, err := conn.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %w", err)
	}

	sqlDB.SetMaxIdleConns(cfg.maxIdleConns())
	sqlDB.SetMaxOpenConns(cfg.maxOpenConns())
	sqlDB.SetConnMaxLifetime(cfg.connMaxLifetime())
	sqlDB.SetConnMaxIdleTime(defaultConnMaxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), defaultPingTimeout)
	defer cancel()

	if err = sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return conn, nil
}

// WithTimeout wraps a database operation with a context timeout.
func WithTimeout(ctx context.Context, timeout time.Duration, op func(ctx context.Context) error) error {
	ctxWithTimeout, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return op(ctxWithTimeout)
}

// WithDefaultTimeout wraps a database operation with the default 5s timeout.
func WithDefaultTimeout(ctx context.Context, op func(ctx context.Context) error) error {
	return WithTimeout(ctx, defaultTimeout, op)
}
