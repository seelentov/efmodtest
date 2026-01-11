package service

import (
	"context"
	"efmobtest/internal/model"
	"efmobtest/internal/repository/postgres"
	"time"

	"github.com/google/uuid"
)

type SubscriptionService struct {
	repo *postgres.SubscriptionRepo
}

func New(repo *postgres.SubscriptionRepo) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

func (s *SubscriptionService) Create(ctx context.Context, sub model.Subscription) (int, error) {
	return s.repo.Create(ctx, sub)
}

func (s *SubscriptionService) GetAll(ctx context.Context) ([]model.Subscription, error) {
	return s.repo.GetAll(ctx)
}

func (s *SubscriptionService) GetByID(ctx context.Context, id int) (model.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *SubscriptionService) Update(ctx context.Context, id int, sub model.Subscription) error {
	return s.repo.Update(ctx, id, sub)
}

func (s *SubscriptionService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

type TotalCostRequest struct {
	UserID      *string `json:"user_id,omitempty"`
	ServiceName *string `json:"service_name,omitempty"`
	PeriodStart string  `json:"period_start" binding:"required,datetime=01-2006"`
	PeriodEnd   string  `json:"period_end" binding:"required,datetime=01-2006"`
}

func (s *SubscriptionService) GetTotalCost(ctx context.Context, req TotalCostRequest) (int, error) {
	start, err := time.Parse("01-2006", req.PeriodStart)
	if err != nil {
		return 0, err
	}
	end, err := time.Parse("01-2006", req.PeriodEnd)
	if err != nil {
		return 0, err
	}

	var uid *uuid.UUID
	if req.UserID != nil {
		parsed, err := uuid.Parse(*req.UserID)
		if err != nil {
			return 0, err
		}
		uid = &parsed
	}

	filter := postgres.Filter{
		UserID:      uid,
		ServiceName: req.ServiceName,
		PeriodStart: &start,
		PeriodEnd:   &end,
	}
	return s.repo.GetTotalCost(ctx, filter)
}
