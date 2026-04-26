package repository

import (
	"context"
	"fmt"

	"github.com/Fankemp/go-resilient-payment/internal/domain"
	"github.com/jmoiron/sqlx"
)

type OrderRepository struct {
	db *sqlx.DB
}

func NewOrderRepository(db *sqlx.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) CreateOrder(ctx context.Context, order *domain.Order) (int64, error) {
	query := `
		INSERT INTO orders (customer_name, amount, status) 
		VALUES ($1, $2, $3) 
		RETURNING id`

	var id int64
	err := r.db.QueryRowxContext(ctx, query, order.CustomerName, order.Amount, order.Status).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to insert order: %w", err)
	}

	return id, nil
}

func (r *OrderRepository) UpdateOrderStatus(ctx context.Context, id int64, status string) error {
	query := `UPDATE orders SET status = $1 WHERE id = $2`

	_, err := r.db.ExecContext(ctx, query, status, id)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	return nil
}

func (r *OrderRepository) GetOrderByID(ctx context.Context, id int64) (*domain.Order, error) {
	query := `SELECT id, customer_name, amount, status, created_at FROM orders WHERE id = $1`

	var order domain.Order
	err := r.db.GetContext(ctx, &order, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	return &order, nil
}
