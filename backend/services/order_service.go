package services

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"stockflow/backend/dao"
	"stockflow/backend/dto"
	"stockflow/backend/models"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type OrderService struct {
	pool       *pgxpool.Pool
	orderDAO   *dao.OrderDAO
	productDAO *dao.ProductDAO
}

func NewOrderService(pool *pgxpool.Pool, orderDAO *dao.OrderDAO, productDAO *dao.ProductDAO) *OrderService {
	return &OrderService{
		pool:       pool,
		orderDAO:   orderDAO,
		productDAO: productDAO,
	}
}

func (s *OrderService) InsertOrderSales(ctx context.Context, req *dto.SalesOrderInsert) (responseCode int, msg string, data *models.SalesOrder, errorMsg *models.ErrorDetailStockInsertOrder) {
	if req == nil || len(req.Items) == 0 {
		return http.StatusBadRequest, "Items must be provided", nil, nil
	}

	seen := make(map[string]bool, len(req.Items))
	items := make([]dto.SalesOrderItem, len(req.Items))

	for i, item := range req.Items {
		sku := strings.TrimSpace(item.SKU)
		if sku == "" || item.Qty <= 0 {
			return http.StatusBadRequest, "SKU must not be empty and qty must be greater than 0", nil, nil
		}
		if seen[sku] {
			return http.StatusBadRequest, fmt.Sprintf("Duplicate product SKU %s in list items", sku), nil, nil
		}
		seen[sku] = true
		item.SKU = sku
		items[i] = item
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].SKU < items[j].SKU
	})

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return http.StatusInternalServerError, "Failed to start transaction", nil, nil
	}
	defer tx.Rollback(ctx)

	txProductDAO := s.productDAO.IsTransaction(tx)
	txOrderDAO := s.orderDAO.IsTransaction(tx)

	paramSalesOrder := &models.SalesOrder{
		Customer: req.Customer,
		Status:   "CREATED",
	}

	idOrder, errInsertSalesOrder := txOrderDAO.CreateSalesOrder(ctx, paramSalesOrder)
	if errInsertSalesOrder != nil {
		return 500, "Failed to create sales order", nil, nil
	}

	var price int

	for _, item := range items {
		productSKU, err := txProductDAO.GetProductBySKUForUpdate(ctx, item.SKU)
		if err != nil {
			return 500, "Failed to check SKU items", nil, nil
		}
		if productSKU == nil {
			return http.StatusNotFound, "Product not found", nil, &models.ErrorDetailStockInsertOrder{
				Code: "PRODUCT_NOT_FOUND",
				SKU:  item.SKU,
			}
		}

		_, ok, err := txProductDAO.AdjustStockByID(ctx, productSKU.ID, -item.Qty)
		if err != nil {
			return 500, "Failed to update stock", nil, nil
		}
		if !ok {
			return 409, "Insufficient stock for SKU " + item.SKU, nil, &models.ErrorDetailStockInsertOrder{
				Code:      "INSUFFICIENT_STOCK",
				SKU:       item.SKU,
				Available: productSKU.Stock,
			}
		}

		subTotal := productSKU.Price * item.Qty
		price += subTotal

		salesOrderItem := &models.SalesOrderItem{
			OrderID:   idOrder,
			SKU:       item.SKU,
			Qty:       item.Qty,
			UnitPrice: productSKU.Price,
		}

		if err := txOrderDAO.CreateSalesOrderItem(ctx, salesOrderItem); err != nil {
			return 500, "Failed to create sales order item", nil, nil
		}

		note := "sales order"

		movement := &models.StockMovement{
			ProductID: productSKU.ID,
			Type:      "out",
			Qty:       item.Qty,
			Note:      &note,
		}
		if err := txProductDAO.CreateMovement(ctx, movement); err != nil {
			return 500, "Failed to record stock movement", nil, nil
		}
	}

	_, ok, err := txOrderDAO.AdjustTotalSalesOrder(ctx, idOrder, price)

	if !ok || err != nil {
		return 500, fmt.Sprintf("Harga : %s", err), nil, nil
	}

	if err := tx.Commit(ctx); err != nil {
		return 500, "Failed to commit transaction", nil, nil
	}

	return 201, "Order created successfully", nil, nil
}

func (s *OrderService) CancelOrderSales(ctx context.Context, id int) (responseCode int, msg string, data *models.SalesOrder, errorMsg *models.ErrorDetailStockInsertOrder) {
	if id <= 0 {
		return http.StatusBadRequest, "Invalid order ID", nil, nil
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return http.StatusInternalServerError, "Failed to start transaction", nil, nil
	}
	defer tx.Rollback(ctx)

	txOrderDAO := s.orderDAO.IsTransaction(tx)
	txProductDAO := s.productDAO.IsTransaction(tx)

	order, err := txOrderDAO.DetailOrderSales(ctx, id)
	if err != nil {
		return 500, "Failed to retrieve sales order", nil, nil
	}
	if order == nil {
		return 404, "Sales order not found", nil, nil
	}
	if order.Status == "CANCELLED" {
		return 409, "Sales order already cancelled", nil, nil
	}

	items, err := txOrderDAO.DetailOrderSalesItem(ctx, id)
	if err != nil {
		return 500, "Failed to retrieve sales order items", nil, nil
	}

	for _, item := range items {
		product, err := txProductDAO.GetProductBySKUForUpdate(ctx, item.SKU)
		if err != nil {
			return http.StatusInternalServerError, "Failed to retrieve product", nil, nil
		}
		if product == nil {
			return 404, fmt.Sprintf("Product %s not found", item.SKU), nil, &models.ErrorDetailStockInsertOrder{
				Code: "PRODUCT_NOT_FOUND",
				SKU:  item.SKU,
			}
		}

		_, ok, err := txProductDAO.AdjustStockByID(ctx, product.ID, item.Qty)
		if err != nil || !ok {
			return 500, "Failed to restore stock for SKU " + item.SKU, nil, nil
		}

		note := fmt.Sprintf("Cancel sales order #%s", order.Customer)

		movement := &models.StockMovement{
			ProductID: product.ID,
			Type:      "in",
			Qty:       item.Qty,
			Note:      &note,
		}
		if err := txProductDAO.CreateMovement(ctx, movement); err != nil {
			return 500, "Failed to record stock movement", nil, nil
		}
	}

	cancelledOrder, err := txOrderDAO.CancelSalesOrder(ctx, id)
	if err != nil {
		return 500, "Failed to cancel sales order", nil, nil
	}
	if cancelledOrder == nil {
		return 409, "Sales order already cancelled", nil, nil
	}

	if err := tx.Commit(ctx); err != nil {
		return 500, "Failed to commit transaction", nil, nil
	}

	return 200, "Sales order cancelled and stock restored successfully", cancelledOrder, nil
}

func (s *OrderService) DetailSalesOrder(ctx context.Context, id int) (responseCode int, msg string, data *models.SalesOrderDetail) {
	if id <= 0 {
		return http.StatusBadRequest, "Invalid order ID", nil
	}

	order, err := s.orderDAO.DetailOrderSalesData(ctx, id)

	if err != nil {
		return 500, "Failed to retrieve sales order", nil
	}

	if order == nil {
		return 500, "Sales order not found", nil
	}

	items, err := s.orderDAO.DetailOrderSalesItem(ctx, id)
	if err != nil {
		return 500, "Failed to retrieve sales order items", nil
	}

	order.Items = items

	return http.StatusOK, "Success", order
}
