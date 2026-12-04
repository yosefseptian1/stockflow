package dto

type CreateProductRequest struct {
	SKU      string `json:"sku"`
	Name     string `json:"name"`
	Price    *int   `json:"price"`
	Stock    *int   `json:"stock"`
	IsActive *bool  `json:"is_active"`
}

type UpdateProductRequest struct {
	SKU   string `json:"sku"`
	Name  string `json:"name"`
	Price *int   `json:"price"`
}
