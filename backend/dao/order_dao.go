package dao

import (
	"context"
	"stockflow/backend/config"
	"stockflow/backend/dto"

	"github.com/jackc/pgx/v5"
)

type OrderDAO struct {
	db config.DBTX
}

func NewOrderDAO(db config.DBTX) *OrderDAO {
	return &OrderDAO{db: db}
}

func (d *OrderDAO) IsTransaction(tx pgx.Tx) *OrderDAO {
	return &OrderDAO{db: tx}
}

func (d *OrderDAO) CreateSalesOrder(ctx context.Context, o *dto.SalesOrderInsert) error {
	query := `
		INSERT INTO sales_orders (
			customer, 
			status, 
			total, 
			created_at)
		VALUES (
			$1, 
			$2, 
			$3, 
			$4)
		RETURNING id, created_at
	`
	return d.db.QueryRow(ctx, query, o.Customer, o.Status, o.Total, o.CreatedAt).Scan(&o.ID, &o.CreatedAt)
}

func (d *OrderDAO) CreateSalesOrderItem(ctx context.Context, o *dto.SalesOrderItem) error {
	query := `
		INSERT INTO sales_order_items (
			order_id, 
			sku, 
			qty, 
			unit_price)
		VALUES (
			$1, 
			$2, 
			$3, 
			$4)
		RETURNING id
	`
	return d.db.QueryRow(ctx, query, o.OrderID, o.SKU, o.Qty, o.UnitPrice).Scan(&o.ID)
}
