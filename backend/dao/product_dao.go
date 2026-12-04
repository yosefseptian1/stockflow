package dao

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"stockflow/backend/config"
	"stockflow/backend/models"
)

type ProductDAO struct {
	db config.DBTX
}

func NewProductDAO(db config.DBTX) *ProductDAO {
	return &ProductDAO{db: db}
}

func (d *ProductDAO) IsTransaction(tx pgx.Tx) *ProductDAO {
	return &ProductDAO{db: tx}
}

func (d *ProductDAO) ListProduct(ctx context.Context, search string, page, limit int) ([]models.Product, int, error) {
	offset := (page - 1) * limit

	var total int
	countQuery := `
		SELECT COUNT(*)
		FROM products
		WHERE ($1 = '' OR sku ILIKE '%' || $1 || '%' OR name ILIKE '%' || $1 || '%')
	`
	if err := d.db.QueryRow(ctx, countQuery, search).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	listQuery := `
		SELECT
			p.id,
			p.sku,
			p.name,
			p.price,
			p.stock,
			p.is_active,
			p.created_at,
			(SELECT MAX(sm.created_at) FROM stock_movements sm WHERE sm.product_id = p.id) AS last_movement_at
		FROM products p
		WHERE ($1 = '' OR p.sku ILIKE '%' || $1 || '%' OR p.name ILIKE '%' || $1 || '%')
		ORDER BY p.id DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := d.db.Query(ctx, listQuery, search, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	products := make([]models.Product, 0)
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(
			&p.ID,
			&p.SKU,
			&p.Name,
			&p.Price,
			&p.Stock,
			&p.IsActive,
			&p.CreatedAt,
			&p.LastMovementAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows products: %w", err)
	}

	return products, total, nil
}

func (d *ProductDAO) GetProductByID(ctx context.Context, id int) (*models.Product, error) {
	query := `
		SELECT
			p.id,
			p.sku,
			p.name,
			p.price,
			p.stock,
			p.is_active
		FROM products p
		WHERE p.id = $1
	`
	var p models.Product
	err := d.db.QueryRow(ctx, query, id).Scan(
		&p.ID,
		&p.SKU,
		&p.Name,
		&p.Price,
		&p.Stock,
		&p.IsActive,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get product by id error, %w", err)
	}
	return &p, nil
}

func (d *ProductDAO) GetProductByIDForUpdate(ctx context.Context, id int) (*models.Product, error) {
	query := `
		SELECT
			p.id,
			p.sku,
			p.name,
			p.price,
			p.stock,
			p.is_active
		FROM products p
		WHERE p.id = $1
		FOR UPDATE
	`
	var p models.Product
	err := d.db.QueryRow(ctx, query, id).Scan(
		&p.ID,
		&p.SKU,
		&p.Name,
		&p.Price,
		&p.Stock,
		&p.IsActive,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get product by id error, %w", err)
	}
	return &p, nil
}

func (d *ProductDAO) GetProductBySKU(ctx context.Context, sku string) (*models.Product, error) {
	query := `
		SELECT
			p.id,
			p.sku,
			p.name,
			p.price,
			p.stock,
			p.is_active
		FROM products p
		WHERE p.sku = $1
	`
	var p models.Product
	err := d.db.QueryRow(ctx, query, sku).Scan(
		&p.ID,
		&p.SKU,
		&p.Name,
		&p.Price,
		&p.Stock,
		&p.IsActive,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get product by sku error, %w", err)
	}
	return &p, nil
}

func (d *ProductDAO) GetProductBySKUForUpdate(ctx context.Context, sku string) (*models.Product, error) {
	query := `
		SELECT id, sku, name, price, stock, is_active, created_at
		FROM products
		WHERE sku = $1
		FOR UPDATE
	`
	var p models.Product
	err := d.db.QueryRow(ctx, query, sku).Scan(
		&p.ID,
		&p.SKU,
		&p.Name,
		&p.Price,
		&p.Stock,
		&p.IsActive,
		&p.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get product by sku for update: %w", err)
	}
	return &p, nil
}

func (d *ProductDAO) CreateProduct(ctx context.Context, p *models.Product) error {
	query := `
		INSERT INTO products (sku, name, price, is_active)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`
	return d.db.QueryRow(ctx, query, p.SKU, p.Name, p.Price, p.IsActive).
		Scan(&p.ID, &p.CreatedAt)
}

func (d *ProductDAO) UpdateStockProduct(ctx context.Context, p *models.Product, id int) (*models.Product, error) {
	query := `
		UPDATE products
		SET stock = $1
		WHERE id = $2
		RETURNING
			id,
			sku,
			name,
			stock
	`
	var updated models.Product
	err := d.db.QueryRow(ctx, query, p.Stock, id).Scan(
		&updated.ID,
		&updated.SKU,
		&updated.Name,
		&updated.Stock,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("update product: %w", err)
	}
	return &updated, nil
}

func (d *ProductDAO) UpdateProduct(ctx context.Context, p *models.Product) (*models.Product, error) {
	query := `
		UPDATE products
		SET sku = $1, name = $2, price = $3
		WHERE id = $4
		RETURNING
			id,
			sku,
			name,
			price
	`
	var updated models.Product
	err := d.db.QueryRow(ctx, query, p.SKU, p.Name, p.Price, p.ID).Scan(
		&updated.ID,
		&updated.SKU,
		&updated.Name,
		&updated.Price,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("update product: %w", err)
	}
	return &updated, nil
}

func (d *ProductDAO) HasMovements(ctx context.Context, productID int) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM stock_movements WHERE product_id = $1)`
	if err := d.db.QueryRow(ctx, query, productID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check product movements: %w", err)
	}
	return exists, nil
}

func (d *ProductDAO) DeleteProduct(ctx context.Context, id int) (bool, error) {
	tag, err := d.db.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return false, fmt.Errorf("delete product: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (d *ProductDAO) AdjustStockByID(ctx context.Context, id int, delta int) (int, bool, error) {
	query := `
		UPDATE products
		SET stock = stock + $1
		WHERE id = $2 AND stock + $1 >= 0
		RETURNING stock
	`
	var newStock int
	err := d.db.QueryRow(ctx, query, delta, id).Scan(&newStock)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("adjust stock: %w", err)
	}
	return newStock, true, nil
}

func (d *ProductDAO) CreateMovement(ctx context.Context, m *models.StockMovement) error {
	query := `
		INSERT INTO stock_movements (product_id, type, qty, note)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`
	return d.db.QueryRow(ctx, query, m.ProductID, m.Type, m.Qty, m.Note).
		Scan(&m.ID, &m.CreatedAt)
}

func (d *ProductDAO) ListMovementsByProductID(ctx context.Context, id int) ([]models.StockMovement, error) {
	query := `
		SELECT 
			id, 
			product_id,
			type,
			qty,
			note,
			created_at
		FROM stock_movements
		WHERE product_id = $1
		ORDER BY created_at DESC
	`
	rows, err := d.db.Query(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("list stock movements: %w", err)
	}
	defer rows.Close()

	movements := make([]models.StockMovement, 0)
	for rows.Next() {
		var m models.StockMovement
		if err := rows.Scan(&m.ID, &m.ProductID, &m.Type, &m.Qty, &m.Note, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan movement: %w", err)
		}
		movements = append(movements, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows movements: %w", err)
	}

	return movements, nil
}
