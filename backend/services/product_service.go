package services

import (
	"context"
	"net/http"
	"stockflow/backend/dao"
	"stockflow/backend/dto"
	"stockflow/backend/models"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductService struct {
	pool       *pgxpool.Pool
	productDAO *dao.ProductDAO
}

func NewProductService(pool *pgxpool.Pool, productDAO *dao.ProductDAO) *ProductService {
	return &ProductService{
		pool:       pool,
		productDAO: productDAO,
	}
}

func (s *ProductService) ListProducts(ctx context.Context, search string, page int, limit int) (responseCode int, msg string, data *models.PaginatedResponse[models.Product]) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	products, total, err := s.productDAO.ListProduct(ctx, strings.TrimSpace(search), page, limit)
	if err != nil {
		return 500, "Failed to get list products", nil
	}

	return 200, "Success", &models.PaginatedResponse[models.Product]{
		Data:  products,
		Page:  page,
		Limit: limit,
		Total: total,
	}
}

func (s *ProductService) ListMovementProducts(ctx context.Context, id int) (responseCode int, msg string, data []models.StockMovement) {
	movementProducts, err := s.productDAO.ListMovementsByProductID(ctx, id)

	if err != nil {
		return 500, "Failed to get list products", nil
	}

	return 200, "Success", movementProducts
}

func (s *ProductService) CreateProduct(ctx context.Context, req *dto.CreateProductRequest) (responseCode int, msg string, data *models.Product) {
	sku := strings.TrimSpace(req.SKU)
	name := strings.TrimSpace(req.Name)

	if sku == "" {
		return http.StatusBadRequest, "sku is required", nil
	}
	if name == "" {
		return http.StatusBadRequest, "name is required", nil
	}
	if req.Price == nil || *req.Price < 0 {
		return http.StatusBadRequest, "price must be a non-negative integer", nil
	}

	productSKU, errSKU := s.productDAO.GetProductBySKU(ctx, req.SKU)

	if errSKU != nil {
		return 500, "Failed to check SKU", nil
	}

	if productSKU != nil {
		return 409, "Product with SKU " + req.SKU + " already exists", nil
	}

	product := &models.Product{
		SKU:      sku,
		Name:     name,
		Price:    *req.Price,
		IsActive: true,
	}

	err := s.productDAO.CreateProduct(ctx, product)

	if err != nil {
		return 500, "Failed to create product", nil
	}

	return 201, "Product created successfully", product
}

func (s *ProductService) InsertStockProduct(ctx context.Context, id int, req *dto.InsertStockRequest) (responseCode int, msg string, data *models.Product, errorMsg *models.ErrorDetailStock) {
	if id <= 0 || req == nil || req.Qty <= 0 {
		return 400, "Invalid request Qty must be < 0", nil, nil
	}

	if req.Type != "out" && req.Type != "in" {
		return 400, "type must be 'in' or 'out'", nil, nil
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 500, "Failed to start transaction", nil, nil
	}

	defer tx.Rollback(ctx)

	txDAO := s.productDAO.IsTransaction(tx)

	product, err := txDAO.GetProductByIDForUpdate(ctx, id)

	if err != nil {
		return 500, "Failed to retrieve product", nil, nil
	}

	if product == nil {
		return 404, "Product not found", nil, nil
	}

	var stock int

	if req.Type == "out" {
		if product.Stock < req.Qty {
			return http.StatusConflict, "Insufficient stock", nil, &models.ErrorDetailStock{
				Code:      "INSUFFICIENT_STOCK",
				Available: product.Stock,
			}
		}
		stock = product.Stock - req.Qty
	}

	if req.Type == "in" {
		stock = product.Stock + req.Qty
	}

	productUpdate := &models.Product{
		ID:    id,
		Stock: stock,
	}

	newStock, err := txDAO.UpdateStockProduct(ctx, productUpdate, id)
	if err != nil {
		return 500, "Failed to update stock", nil, nil
	}

	movement := &models.StockMovement{
		ProductID: id,
		Type:      req.Type,
		Qty:       req.Qty,
		Note:      req.Note,
	}
	if err := txDAO.CreateMovement(ctx, movement); err != nil {
		return 500, "Failed to record stock movement", nil, nil
	}

	if err := tx.Commit(ctx); err != nil {
		return 500, "Failed to commit transaction", nil, nil
	}

	return 200, "Stock updated successfully", newStock, nil
}

func (s *ProductService) UpdateProduct(ctx context.Context, id int, req *dto.UpdateProductRequest) (responseCode int, msg string, data *models.Product) {

	if id <= 0 || req == nil {
		return http.StatusBadRequest, "invalid request", nil
	}

	existing, errExist := s.productDAO.GetProductByID(ctx, id)

	if errExist != nil {
		return http.StatusInternalServerError, "Failed to retrieve product", nil
	}

	if existing == nil {
		return 404, "Product not found", nil
	}

	productSKU, errSKU := s.productDAO.GetProductBySKU(ctx, req.SKU)

	if errSKU != nil {
		return 500, "Failed to check SKU", nil
	}

	if productSKU != nil {
		return 409, "Product with SKU " + req.SKU + " already exists", nil
	}

	product := &models.Product{
		ID:    id,
		SKU:   req.SKU,
		Name:  req.Name,
		Price: *req.Price,
	}

	product, err := s.productDAO.UpdateProduct(ctx, product)

	if err != nil {
		return 500, err.Error(), nil
	}

	return 200, "Product updated successfully", product
}

func (s *ProductService) DeleteProduct(ctx context.Context, id int) (responseCode int, msg string, data []models.StockMovement, errorMsg *models.ErrorDetail) {
	listMov, errMov := s.productDAO.ListMovementsByProductID(ctx, id)

	if errMov != nil {
		return 500, "Failed to check stock movements", nil, nil
	}

	if len(listMov) > 0 {
		return 409, "Cannot delete product with stock movements", listMov, &models.ErrorDetail{
			Code: "PRODUCT_HAS_HISTORY",
		}
	}

	_, err := s.productDAO.DeleteProduct(ctx, id)

	if err != nil {
		return 500, "Failed to delete product", nil, nil
	}

	return 200, "Product deleted successfully", nil, nil
}
