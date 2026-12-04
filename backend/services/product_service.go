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
		return 500, "Failed to list products", nil
	}

	return 200, "Products listed successfully", &models.PaginatedResponse[models.Product]{
		Data:  products,
		Page:  page,
		Limit: limit,
		Total: total,
	}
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

	stock := 0

	if *req.Stock < 0 {
		return http.StatusBadRequest, "stock must be a non-negative integer", nil
	}

	stock = *req.Stock

	product := &models.Product{
		SKU:      sku,
		Name:     name,
		Price:    *req.Price,
		Stock:    stock,
		IsActive: true,
	}

	err := s.productDAO.CreateProduct(ctx, product)

	if err != nil {
		return 500, "Failed to create product", nil
	}

	return 201, "Product created successfully", product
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

	product := &models.Product{
		ID:    id,
		SKU:   req.SKU,
		Name:  req.Name,
		Price: *req.Price,
	}

	product, err := s.productDAO.UpdateProduct(ctx, product)

	if err != nil {
		return 500, "Failed to update product", nil
	}

	return 201, "Product updated successfully", product
}

func (s *ProductService) DeleteProduct(ctx context.Context, id int) (responseCode int, msg string, data []models.StockMovement, errorMsg *models.ErrorResponse) {
	listMov, errMov := s.productDAO.ListMovementsByProductID(ctx, id)

	if errMov != nil {
		return 500, "Failed to check stock movements", nil, nil
	}

	if len(listMov) > 0 {
		return 409, "Cannot delete product with stock movements", listMov, &models.ErrorResponse{
			Error: models.ErrorDetail{
				Code: "PRODUCT_HAS_HISTORY",
			},
		}
	}

	_, err := s.productDAO.DeleteProduct(ctx, id)

	if err != nil {
		return 500, "Failed to delete product", nil, nil
	}

	return 204, "Product deleted successfully", nil, nil
}
