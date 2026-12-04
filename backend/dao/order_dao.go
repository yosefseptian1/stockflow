package dao

import (
	"context"
	"errors"
	"fmt"
	"stockflow/backend/config"
	"stockflow/backend/models"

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

func (d *OrderDAO) CreateSalesOrder(ctx context.Context, o *models.SalesOrder) (int, error) {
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
		RETURNING id
	`
	var id int
	err := d.db.QueryRow(ctx, query, o.Customer, o.Status, o.Total, o.CreatedAt).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("create sales order: %w", err)
	}
	return id, nil
}

func (d *OrderDAO) CreateSalesOrderItem(ctx context.Context, o *models.SalesOrderItem) error {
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

func (d *OrderDAO) AdjustTotalSalesOrder(ctx context.Context, id int, price int) (int, bool, error) {
	query := `
		UPDATE sales_orders
		SET total = $1
		WHERE id = $2
		RETURNING id
	`
	var idSalesOrder int
	err := d.db.QueryRow(ctx, query, price, id).Scan(&idSalesOrder)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("adjust stock: %w", err)
	}
	return idSalesOrder, true, nil
}

func (d *ProductDAO) DetailOrderSales(ctx context.Context, id int) (*models.SalesOrder, error) {
	query := `
		SELECT 
			id, 
			customer,
			status,
			total,
			created_at,
			cancelled_at
		FROM sales_orders
		WHERE id = $1
	`
	var order models.SalesOrder
	err := d.db.QueryRow(ctx, query, id).Scan(
		&order.ID,
		&order.Customer,
		&order.Status,
		&order.Total,
		&order.CreatedAt,
		&order.CancelledAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get sales order: %w", err)
	}

	return &order, nil
}

func (d *OrderDAO) DetailOrderSales(ctx context.Context, id int) (*models.SalesOrder, error) {
	query := `
		SELECT 
			id, 
			customer,
			status,
			total,
			created_at,
			cancelled_at
		FROM sales_orders
		WHERE id = $1
	`
	var order models.SalesOrder
	err := d.db.QueryRow(ctx, query, id).Scan(
		&order.ID,
		&order.Customer,
		&order.Status,
		&order.Total,
		&order.CreatedAt,
		&order.CancelledAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get sales order: %w", err)
	}

	return &order, nil
}

func (d *OrderDAO) DetailOrderSalesData(ctx context.Context, id int) (*models.SalesOrderDetail, error) {
	query := `
		SELECT 
			id, 
			customer,
			status,
			total,
			created_at,
			cancelled_at
		FROM sales_orders
		WHERE id = $1
	`
	var order models.SalesOrderDetail
	err := d.db.QueryRow(ctx, query, id).Scan(
		&order.ID,
		&order.Customer,
		&order.Status,
		&order.Total,
		&order.CreatedAt,
		&order.CancelledAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get sales order: %w", err)
	}

	return &order, nil
}

func (d *OrderDAO) DetailOrderSalesItem(ctx context.Context, id int) ([]models.SalesOrderItem, error) {
	query := `
		SELECT 
			id, 
			order_id,
			sku,
			qty,
			unit_price
		FROM sales_order_items
		WHERE order_id = $1
		ORDER BY id ASC
	`
	rows, err := d.db.Query(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("get sales order items: %w", err)
	}
	defer rows.Close()

	items := make([]models.SalesOrderItem, 0)
	for rows.Next() {
		var item models.SalesOrderItem
		if err := rows.Scan(
			&item.ID,
			&item.OrderID,
			&item.SKU,
			&item.Qty,
			&item.UnitPrice,
		); err != nil {
			return nil, fmt.Errorf("scan sales order item: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows sales order items: %w", err)
	}

	return items, nil
}

func (d *OrderDAO) CancelSalesOrder(ctx context.Context, id int) (*models.SalesOrder, error) {
	query := `
		UPDATE 
			sales_orders
		SET 
			status = 'CANCELLED', 
			cancelled_at = NOW()
		WHERE id = $1 AND status <> 'CANCELLED'
		RETURNING id, customer, status, total, created_at, cancelled_at
	`
	var order models.SalesOrder
	err := d.db.QueryRow(ctx, query, id).Scan(
		&order.ID,
		&order.Customer,
		&order.Status,
		&order.Total,
		&order.CreatedAt,
		&order.CancelledAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("cancel sales order: %w", err)
	}
	return &order, nil
}
