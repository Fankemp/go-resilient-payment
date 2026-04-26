package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Fankemp/go-resilient-payment/internal/database"
	"github.com/Fankemp/go-resilient-payment/internal/domain"
	"github.com/Fankemp/go-resilient-payment/internal/integration/bank"
	"github.com/Fankemp/go-resilient-payment/internal/repository"
)

type PaymentService struct {
	repo       *repository.OrderRepository
	redis      *database.RedisClient
	bankClient *bank.Client
}

func NewPaymentService(repo *repository.OrderRepository, redis *database.RedisClient, bank *bank.Client) *PaymentService {
	return &PaymentService{
		repo:       repo,
		redis:      redis,
		bankClient: bank,
	}
}

func (s *PaymentService) ProcessPayment(ctx context.Context, idempotencyKey string, req domain.PaymentRequest) (*domain.Order, error) {
	order := &domain.Order{
		CustomerName: req.CustomerName,
		Amount:       req.Amount,
		Status:       "pending",
	}

	id, err := s.repo.CreateOrder(ctx, order)
	if err != nil {
		return nil, err
	}
	order.ID = id

	err = s.bankClient.Pay(ctx, req.Amount, req.CustomerName)
	if err != nil {
		s.repo.UpdateOrderStatus(ctx, order.ID, "failed")
		return nil, fmt.Errorf("payment failed: %w", err)
	}

	err = s.repo.UpdateOrderStatus(ctx, order.ID, "success")
	if err != nil {
		return nil, err
	}
	order.Status = "success"

	resBytes, _ := json.Marshal(order)
	s.redis.SetResult(ctx, idempotencyKey, resBytes, 24*time.Hour)

	return order, nil
}