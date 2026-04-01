package service

import (
	"context"
	"fmt"
	"salestracker/internal/domain"
	"salestracker/internal/repository"
)

type analyticsService struct {
	analyticsRepository repository.AnalyticsRepository
}

func NewAnalyticsService(analyticsRepository repository.AnalyticsRepository) AnalyticsService {
	return &analyticsService{analyticsRepository: analyticsRepository}
}

func (s *analyticsService) GetSummary(ctx context.Context, input GetAnalyticsInput) (*domain.AnalyticsSummary, error) {
	if err := validateInput(input); err != nil {
		return nil, err
	}

	summary, err := s.analyticsRepository.GetSummary(ctx, domain.AnalyticsFilter{
		From:     input.From,
		To:       input.To,
		Type:     input.Type,
		Category: input.Category,
	})
	if err != nil {
		return nil, fmt.Errorf("get analytics summary: %w", err)
	}

	return summary, nil
}

func (s *analyticsService) GetGrouped(ctx context.Context, input GetGroupedAnalyticsInput) ([]*domain.GroupedAnalyticsPoint, error) {
	if err := validateInput(input); err != nil {
		return nil, err
	}

	points, err := s.analyticsRepository.GetGrouped(ctx, domain.GroupedAnalyticsFilter{
		AnalyticsFilter: domain.AnalyticsFilter{
			From:     input.From,
			To:       input.To,
			Type:     input.Type,
			Category: input.Category,
		},
		GroupBy: input.GroupBy,
	})
	if err != nil {
		return nil, fmt.Errorf("get grouped analytics: %w", err)
	}

	return points, nil
}
