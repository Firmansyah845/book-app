package health_checks

import (
	"context"
	"database/sql"

	"github.com/Firmansyah845/book-app/internal/config"
	"gorm.io/gorm"
)

type HealthStatus struct {
	Status   string      `json:"status"`
	Version  string      `json:"version"`
	DBStatus sql.DBStats `json:"db_status"`
}

type Service struct {
	DB *gorm.DB
}

type HealthCheck interface {
	GetStatus(ctx context.Context) (HealthStatus, error)
}

func NewService(db *gorm.DB) *Service {
	return &Service{
		DB: db,
	}
}

func (h *Service) GetStatus(ctx context.Context) (HealthStatus, error) {
	var status HealthStatus

	status.Status = "OK"
	status.Version = config.App.Version

	sqlDB, err := h.DB.DB()
	if err != nil {
		status.Status = "Error"
		return status, err
	}

	if err = sqlDB.PingContext(ctx); err != nil {
		status.Status = "Error"
		return status, err
	}

	status.DBStatus = sqlDB.Stats()
	return status, nil
}
