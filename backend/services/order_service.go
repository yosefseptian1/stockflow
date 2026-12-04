package services

import (
	"stockflow/backend/dao"

	"github.com/jackc/pgx/v5/pgxpool"
)

type OrderService struct {
	pool     *pgxpool.Pool
	orderDAO *dao.OrderDAO
}

func NewOrderService(pool *pgxpool.Pool, orderDAO *dao.OrderDAO) *OrderService {
	return &OrderService{
		pool:     pool,
		orderDAO: orderDAO,
	}
}
