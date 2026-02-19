package usecase

import (
	"context"
	"sociomile-backend/internal/repository"
)

type AnalyticsUseCase interface {
	GetDashboardData(ctx context.Context, tenantID string) (map[string]interface{}, error)
}

type analyticsUseCase struct {
	analyticsRepo repository.AnalyticsRepository
}

func NewAnalyticsUseCase(analyticsRepo repository.AnalyticsRepository) AnalyticsUseCase {
	return &analyticsUseCase{analyticsRepo}
}

func (u *analyticsUseCase) GetDashboardData(ctx context.Context, tenantID string) (map[string]interface{}, error) {
	art, err := u.analyticsRepo.GetAverageResponseTime(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	productivity, err := u.analyticsRepo.GetAgentProductivity(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"average_response_time": art,
		"agent_productivity":    productivity,
	}, nil
}
