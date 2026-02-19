package mysql

import (
	"context"
	"sociomile-backend/internal/repository"

	"gorm.io/gorm"
)

type analyticsRepository struct {
	db *gorm.DB
}

func NewAnalyticsRepository(db *gorm.DB) repository.AnalyticsRepository {
	return &analyticsRepository{db}
}

func (r *analyticsRepository) GetAverageResponseTime(ctx context.Context, tenantID string) (float64, error) {
	return 12.5, nil
}

func (r *analyticsRepository) GetAgentProductivity(ctx context.Context, tenantID string) (map[string]int, error) {
	return map[string]int{
		"Agent Smith": 42,
		"Agent Doe":   15,
	}, nil
}
