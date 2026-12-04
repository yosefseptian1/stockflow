package unit_test

import (
	"context"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"stockflow/backend/dao"
	"stockflow/backend/dto"
	"stockflow/backend/services"

	"github.com/jackc/pgx/v5/pgxpool"
)

func setupTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://admin:semaranG2026_@127.0.0.1:5432/stockflow?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect test db: %v", err)
	}

	_, err = pool.Exec(ctx, `TRUNCATE TABLE sales_order_items, sales_orders, stock_movements, products RESTART IDENTITY CASCADE`)
	if err != nil {
		t.Fatalf("truncate tables: %v", err)
	}

	t.Cleanup(func() {
		pool.Close()
	})
	return pool
}

func TestInsertOrderSales_InsufficientStock_NothingWritten(t *testing.T) {
	pool := setupTestDB(t)
	ctx := context.Background()

	_, err := pool.Exec(ctx, `INSERT INTO products (sku, name, price, stock, is_active) VALUES ('SKU-TEST-1', 'Test Item', 100000, 3, TRUE)`)
	if err != nil {
		t.Fatalf("seed product: %v", err)
	}

	productDAO := dao.NewProductDAO(pool)
	orderDAO := dao.NewOrderDAO(pool)
	orderSvc := services.NewOrderService(pool, orderDAO, productDAO)

	code, _, _, errDetail := orderSvc.InsertOrderSales(ctx, &dto.SalesOrderInsert{
		Customer: "Fail Customer",
		Items:    []dto.SalesOrderItem{{SKU: "SKU-TEST-1", Qty: 5}},
	})

	if code != http.StatusConflict {
		t.Fatalf("expected status 409, got %d", code)
	}
	if errDetail == nil || errDetail.Code != "INSUFFICIENT_STOCK" || errDetail.Available != 3 {
		t.Fatalf("unexpected error detail: %+v", errDetail)
	}

	// Pastikan NOTHING written: stok tetap 3, 0 order, 0 movement
	var stock, orderCount, movementCount int
	_ = pool.QueryRow(ctx, `SELECT stock FROM products WHERE sku = 'SKU-TEST-1'`).Scan(&stock)
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM sales_orders`).Scan(&orderCount)
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM stock_movements`).Scan(&movementCount)

	if stock != 3 || orderCount != 0 || movementCount != 0 {
		t.Fatalf("expected atomic rollback (stock=3, orders=0, movements=0), got stock=%d orders=%d movements=%d", stock, orderCount, movementCount)
	}
}

func TestInsertOrderSales_HappyPath_WritesMovementAndUpdatesStock(t *testing.T) {
	pool := setupTestDB(t)
	ctx := context.Background()

	_, err := pool.Exec(ctx, `INSERT INTO products (sku, name, price, stock, is_active) VALUES ('SKU-TEST-2', 'Mechanical Switch', 50000, 10, TRUE)`)
	if err != nil {
		t.Fatalf("seed product: %v", err)
	}

	productDAO := dao.NewProductDAO(pool)
	orderDAO := dao.NewOrderDAO(pool)
	orderSvc := services.NewOrderService(pool, orderDAO, productDAO)

	code, _, _, errDetail := orderSvc.InsertOrderSales(ctx, &dto.SalesOrderInsert{
		Customer: "Happy Customer",
		Items:    []dto.SalesOrderItem{{SKU: "SKU-TEST-2", Qty: 4}},
	})

	if code != http.StatusCreated || errDetail != nil {
		t.Fatalf("expected 201 created, got code=%d detail=%+v", code, errDetail)
	}

	var stock, movementQty int
	var movementType string
	_ = pool.QueryRow(ctx, `SELECT stock FROM products WHERE sku = 'SKU-TEST-2'`).Scan(&stock)
	_ = pool.QueryRow(ctx, `SELECT type, qty FROM stock_movements LIMIT 1`).Scan(&movementType, &movementQty)

	if stock != 6 {
		t.Fatalf("expected remaining stock 6, got %d", stock)
	}
	if movementType != "out" || movementQty != 4 {
		t.Fatalf("expected movement out qty=4, got type=%s qty=%d", movementType, movementQty)
	}
}

func TestInsertOrderSales_ConcurrencyRace(t *testing.T) {
	pool := setupTestDB(t)
	ctx := context.Background()

	_, err := pool.Exec(ctx, `INSERT INTO products (sku, name, price, stock, is_active) VALUES ('SKU-RACE', 'Limited GPU', 10000000, 5, TRUE)`)
	if err != nil {
		t.Fatalf("seed product: %v", err)
	}

	productDAO := dao.NewProductDAO(pool)
	orderDAO := dao.NewOrderDAO(pool)
	orderSvc := services.NewOrderService(pool, orderDAO, productDAO)

	const workers = 10
	var successCount atomic.Int32
	var conflictCount atomic.Int32
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			code, _, _, _ := orderSvc.InsertOrderSales(ctx, &dto.SalesOrderInsert{
				Customer: "Concurrent Buyer",
				Items:    []dto.SalesOrderItem{{SKU: "SKU-RACE", Qty: 1}},
			})
			switch code {
			case http.StatusCreated:
				successCount.Add(1)
			case http.StatusConflict:
				conflictCount.Add(1)
			default:
				t.Errorf("unexpected status code: %d", code)
			}
		}()
	}
	wg.Wait()

	if successCount.Load() != 5 || conflictCount.Load() != 5 {
		t.Fatalf("expected 5 successes and 5 conflicts, got success=%d conflict=%d", successCount.Load(), conflictCount.Load())
	}

	var finalStock int
	_ = pool.QueryRow(ctx, `SELECT stock FROM products WHERE sku = 'SKU-RACE'`).Scan(&finalStock)
	if finalStock != 0 {
		t.Fatalf("expected final stock 0, got %d", finalStock)
	}
}
